package store

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"
)

// maxAlloc is more than any archive of a few KiB needs. The largest single
// buffer is the 128 MiB dictionary that decompress allows an xz file.
const maxAlloc = 512 << 20

// FuzzB644Extract unpacks damaged archives. Run it with
// go test -fuzz 'FuzzB644Extract$' ./internal/store
func FuzzB644Extract(f *testing.F) {
	for _, name := range []string{"tool.7z", "tool.rpm", "tool-bcj.tar.xz"} {
		data, err := os.ReadFile(filepath.Join("..", "cli", "testdata", name))
		if err != nil {
			f.Fatal(err)
		}

		f.Add(data, 0)
	}

	entries := "d dir\nf dir/tool\nl dir/link tool\nh dir/hard dir/tool\n"
	plain := tarOf(f, entries)

	var gz, zst bytes.Buffer

	gw := gzip.NewWriter(&gz)

	zw, err := zstd.NewWriter(&zst)
	if err != nil {
		f.Fatal(err)
	}

	for _, w := range []io.WriteCloser{gw, zw} {
		if _, err := w.Write(plain); err != nil {
			f.Fatal(err)
		}

		if err := w.Close(); err != nil {
			f.Fatal(err)
		}
	}

	for _, data := range [][]byte{plain, gz.Bytes(), zst.Bytes(), zipOf(f, entries), debOf(plain)} {
		f.Add(data, 0)
		f.Add(data, 1)
	}

	f.Fuzz(func(t *testing.T, data []byte, strip int) {
		// oku passes these to a program of the OS.
		if bytes.HasPrefix(data, magicXar) || bytes.HasPrefix(data, magicOLE) || bytes.Contains(data, []byte("koly")) {
			t.Skip()
		}

		// A longer input could unpack to more than the disk of the test machine holds.
		if len(data) > 8<<10 || strip < 0 {
			t.Skip()
		}

		if used := extractInside(t, data, strip); used > maxAlloc {
			t.Errorf("unpacking %d bytes allocated %d MiB", len(data), used>>20)
		}
	})
}

// FuzzB644ExtractEntries unpacks well-formed archives with any names and links. Each
// line of entries is a kind (d, f, l for a symlink, h for a hard link), a name
// and a target.
func FuzzB644ExtractEntries(f *testing.F) {
	for _, entries := range []string{
		"d dir\nf dir/tool\nl dir/link tool\nh dir/hard dir/tool\n",
		"f ../out\n", "f /out\n", "l link ..\nf link/out\n", "l link ../..\n", "l a b\nl b a\nf a/x\n",
		"d a/b\nl a/b/up ../..\nl c a/b/up\nf c/out\n", "f a\\..\\..\\out\n", "h hard ../canary\n",
		"d x/y\nl x/y/up ../../z\nl x/y .\nf z\n", "l /usr/bin/a /usr/lib/a\n",
		// Each link alone stays inside, and together they lead to the parent.
		"l here .\nl out here/../canary\n",
	} {
		f.Add(entries, 0)
		f.Add(entries, 1)
	}

	f.Fuzz(func(t *testing.T, entries string, strip int) {
		if len(entries) > 4<<10 || strip < 0 {
			t.Skip()
		}

		plain := tarOf(t, entries)
		for _, data := range [][]byte{plain, zipOf(t, entries), debOf(plain)} {
			extractInside(t, data, strip)
		}
	})
}

// FuzzB644Extract7z unpacks 7z archives with any header and the right checksums,
// which FuzzB644Extract cannot guess.
func FuzzB644Extract7z(f *testing.F) {
	streams := "\x04\x06\x00\x01\x09\x04\x00\x07\x0b\x01\x00\x01\x01\x00\x0c\x04\x00\x00"
	name := "\x11\x0b\x00t\x00o\x00o\x00l\x00\x00\x00"
	link := "\x15\x06\x01\x00\x00\x80\xc0\xa1"

	f.Add("data", "\x01"+streams+"\x05\x01"+name+"\x00\x00", 0)
	f.Add("..\\x", "\x01"+streams+"\x05\x01"+name+link+"\x00\x00", 0)
	// More files, or more memory for a decompressor, than an archive can need.
	f.Add("data", "\x01"+streams+"\x05\xf0\xff\xff\xff\xff\x00\x00", 0)
	f.Add("data", "\x01\x04\x06\x00\x01\x09\x04\x00\x07\x0b\x01\x00\x01\x23\x03\x04\x01\x05\x06\x00\x00\x00\x80"+
		"\x0c\x04\x00\x00\x05\x01"+name+"\x00\x00", 0)
	// No streams, and a file that needs one.
	f.Add("", "\x01\x05\x01\x00\x00", 0)

	f.Fuzz(func(t *testing.T, packed, header string, strip int) {
		if len(packed)+len(header) > 8<<10 || strip < 0 {
			t.Skip()
		}

		data := sevenZipOf(packed, header)
		if used := extractInside(t, data, strip); used > maxAlloc {
			t.Errorf("unpacking %d bytes allocated %d MiB", len(data), used>>20)
		}
	})
}

// extractInside unpacks data and fails when that writes outside the target
// directory or leaves a link that leads outside it. An error of extract is fine.
// It returns how many bytes extract allocated.
func extractInside(t *testing.T, data []byte, strip int) uint64 {
	t.Helper()

	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	src, dest, canary := filepath.Join(parent, "src"), filepath.Join(parent, "dest"), filepath.Join(parent, "canary")
	for file, content := range map[string][]byte{src: data, canary: []byte("canary")} {
		if err := os.WriteFile(file, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.Mkdir(dest, 0o755); err != nil {
		t.Fatal(err)
	}

	var before, after runtime.MemStats

	runtime.ReadMemStats(&before)

	failed := extract(src, dest, strip)

	runtime.ReadMemStats(&after)

	used := after.TotalAlloc - before.TotalAlloc

	if held, err := os.ReadFile(canary); err != nil || string(held) != "canary" {
		t.Errorf("a file outside the target changed to %q, %v", held, err)
	}

	info, err := os.Stat(canary)
	if err != nil || info.Mode().Perm()&0o077 != 0 && runtime.GOOS != "windows" {
		t.Errorf("a file outside the target has a new mode %v, %v", info, err)
	}

	if around, err := os.ReadDir(parent); err != nil || len(around) != 3 {
		t.Errorf("the directory around the target holds %v, %v", around, err)
	}

	if failed != nil {
		return used
	}

	err = filepath.WalkDir(dest, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Type()&fs.ModeSymlink == 0 {
			return err
		}

		// A link that leads nowhere has no path to compare.
		if real, err := filepath.EvalSymlinks(file); err == nil && real != dest &&
			!strings.HasPrefix(real, dest+string(filepath.Separator)) {
			return fmt.Errorf("%s leads to %s", file, real)
		}

		return nil
	})
	if err != nil {
		t.Error(err)
	}

	return used
}

// archiveLines calls add for each line of entries.
func archiveLines(entries string, add func(kind, name, target string)) {
	for line := range strings.Lines(entries) {
		parts := append(strings.SplitN(strings.TrimSuffix(line, "\n"), " ", 3), "", "")
		add(parts[0], parts[1], parts[2])
	}
}

func tarOf(tb testing.TB, entries string) []byte {
	tb.Helper()

	var out bytes.Buffer

	w := tar.NewWriter(&out)

	archiveLines(entries, func(kind, name, target string) {
		hdr := &tar.Header{Name: name, Linkname: target, Mode: 0o755}

		switch kind {
		case "d":
			hdr.Typeflag = tar.TypeDir
		case "l":
			hdr.Typeflag = tar.TypeSymlink
		case "h":
			hdr.Typeflag = tar.TypeLink
		default:
			hdr.Typeflag, hdr.Linkname, hdr.Size = tar.TypeReg, "", 4
		}

		// The writer refuses a name that tar cannot hold.
		if w.WriteHeader(hdr) != nil || hdr.Typeflag != tar.TypeReg {
			return
		}

		if _, err := w.Write([]byte("data")); err != nil {
			tb.Fatal(err)
		}
	})

	if err := w.Close(); err != nil {
		tb.Fatal(err)
	}

	return out.Bytes()
}

func zipOf(tb testing.TB, entries string) []byte {
	tb.Helper()

	var out bytes.Buffer

	w := zip.NewWriter(&out)

	archiveLines(entries, func(kind, name, target string) {
		hdr := &zip.FileHeader{Name: name, Method: zip.Deflate}
		content := "data"

		switch kind {
		case "d":
			hdr.Name += "/"
			hdr.SetMode(fs.ModeDir | 0o755)
			hdr.Method, content = zip.Store, ""
		case "l":
			hdr.SetMode(fs.ModeSymlink | 0o777)

			content = target
		default:
			hdr.SetMode(0o755)
		}

		entry, err := w.CreateHeader(hdr)
		if err == nil {
			_, err = entry.Write([]byte(content))
		}

		// The writer refuses content for a name that ends in a slash.
		if err != nil {
			tb.Skip(err)
		}
	})

	if err := w.Close(); err != nil {
		tb.Skip(err)
	}

	return out.Bytes()
}

// sevenZipOf returns a 7z archive of the packed streams and header, with the right
// checksums.
func sevenZipOf(packed, header string) []byte {
	start := binary.LittleEndian.AppendUint64(nil, uint64(len(packed)))
	start = binary.LittleEndian.AppendUint64(start, uint64(len(header)))
	start = binary.LittleEndian.AppendUint32(start, crc32.ChecksumIEEE([]byte(header)))

	data := append(bytes.Clone(magic7z), 0, 4)
	data = binary.LittleEndian.AppendUint32(data, crc32.ChecksumIEEE(start))
	return append(append(append(data, start...), packed...), header...)
}

func debOf(data []byte) []byte {
	var out bytes.Buffer

	out.Write(magicAr)
	fmt.Fprintf(&out, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", "data.tar", 0, 0, 0, "100644", len(data))
	out.Write(data)

	return out.Bytes()
}

func TestB649A7zArchiveThatClaimsTooMuchIsRefusedBeforeItIsRead(t *testing.T) {
	const streams = "\x04\x06\x00\x01\x09\x04\x00\x07\x0b\x01\x00"

	for name, c := range map[string]struct{ header, want string }{
		"files":   {"\x01" + streams + "\x01\x01\x00\x0c\x04\x00\x00\x05\xf0\xff\xff\xff\xff\x00\x00", "claims 4294967295 entries"},
		"no room": {"\x01" + streams + "\x01\x01\x00\x0c\x04\x00\x00\x05\x05\x00\x00", "claims 5 entries"},
		"memory":  {"\x01" + streams + "\x01\x23\x03\x04\x01\x05\x06\x00\x00\x00\x80\x0c\x04\x00\x00\x05\x01\x00\x00", "needs 2048 MiB"},
	} {
		src, dest := filepath.Join(t.TempDir(), "src"), t.TempDir()
		if err := os.WriteFile(src, sevenZipOf("data", c.header), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := extract(src, dest, 0); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want an error with %q, got %v", name, c.want, err)
		}
	}
}

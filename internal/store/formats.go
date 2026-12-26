package store

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bodgit/sevenzip"
	"github.com/cavaliergopher/cpio"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"

	"github.com/y3owk1n/oku/internal/sandbox"
	"github.com/y3owk1n/oku/internal/tempdir"
	"github.com/y3owk1n/oku/internal/xz"
)

var (
	magicGzip  = []byte{0x1f, 0x8b}
	magicBzip2 = []byte("BZh")
	magicXZ    = []byte{0xfd, '7', 'z', 'X', 'Z', 0x00}
	magicZstd  = []byte{0x28, 0xb5, 0x2f, 0xfd}
	magicZip   = []byte("PK\x03\x04")
	magicAr    = []byte("!<arch>\n")
	magicRPM   = []byte{0xed, 0xab, 0xee, 0xdb}
	magicXar   = []byte("xar!")
	magic7z    = []byte{'7', 'z', 0xbc, 0xaf, 0x27, 0x1c}
	// magicOLE starts an OLE compound file, which is what an .msi is.
	magicOLE = []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}
)

// decompress wraps r according to the compression its first bytes show. Plain
// data comes back unchanged. The buffer matters, because the xz decoder reads a
// few bytes at a time, and without it each read is a system call.
func decompress(r io.Reader) (io.Reader, error) {
	buffered := bufio.NewReaderSize(r, 1<<20)

	head, err := buffered.Peek(6)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	switch {
	case bytes.HasPrefix(head, magicGzip):
		return gzip.NewReader(buffered)
	case bytes.HasPrefix(head, magicBzip2):
		return bzip2.NewReader(buffered), nil
	case bytes.HasPrefix(head, magicXZ):
		// The decoder allocates the dictionary before it reads any data, and the
		// header sets its size. xz -9 needs 64 MiB, and 128 MiB leaves room for more.
		return xz.NewReader(buffered, 1<<27)
	case bytes.HasPrefix(head, magicZstd):
		decoder, err := zstd.NewReader(buffered)
		if err != nil {
			return nil, err
		}

		return decoder.IOReadCloser(), nil
	default:
		return buffered, nil
	}
}

// un7z unpacks a 7z archive. An archive made on Windows has no unix modes, so
// oku writes its files with the default mode.
func un7z(f *os.File, root *os.Root, strip int) (err error) {
	// The 7z library panics on some damaged headers.
	defer func() {
		if cause := recover(); cause != nil {
			err = fmt.Errorf("%w: %v", errDamaged7z, cause)
		}
	}()

	info, err := f.Stat()
	if err != nil {
		return err
	}

	if err := check7z(f, info.Size()); err != nil {
		return err
	}

	archive, err := sevenzip.NewReader(f, info.Size())
	if err != nil {
		return err
	}

	files := newFileWriter(root)
	defer files.close()

	for _, entry := range archive.File {
		name, ok, err := stripPath(entry.Name, strip)
		if err != nil {
			return err
		}

		if !ok {
			continue
		}

		if err := unpackEntry(files, name, entry); err != nil {
			return fmt.Errorf("extract %s: %w", entry.Name, err)
		}
	}

	return nil
}

// undeb unpacks the data archive of a Debian package. It never reads the
// control archive, which holds the maintainer scripts.
func undeb(f *os.File, root *os.Root, strip int) error {
	if _, err := f.Seek(int64(len(magicAr)), io.SeekStart); err != nil {
		return err
	}

	for {
		header := make([]byte, 60)
		if _, err := io.ReadFull(f, header); err != nil {
			return errors.New("the package has no data archive")
		}

		name := strings.TrimRight(strings.TrimSpace(string(header[:16])), "/")

		size, err := strconv.ParseInt(strings.TrimSpace(string(header[48:58])), 10, 64)
		if err != nil {
			return fmt.Errorf("read the package: %w", err)
		}

		if strings.HasPrefix(name, "data.tar") {
			data, err := decompress(io.LimitReader(f, size))
			if err != nil {
				return err
			}

			return untarLinks(data, root, strip, true)
		}

		// Members are padded to an even length.
		if _, err := f.Seek(size+size%2, io.SeekCurrent); err != nil {
			return err
		}
	}
}

// unrpm unpacks the file payload of an RPM package. It never runs the scriptlets
// in the package header.
func unrpm(f *os.File, root *os.Root, strip int) error {
	format, err := rpmPayload(f)
	if err != nil {
		return err
	}

	if format != "cpio" {
		return fmt.Errorf("the payload is %s, and oku unpacks cpio payloads", format)
	}

	payload, err := decompress(f)
	if err != nil {
		return err
	}

	archive := cpio.NewReader(payload)

	files := newFileWriter(root)
	defer files.close()

	for {
		hdr, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return err
		}

		// An rpm names its files from the package root, as "/usr/bin/x" or
		// "./usr/bin/x". Neither is a path on this machine.
		name, ok, err := stripPath(strings.TrimLeft(hdr.Name, "/"), strip)
		if err != nil {
			return err
		}

		if !ok {
			continue
		}

		switch {
		case hdr.Mode.IsDir():
			err = root.MkdirAll(name, 0o755)
		case hdr.Mode&cpio.TypeSymlink == cpio.TypeSymlink:
			var target string

			target, err = rootedLink(name, hdr.Linkname, strip)
			if err == nil {
				err = writeSymlink(root, name, target)
			}
		case hdr.Mode.IsRegular():
			err = files.write(name, fs.FileMode(hdr.Mode.Perm()), hdr.ModTime, archive)
		}

		if err != nil {
			return fmt.Errorf("extract %s: %w", hdr.Name, err)
		}
	}
}

// images holds a lock per disk image file, because hdiutil refuses to attach
// an image a second time while it is attached.
var images sync.Map

// undmg copies the files of a macOS disk image. It mounts the image read-only
// without opening it in Finder, and runs nothing from it.
func undmg(src, dest string) (err error) {
	if runtime.GOOS != "darwin" {
		return errors.New("a .dmg can only be unpacked on macOS")
	}

	lock, _ := images.LoadOrStore(src, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	if err := detachLeftovers(src); err != nil {
		return err
	}

	mount, err := tempdir.Dir("dmg")
	if err != nil {
		return err
	}
	defer os.Remove(mount)

	attach := exec.Command(
		"/usr/bin/hdiutil", "attach", "-nobrowse", "-readonly", "-noverify", "-noautoopen",
		"-mountpoint", mount, src,
	)
	// An image with a license asks for a "Y" before it mounts.
	attach.Stdin = strings.NewReader("Y\n")

	if out, err := attach.CombinedOutput(); err != nil {
		return fmt.Errorf("mount the disk image: %w: %s", err, strings.TrimSpace(string(out)))
	}

	defer func() {
		out, detachErr := exec.Command("/usr/bin/hdiutil", "detach", "-force", mount).CombinedOutput()
		if detachErr != nil {
			err = errors.Join(err, fmt.Errorf(
				"detach the disk image at %s: %w: %s", mount, detachErr, strings.TrimSpace(string(out)),
			))
		}
	}()

	return copyImage(mount, dest)
}

// detachLeftovers detaches the image at src where an oku process that has
// exited left it mounted. hdiutil would refuse to attach it again.
func detachLeftovers(src string) error {
	points, err := tempdir.Mounted(src)
	if err != nil {
		return err
	}

	for _, point := range points {
		if !strings.HasPrefix(filepath.Base(point), "oku-dmg-") {
			return fmt.Errorf("the disk image %s is mounted at %s, eject it and try again", src, point)
		}

		if pid, alive := tempdir.Owner(point); alive {
			return fmt.Errorf("oku process %d has the disk image %s mounted, try again when it ends", pid, src)
		}

		if err := tempdir.Remove(point); err != nil {
			return err
		}
	}

	return nil
}

// copyImage copies a mounted image. It leaves out Finder's hidden files and
// links that point out of the image, such as the usual shortcut to /Applications.
// Every write goes through an os.Root. On a case-insensitive disk a link in the
// image can share a name with a directory that differs only in case, and the
// root stops a later write through that link from leaving dest.
func copyImage(mount, dest string) error {
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()

	var written atomic.Int64

	return filepath.WalkDir(mount, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(mount, path)
		if err != nil || rel == "." {
			return err
		}

		if strings.HasPrefix(filepath.Base(rel), ".") &&
			!strings.Contains(rel, string(filepath.Separator)) {
			if entry.IsDir() {
				return filepath.SkipDir
			}

			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		switch {
		case entry.IsDir():
			return root.MkdirAll(rel, 0o755)
		case info.Mode()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}

			resolved := filepath.Join(filepath.Dir(rel), link)
			if rooted(link) || resolved == ".." ||
				strings.HasPrefix(resolved, ".."+string(filepath.Separator)) {
				return nil
			}

			return root.Symlink(link, rel)
		case !info.Mode().IsRegular():
			// Opening a FIFO waits for a writer, and a device is no file of the app.
			return nil
		default:
			in, err := os.Open(path)
			if err != nil {
				return err
			}
			defer in.Close()

			out, err := root.OpenFile(rel, os.O_CREATE|os.O_WRONLY|os.O_EXCL, info.Mode().Perm()|0o600)
			if err != nil {
				return err
			}

			_, err = io.Copy(out, &unpackedReader{r: in, total: &written})
			if closeErr := out.Close(); err == nil {
				err = closeErr
			}

			return err
		}
	})
}

// unmsi unpacks a Windows installer package with "msiexec /a", the administrative
// install. It copies the package's files into dest and skips the install
// sequence, so it writes no registry entries, services or shortcuts. A package
// can author actions for the administrative sequence, and msiexec runs those.
func unmsi(src, dest string) error {
	if runtime.GOOS != "windows" {
		return errors.New("oku unpacks an .msi on Windows only, because it uses msiexec")
	}

	// msiexec wants the .msi ending, and the download cache names files by digest.
	// Each unpack gets its own directory, so two at once do not share the file.
	staging, err := os.MkdirTemp(filepath.Dir(dest), ".msi-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	named := filepath.Join(staging, "package.msi")
	if err := copyFileMode(src, named, 0o644); err != nil {
		return err
	}

	if err := administrativeInstall(named, dest); err != nil {
		return err
	}

	// The administrative install also puts a copy of the package into dest.
	return os.Remove(filepath.Join(dest, "package.msi"))
}

// msiexec is held while msiexec runs. Windows Installer runs one installation
// at a time and fails a second one with errBusyInstaller.
var msiexec sync.Mutex

// errBusyInstaller is the exit code of msiexec while another installation
// runs, ERROR_INSTALL_ALREADY_RUNNING.
const errBusyInstaller = 1618

// administrativeInstall runs "msiexec /a" for the package at named. While
// another program, such as Windows Update, installs something, it waits and
// tries again for a few minutes.
func administrativeInstall(named, dest string) error {
	msiexec.Lock()
	defer msiexec.Unlock()

	const tries, wait = 60, 3 * time.Second

	for try := 1; ; try++ {
		out, err := runUnpacker(dest, func(ctx context.Context) *exec.Cmd {
			return exec.CommandContext(ctx, "msiexec", "/a", named, "/qn", "/norestart", "TARGETDIR="+dest)
		})

		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == errBusyInstaller && try < tries {
			time.Sleep(wait)

			continue
		}

		if errors.As(err, &exit) && exit.ExitCode() == errBusyInstaller {
			return errors.New("msiexec /a: another installation is still running after 3 minutes, " +
				"try again when it ends")
		}

		if err != nil {
			return fmt.Errorf("msiexec /a: %w: %s", err, strings.TrimSpace(string(out)))
		}

		return nil
	}
}

// unpkg expands a macOS installer package into its payload files. pkgutil
// unpacks the scripts as files and does not run them.
func unpkg(src, dest string) error {
	if runtime.GOOS != "darwin" {
		return errors.New("a .pkg can only be unpacked on macOS")
	}

	// pkgutil requires a directory that does not exist yet.
	expanded := filepath.Join(dest, "expanded")

	home, _ := os.UserHomeDir()

	// pkgutil reads the download and writes to dest, and needs nothing else of
	// the user's. Where the host cannot sandbox, it runs without a sandbox.
	out, err := runUnpacker(dest, func(ctx context.Context) *exec.Cmd {
		cmd, _ := sandbox.Command(ctx, sandbox.Spec{
			Argv: []string{"/usr/sbin/pkgutil", "--expand-full", src, expanded},
			Dir:  dest, Env: os.Environ(), Home: home, Readable: []string{src}, Writable: []string{dest},
		})

		return cmd
	})
	if err != nil {
		return fmt.Errorf(
			"expand the installer package: %w: %s",
			err,
			strings.TrimSpace(string(out)),
		)
	}

	entries, err := os.ReadDir(expanded)
	if err != nil {
		return err
	}

	// A flat package is one component, a distribution holds one per folder.
	if err := settlePayload(expanded); err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			if err := settlePayload(filepath.Join(expanded, entry.Name())); err != nil {
				return err
			}
		}

		if err := os.Rename(
			filepath.Join(expanded, entry.Name()),
			filepath.Join(dest, entry.Name()),
		); err != nil {
			return err
		}
	}

	return os.Remove(expanded)
}

// settlePayload reads where a component installs its payload, and changes the
// links and the folder of the payload that depend on that location.
func settlePayload(component string) error {
	payload := filepath.Join(component, "Payload")

	if info, err := os.Lstat(payload); err != nil || !info.IsDir() {
		return nil
	}

	data, err := os.ReadFile(filepath.Join(component, "PackageInfo"))
	if err != nil {
		return err
	}

	var info struct {
		InstallLocation string `xml:"install-location,attr"`
	}
	if err := xml.Unmarshal(data, &info); err != nil {
		return fmt.Errorf("read the PackageInfo of %s: %w", filepath.Base(component), err)
	}

	location := path.Clean("/" + info.InstallLocation)

	if err := relativeLinks(payload, location); err != nil {
		return err
	}

	return nameBundlePayload(payload, path.Base(location))
}

// relativeLinks makes each absolute symlink of payload to a path under location
// relative, since payload holds the files of location. It leaves a link to
// another path, which linksInside refuses.
func relativeLinks(payload, location string) error {
	root, err := os.OpenRoot(payload)
	if err != nil {
		return err
	}
	defer root.Close()

	return filepath.WalkDir(payload, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Type()&fs.ModeSymlink == 0 {
			return err
		}

		name, err := filepath.Rel(payload, file)
		if err != nil {
			return err
		}

		target, err := root.Readlink(name)
		if err != nil || !path.IsAbs(target) {
			return err
		}

		inside, err := filepath.Rel(location, target)
		if err != nil || !filepath.IsLocal(inside) {
			return err
		}

		relative, err := filepath.Rel(filepath.Dir(name), inside)
		if err != nil {
			return err
		}

		if err := root.Remove(name); err != nil {
			return err
		}

		return root.Symlink(relative, name)
	})
}

// nameBundlePayload moves a component's payload into a folder named after the
// bundle it installs. A component with install-location="/Applications/Tool.app"
// may hold only Contents at the top of its payload, which the installer puts
// inside Tool.app.
func nameBundlePayload(payload, bundle string) error {
	if info, err := os.Stat(filepath.Join(payload, "Contents")); err != nil || !info.IsDir() || path.Ext(bundle) == "" {
		return nil
	}

	moved := payload + ".bundle"
	if err := os.Mkdir(moved, 0o755); err != nil {
		return err
	}

	if err := os.Rename(payload, filepath.Join(moved, bundle)); err != nil {
		return err
	}

	return os.Rename(moved, payload)
}

func copyFileMode(source, dest string, mode fs.FileMode) error {
	if err := copyFile(source, dest); err != nil {
		return err
	}

	return os.Chmod(dest, mode)
}

// isDiskImage reports whether f ends with the "koly" trailer of a macOS disk
// image, which has no signature at its start.
func isDiskImage(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Size() < 512 {
		return false
	}

	trailer := make([]byte, 4)
	if _, err := f.ReadAt(trailer, info.Size()-512); err != nil {
		return false
	}

	return string(trailer) == "koly"
}

// expandPackages expands each installer package at the top of an unpacked disk
// image into a folder of the same name, when the image holds no app. Such an
// image, as Zulu and Karabiner ship, only carries the package.
func expandPackages(dest string) error {
	entries, err := os.ReadDir(dest)
	if err != nil {
		return err
	}

	var packages []string

	for _, entry := range entries {
		switch filepath.Ext(entry.Name()) {
		case ".app":
			return nil
		case ".pkg":
			// A bundle package is a folder, which pkgutil does not read.
			if entry.Type().IsRegular() {
				packages = append(packages, entry.Name())
			}
		}
	}

	for _, name := range packages {
		file := filepath.Join(dest, name)
		moved := file + ".file"

		if err := os.Rename(file, moved); err != nil {
			return err
		}

		if err := os.Mkdir(file, 0o755); err != nil {
			return err
		}

		if err := unpkg(moved, file); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}

		if err := os.Remove(moved); err != nil {
			return err
		}
	}

	return nil
}

// unpackedSize returns the bytes of the regular files under dir.
func unpackedSize(dir string) int64 {
	var size int64

	_ = filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			if info, err := entry.Info(); err == nil {
				size += info.Size()
			}
		}

		return nil
	})

	return size
}

// runUnpacker runs the command of a system tool that unpacks a download into
// dir, and stops it once dir holds more than maxUnpacked bytes. oku cannot count
// what the tool writes, so it measures dir every second.
func runUnpacker(dir string, command func(context.Context) *exec.Cmd) ([]byte, error) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	var out bytes.Buffer

	cmd := command(ctx)
	cmd.Stdout, cmd.Stderr = &out, &out

	done := make(chan error, 1)
	go func() { done <- sandbox.Run(cmd) }()

	tick := time.NewTicker(time.Second)
	defer tick.Stop()

	for {
		select {
		case err := <-done:
			if err == nil && unpackedSize(dir) > maxUnpacked {
				err = errUnpackedTooLarge
			}

			return out.Bytes(), err
		case <-tick.C:
			if unpackedSize(dir) > maxUnpacked {
				stop()
				<-done //nolint:errcheck

				return out.Bytes(), errUnpackedTooLarge
			}
		}
	}
}

package profile

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/y3owk1n/oku/internal/junction"
	"github.com/y3owk1n/oku/internal/shim"
)

// point makes "current" name the generation directory gen. Windows users cannot
// create symlinks without extra rights, so "current" is a directory junction.
// Windows cannot rename over a junction either, so the new one is made beside it
// and the old one moves aside first. Between those two renames there is no
// "current", for far less time than mklink takes.
func (p *Profile) point(gen string) error {
	link := filepath.Join(p.dir, current)
	tmp, old := link+".tmp", link+".old"

	// Either may be left by a switch that was killed. Remove deletes a junction,
	// not what it points at.
	for _, path := range []string{tmp, old} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("activate generation: %w", err)
		}
	}

	target := filepath.Join(p.dir, gen)

	if err := junction.Make(tmp, target); err != nil {
		return fmt.Errorf("activate generation: %w", err)
	}

	if err := os.Rename(link, old); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("activate generation: %w", err)
	}

	if err := os.Rename(tmp, link); err != nil {
		return fmt.Errorf("activate generation: %w", errors.Join(err, os.Rename(old, link)))
	}

	if err := os.Remove(old); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("activate generation: %w", err)
	}

	return nil
}

// linkEntry creates dest in a generation for the store file target. A
// program becomes a shim, which also puts the bin directories of the package's
// deps on PATH so that Windows finds their DLLs. Any other file is a hard link.
//
// dest is <data>/oku/profiles/<profile>/trees/<key>/bin/<name>.exe, and the
// shims of every profile share <data>/oku/shims.
func linkEntry(target, dest string, pkg Package) error {
	return linkFile(target, dest, filepath.Join(filepath.Dir(dest), "..", "..", "..", "..", "..", "shims"), pkg)
}

// SessionBin returns the directory that an oku shell or run puts on PATH for
// pkg. The store holds only a spec file for a wrapper, so SessionBin fills dir
// with the shims that a profile would hold. shims is <data>/oku/shims.
func SessionBin(pkg Package, dir, shims string) (string, error) {
	bin := filepath.Join(pkg.StorePath, "bin")

	entries, err := os.ReadDir(bin)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if err := linkFile(filepath.Join(bin, entry.Name()), filepath.Join(dir, entry.Name()), shims, pkg); err != nil {
			return "", err
		}
	}

	return dir, nil
}

// linkFile is linkEntry with the directory of the shared shims.
func linkFile(target, dest, shims string, pkg Package) error {
	// A wrapper is a shim spec that the store wrote. Its shim goes beside a copy
	// of the spec that also names the dep directories.
	wrapper := strings.EqualFold(filepath.Ext(target), shim.Ext)
	if wrapper {
		dest = strings.TrimSuffix(dest, filepath.Ext(dest)) + ".exe"
	}

	if !wrapper && !strings.EqualFold(filepath.Ext(target), ".exe") {
		return linkReal(target, dest)
	}

	// A program of the package has a spec beside it in the store, which names the
	// program's file in the download. That spec makes the shim, so this copy of
	// the program needs no link.
	if !wrapper && shim.Has(target) {
		return nil
	}

	source, err := shimSource(shims)
	if err != nil {
		return err
	}

	if err := hardLinkOrCopy(source, dest); err != nil {
		return err
	}

	spec := shim.Spec{Target: target}

	if wrapper {
		if spec, err = shim.Read(target); err != nil {
			return err
		}
	}

	// Windows looks for a program's DLLs beside the file it started, which is
	// a link in bin, and then on PATH. The DLLs sit beside the real files in the
	// download of the package and of each dep.
	downloads := []string{filepath.Join(pkg.StorePath, "pkg")}

	// A build dep, such as a compiler, stays off the program's PATH.
	for _, dep := range pkg.Closure {
		if slices.Contains(pkg.BuildOnly, dep) {
			continue
		}

		spec.Dirs = append(spec.Dirs, filepath.Join(dep, "bin"))
		downloads = append(downloads, filepath.Join(dep, "pkg"))
	}

	for _, dir := range downloads {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			spec.Dirs = append(spec.Dirs, dir)
		}
	}

	return shim.Write(dest, spec)
}

// linkDir makes link a directory junction to target, which every Windows user
// may create.
func linkDir(target, link string) error {
	return junction.Make(link, target)
}

// linkFolders is false, since a folder link is a junction, and each one takes a
// cmd process to make.
const linkFolders = false

// linkVersion names the running oku.exe, which every shim is a copy of, so a new
// oku builds new shims.
func linkVersion() string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}

	info, err := os.Stat(self)
	if err != nil {
		return ""
	}

	return fmt.Sprintf("oku-%d-%d", info.Size(), info.ModTime().Unix())
}

// shimSource returns a copy of the running oku.exe in dir, and makes it when it
// is missing. Shims are hard links to that copy and not to oku.exe itself,
// because Windows refuses to delete any link to a program that is running, and
// "oku gc" deletes shims while oku runs. The name holds the size and time of
// oku.exe, so an updated oku gets a new copy.
func shimSource(dir string) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}

	info, err := os.Stat(self)
	if err != nil {
		return "", err
	}

	source := filepath.Join(dir, fmt.Sprintf("oku-%d-%d.exe", info.Size(), info.ModTime().Unix()))
	if _, err := os.Stat(source); err == nil {
		return source, nil
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	// This must be a copy. A hard link would be the running program again.
	os.Remove(source + ".tmp")

	if err := copyFile(self, source+".tmp"); err != nil {
		return "", err
	}

	return source, os.Rename(source+".tmp", source)
}

// linkReal links dest to the file or the folder that target names. The store
// holds a relative symlink when the user may create one. A hard link to that
// symlink would point nowhere from the profile.
func linkReal(target, dest string) error {
	info, err := os.Lstat(target)
	if err != nil {
		return err
	}

	if info.Mode()&os.ModeSymlink == 0 {
		return hardLinkOrCopy(target, dest)
	}

	if target, err = filepath.EvalSymlinks(target); err != nil {
		return err
	}

	if info, err = os.Stat(target); err != nil {
		return err
	}

	if info.IsDir() {
		return linkDir(target, dest)
	}

	return hardLinkOrCopy(target, dest)
}

// hardLinkOrCopy copies when source and dest are on different volumes.
func hardLinkOrCopy(source, dest string) error {
	if err := os.Link(source, dest); err == nil {
		return nil
	}

	return copyFile(source, dest)
}

func copyFile(source, dest string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		out.Close()

		return err
	}

	return out.Close()
}

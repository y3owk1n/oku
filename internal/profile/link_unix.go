//go:build !windows

package profile

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/y3owk1n/oku/internal/durable"
)

// point makes "current" name the generation directory gen. Rename replaces the
// link in one step, so the link exists at every moment.
func (p *Profile) point(gen string) error {
	tmp := filepath.Join(p.dir, current+".tmp")
	os.Remove(tmp)

	if err := os.Symlink(gen, tmp); err != nil {
		return fmt.Errorf("activate generation: %w", err)
	}

	if err := os.Rename(tmp, filepath.Join(p.dir, current)); err != nil {
		return fmt.Errorf("activate generation: %w", err)
	}

	durable.SyncDir(p.dir)

	return nil
}

// linkDir makes link a relative symlink to the directory target, so that a
// profile keeps working when its directory moves.
func linkDir(target, link string) error {
	rel, err := filepath.Rel(filepath.Dir(link), target)
	if err != nil {
		return err
	}

	return os.Symlink(rel, link)
}

// linkFolders lets a tree link a whole folder of a package, since a symlink
// names a folder as well as a file.
const linkFolders = true

// linkVersion is empty, since a symlink holds nothing of oku.
func linkVersion() string {
	return ""
}

// linkEntry creates dest in a generation for the store file target.
func linkEntry(target, dest string, _ Package) error {
	return os.Symlink(target, dest)
}

// SessionBin returns the directory that an oku shell or run puts on PATH for
// pkg, which is the bin in the store. Only Windows uses dir and shims.
func SessionBin(pkg Package, _, _ string) (string, error) {
	return filepath.Join(pkg.StorePath, "bin"), nil
}

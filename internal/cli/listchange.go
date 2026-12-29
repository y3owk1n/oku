package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/lock"
	"github.com/y3owk1n/oku/internal/ref"
)

// listChange is what changed in an included list since oku.lock pinned it.
type listChange struct {
	// text is whether the list itself changed. before is the content oku.lock
	// pinned, or nil when oku cannot read it again.
	text          bool
	before, after []byte
	// files are the changed files of the repo that the list places.
	files []fileChange
}

func (c listChange) any() bool { return c.text || len(c.files) > 0 }

// fileChange is one changed file of a repo. what says how it changed, and lines
// is a textDiff.
type fileChange struct {
	path, what string
	lines      []string
}

// changeOf compares the included list r at the commit oku.lock pinned with the
// one oku fetched now, which parses as l and has the sha256 digest.
func (m *merger) changeOf(
	r ref.Ref, pinned lock.Include, fetched ref.Fetched, l *list.List, digest string,
) (listChange, error) {
	change := listChange{text: pinned.SHA256 != digest, before: fetched.Data, after: fetched.Data}

	if change.text {
		change.before = nil

		if pinned.Commit != "" {
			if old, err := m.fetcher.Fetch(m.ctx, r, pinned.Commit, ref.List); err == nil {
				change.before = old.Data
			}
		}
	}

	dir := path.Dir(fetched.Path)

	placed := repoPaths(l, dir)
	if len(placed) == 0 || fetched.Commit == "" || fetched.Commit == pinned.Commit {
		return change, nil
	}

	if err := inRepo(l, dir); err != nil {
		return change, err
	}

	now, err := m.tree(r, fetched.Commit)
	if err != nil {
		return change, err
	}

	// The user has seen the files that the pinned list placed. oku shows any
	// other file in full, and every file when it cannot read the pinned commit
	// again.
	var (
		before   string
		approved map[string]bool
	)

	if old, err := list.Parse(change.before, r.String()); err == nil && change.before != nil {
		if before, err = m.tree(r, pinned.Commit); err == nil {
			approved = repoPaths(old, dir)
		}
	}

	was, is := map[string]repoFile{}, map[string]repoFile{}

	for _, p := range slices.Sorted(maps.Keys(placed)) {
		if err := readRepo(now, p, placed[p], is); err != nil {
			return change, err
		}

		if _, ok := approved[p]; ok {
			if err := readRepo(before, p, placed[p], was); err != nil {
				return change, err
			}
		}
	}

	all := maps.Clone(is)
	maps.Copy(all, was)

	for _, p := range slices.Sorted(maps.Keys(all)) {
		old, had := was[p]
		file, has := is[p]

		if f, changed := compareFiles(old, file, had, has); changed {
			f.path = p
			change.files = append(change.files, f)
		}
	}

	return change, nil
}

// repoPaths returns the paths in the repo of l, a list in its directory dir, of
// the files that [files] and [secrets] name, and whether each one is encrypted.
func repoPaths(l *list.List, dir string) map[string]bool {
	paths := map[string]bool{}

	add := func(p string, secret bool) {
		if p != "" && !strings.HasPrefix(p, pkgPrefix) {
			paths[path.Join(dir, filepath.ToSlash(p))] = secret
		}
	}

	for _, f := range l.Files {
		add(f.Link, false)
		add(f.Render, false)
		add(f.Secret, true)
		add(f.Merge, false)
	}

	for _, s := range l.Secrets {
		add(s.File, true)
	}

	return paths
}

// repoFile is one file of a repo.
type repoFile struct {
	data               []byte
	executable, secret bool
}

// readRepo adds the file p of the repo in root to files, or each file under it
// when p is a directory. It follows links, since the program that opens a
// placed file follows them too. For a link out of the repo it adds the path that
// the link names.
func readRepo(root, p string, secret bool, files map[string]repoFile) error {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}

	// Links can lead to one directory many times, or into a loop.
	seen := map[string]bool{}

	var read func(p string) error

	read = func(p string) error {
		at := filepath.Join(root, filepath.FromSlash(p))

		full, err := filepath.EvalSymlinks(at)
		inside := false

		if err == nil {
			rel, relErr := filepath.Rel(root, full)
			inside = relErr == nil && filepath.IsLocal(rel)
		}

		if !inside {
			if link, linkErr := os.Readlink(at); linkErr == nil {
				files[p] = repoFile{data: []byte("a link to " + link + "\n")}

				return nil
			}

			// resolveFiles reports a file that is not there.
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}

			return err
		}

		info, err := os.Stat(full)
		if err != nil {
			return err
		}

		if !info.IsDir() {
			data, err := os.ReadFile(full)
			files[p] = repoFile{data: data, executable: info.Mode()&0o100 != 0, secret: secret}

			return err
		}

		if seen[full] {
			return nil
		}

		seen[full] = true

		entries, err := os.ReadDir(full)
		if err != nil {
			return err
		}

		for _, entry := range entries {
			if err := read(path.Join(p, entry.Name())); err != nil {
				return err
			}
		}

		return nil
	}

	return read(p)
}

// compareFiles says how a file changed from old to now. had and has say whether
// each exists.
func compareFiles(old, now repoFile, had, has bool) (fileChange, bool) {
	if had && has && bytes.Equal(old.data, now.data) && old.executable == now.executable {
		return fileChange{}, false
	}

	f := fileChange{what: "changed"}

	switch {
	case !had:
		f.what = "is new"
	case !has:
		f.what = "is gone"
	case !old.executable && now.executable:
		f.what = "is a program now"
	}

	binary := func(data []byte) bool { return !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 }

	switch {
	case old.secret || now.secret:
		f.what += ", and it is encrypted"
	case binary(old.data) || binary(now.data):
		f.what += ", and it is not text"
	default:
		f.lines = textDiff(string(old.data), string(now.data))
	}

	return f, true
}

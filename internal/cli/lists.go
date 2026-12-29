package cli

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/y3owk1n/oku/internal/host"
	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/lock"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/platform"
	"github.com/y3owk1n/oku/internal/ref"
)

// maxIncludeDepth is the deepest nesting of includes that merge follows.
const maxIncludeDepth = 8

// listed is one package of the merged list.
type listed struct {
	entry list.Entry
	ref   ref.Ref
	// from is the ref of the included list that declares the package, or empty
	// for the user's own list.
	from string
	// commit is the commit of the remote list that names the package by a
	// relative path, where oku reads the manifest when the lock pins none.
	commit string
	// list numbers the list that names the package in the order merge reads
	// them, and scope is the when of the includes that lead to that list.
	list  int
	scope platform.When
}

// merger resolves includes into one package set.
// fileKey names one [files] entry across the merged lists.
type fileKey struct {
	target string
	// when is the entry's when as TOML, since a When is no map key.
	when string
}

type merger struct {
	ctx     context.Context
	fetcher *ref.Fetcher
	locked  *lock.Lock
	// With refresh, merge reads includes at their newest commit, and takes
	// changed content once refresh accepts it.
	refresh listReview
	// tree returns a directory with the files of a repo at a commit.
	tree func(r ref.Ref, commit string) (string, error)
	// project is set for a project list, which may not place files.
	project  string
	packages map[string]listed
	// files is keyed by the target as the list has it.
	// files is keyed by target and when, so a later list overrides an entry
	// only when both agree, and two lists may write one target on other
	// platforms.
	files map[fileKey]listedFile
	vars  map[string]string
	// runtimes holds each interpreter's package, with its ref resolved against
	// the list that names it.
	runtimes map[string]manifest.Dep
	// secrets is keyed by the name in [secrets].
	secrets map[string]listedSecret
	// settings is keyed by backend, domain and key.
	settings map[[3]string]list.Setting
	// host is keyed by the name in [host].
	host     map[string]host.Requirement
	includes []lock.Include
	seen     map[string]bool
	// lists counts the lists merge has read.
	lists int
}

// merged is a list with its includes merged under it.
type merged struct {
	packages map[string]listed
	// files is sorted by target.
	files    []listedFile
	vars     map[string]string
	runtimes map[string]manifest.Dep
	secrets  map[string]listedSecret
	// settings is sorted by backend, domain and key.
	settings []list.Setting
	// host is sorted by name.
	host     []host.Requirement
	includes []lock.Include
	// own is the user's own list, without its includes.
	own *list.List
}

// lockPlatforms returns the platforms besides the host that oku.lock pins a
// package of own for, limited to those when matches, and whether each one must
// resolve. [lock] platforms names them, and they must. Without it oku pins the
// host alone.
func (e env) lockPlatforms(
	own *list.List,
	when platform.When,
) ([]platform.Platform, bool) {
	strict := len(own.LockPlatforms) > 0

	var platforms []platform.Platform

	// A package for another machine of this platform is pinned for it too.
	for _, p := range own.LockPlatforms {
		if (p != platform.Host() || !when.Here()) && when.Matches(p) {
			platforms = append(platforms, p)
		}
	}

	return platforms, strict
}

// listReview accepts or refuses what changed in the included list at r.
type listReview func(r ref.Ref, change listChange) error

// loadList reads the global list and merges its includes under it. An included
// list is read at the commit oku.lock pinned and must still have the pinned
// hash, unless refresh is set. Then it is read at its newest commit, and
// refresh reviews content that changed.
func (e env) loadList(
	ctx context.Context,
	opts Options,
	locked *lock.Lock,
	refresh listReview,
) (merged, error) {
	own, err := list.Read(e.ListPath())
	if err != nil {
		return merged{}, err
	}

	found, err := e.untrusted()
	if err != nil {
		return merged{}, err
	}

	if found != nil {
		return merged{}, *found
	}

	m := &merger{
		ctx:      ctx,
		fetcher:  e.Fetcher(opts.Options),
		locked:   locked,
		refresh:  refresh,
		tree:     func(r ref.Ref, commit string) (string, error) { return e.repoTree(ctx, opts, r, commit) },
		project:  e.Project,
		packages: map[string]listed{},
		files:    map[fileKey]listedFile{},
		vars:     map[string]string{},
		runtimes: map[string]manifest.Dep{},
		secrets:  map[string]listedSecret{},
		settings: map[[3]string]list.Setting{},
		host:     map[string]host.Requirement{},
		seen:     map[string]bool{},
	}

	if err := m.merge(own, e.ListPath(), filepath.Dir(e.ListPath()), nil, "", nil, 0); err != nil {
		return merged{}, err
	}

	files := make([]listedFile, 0, len(m.files))
	for _, key := range slices.SortedFunc(maps.Keys(m.files), func(a, b fileKey) int {
		return cmp.Or(
			cmp.Compare(a.target, b.target),
			cmp.Compare(a.when, b.when),
		)
	}) {
		files = append(files, m.files[key])
	}

	keys := slices.SortedFunc(maps.Keys(m.settings), func(a, b [3]string) int {
		return slices.Compare(a[:], b[:])
	})

	settings := make([]list.Setting, 0, len(keys))
	for _, key := range keys {
		settings = append(settings, m.settings[key])
	}

	return merged{
		packages: m.packages, files: files, vars: m.vars, runtimes: m.runtimes, secrets: m.secrets,
		settings: settings, includes: m.includes, own: own,
		host: slices.SortedFunc(maps.Values(m.host), func(a, b host.Requirement) int {
			return cmp.Compare(a.Name, b.Name)
		}),
	}, nil
}

// remoteList is where a list that came from a URL or a repo was read.
type remoteList struct {
	ref ref.Ref
	got ref.Fetched
}

// merge adds l's includes and then l's own packages, so a package in l overrides
// the same name from anything l includes. dir is where l's relative paths start,
// and it is empty for a list that came from a URL or a repo. For such a list,
// remote says where oku read it, and a relative path in it names a file beside
// it there. when is the when of the includes that lead to l, which each
// package and file of l takes on top of its own.
func (m *merger) merge(
	l *list.List,
	origin, dir string,
	remote *remoteList,
	from string,
	when platform.When,
	depth int,
) error {
	if depth > maxIncludeDepth {
		return fmt.Errorf("%s: includes are nested more than %d deep", origin, maxIncludeDepth)
	}

	id := m.lists
	m.lists++

	parse := func(s string) (ref.Ref, error) {
		if remote != nil && ref.IsRelative(s) {
			return ref.Beside(remote.ref, remote.got, s)
		}

		r, err := ref.ParseIn(dir, s)
		if err != nil {
			return r, err
		}

		if remote != nil && (r.Kind == ref.File || r.OnDisk() && !remote.ref.OnDisk()) {
			return r, fmt.Errorf("a remote list cannot point at the local path %s", s)
		}

		return r, nil
	}

	for _, include := range l.Include {
		r, err := parse(include.Ref)
		if err != nil {
			return fmt.Errorf("%s: include: %w", origin, err)
		}

		if r.Version != "" {
			return fmt.Errorf(
				"%s: include %s takes no @version, since oku follows the list it names", origin, include.Ref,
			)
		}

		// oku skips a list whose when no machine can match. It reads every other
		// one, even on a machine its when leaves out, so oku.lock pins the same
		// lists everywhere.
		scope, applies := when.And(include.When)
		if !applies {
			continue
		}

		if m.seen[r.String()] {
			return fmt.Errorf("%s: %s is included twice or includes itself", origin, r)
		}

		m.seen[r.String()] = true

		pinned, _ := m.locked.FindInclude(r.String())

		pin := pinned
		if m.refresh != nil {
			pin = lock.Include{}
		}

		// A list beside a remote one is read at the same commit.
		if remote != nil && ref.IsRelative(include.Ref) {
			pin.Commit = remote.got.Commit
		}

		fetched, err := m.fetcher.Fetch(m.ctx, r, pin.Commit, ref.List)
		if err != nil {
			return fmt.Errorf("include %s: %w", r, err)
		}

		sum := sha256.Sum256(fetched.Data)
		digest := hex.EncodeToString(sum[:])

		// A list on this machine is the user's own file, like oku.toml itself, so
		// oku reads it as it is. The pin protects against a list that changes
		// somewhere else.
		local := r.Kind == ref.File

		if !local && pin.SHA256 != "" && pin.SHA256 != digest {
			return fmt.Errorf(
				"include %s: the included list changed since oku.lock was written\n"+
					"run `oku update` to accept it", r,
			)
		}

		sub, err := list.Parse(fetched.Data, r.String())
		if err != nil {
			return err
		}

		if !local && m.refresh != nil && pinned.SHA256 != "" {
			change, err := m.changeOf(r, pinned, fetched, sub, digest)
			if err != nil {
				return fmt.Errorf("include %s: %w", r, err)
			}

			if change.any() {
				if err := m.refresh(r, change); err != nil {
					return err
				}
			}
		}

		if local {
			digest = ""
		}

		m.includes = append(m.includes, lock.Include{
			Ref:    r.String(),
			Commit: fetched.Commit,
			SHA256: digest,
		})

		subDir, subRemote := "", &remoteList{ref: r, got: fetched}
		if r.Kind == ref.File {
			subDir, subRemote = filepath.Dir(r.Location), nil
		}

		if err := m.merge(sub, r.String(), subDir, subRemote, r.String(), scope, depth+1); err != nil {
			return err
		}
	}

	for name, entry := range l.Packages {
		r, err := parse(entry.Ref)
		if err != nil {
			return fmt.Errorf("%s: packages.%s: %w", origin, name, err)
		}

		// The version of a ref string would be dropped for the entry's.
		if r.Version != "" {
			at := strings.LastIndex(entry.Ref, "@")

			return fmt.Errorf("%s: packages.%s: write the version on its own, as %s = { ref = %q, version = %q }",
				origin, name, name, entry.Ref[:at], r.Version)
		}

		r.Version = entry.Version

		commit := ""
		if remote != nil && ref.IsRelative(entry.Ref) {
			commit = remote.got.Commit
		}

		// oku leaves out a package whose when no machine can match.
		var applies bool
		if entry.When, applies = when.And(entry.When); !applies {
			continue
		}

		pkg := listed{entry: entry, ref: r, from: from, commit: commit, list: id, scope: when}
		if err := m.addPackage(name, pkg, origin); err != nil {
			return err
		}
	}

	// A list at a URL has no directory oku can download, only single files.
	if remote != nil && remote.ref.Kind == ref.HTTP && (len(l.Files) > 0 || len(l.Secrets) > 0) {
		return fmt.Errorf(
			"%s: a list at a URL cannot hold [files] or [secrets], put it in a repo", origin,
		)
	}

	// A remote list's files come from its repo, so their paths must stay in it.
	var repoDir string
	if remote != nil {
		repoDir = path.Dir(remote.got.Path)

		if err := inRepo(l, repoDir); err != nil {
			return fmt.Errorf("%s: %w", origin, err)
		}
	}

	// The shell reads [env] from the list itself, so an included list's would
	// never apply.
	if depth > 0 && len(l.Env) > 0 {
		return fmt.Errorf("%s has [env], and only the list that includes it may set variables", origin)
	}

	// A cloned repo must not write into the home directory.
	if m.project != "" && len(l.Files) > 0 {
		return fmt.Errorf("%s has [files], and only the global list may place files", origin)
	}

	if m.project != "" && len(l.Vars) > 0 {
		return fmt.Errorf("%s has [vars], which only the global list uses", origin)
	}

	switch {
	case len(l.Secrets) == 0:
	case m.project != "":
		return fmt.Errorf("%s has [secrets], and only the global list may hold secrets", origin)
	}

	if m.project != "" && len(l.Settings) > 0 {
		return fmt.Errorf(
			"%s has [%s], and only the global list may change settings",
			origin,
			l.Settings[0].Backend,
		)
	}

	// A runtime decides how oku infers a package, which oku.lock pins for every
	// machine, so it cannot depend on the machine.
	if len(when) > 0 && len(l.Runtimes) > 0 {
		return fmt.Errorf("%s has [runtimes], and a list included under a when may not set them", origin)
	}

	for _, file := range l.Files {
		var applies bool
		if file.When, applies = when.And(file.When); applies {
			m.files[fileKey{file.Target, file.When.TOML()}] = listedFile{
				file: file, dir: dir, remote: remote, repoDir: repoDir,
			}
		}
	}

	// Secrets, variables, settings and [host] have no when of their own, so
	// those of a list included under a when apply only where it holds.
	if !when.Here() {
		return nil
	}

	for name, s := range l.Secrets {
		m.secrets[name] = listedSecret{secret: s, dir: dir, remote: remote, repoDir: repoDir}
	}

	// A later list overrides a variable or a setting of an earlier one, like a
	// package.
	maps.Copy(m.vars, l.Vars)
	maps.Copy(m.host, l.Host)

	for name, d := range l.Runtimes {
		r, err := parse(d.Ref)
		if err != nil {
			return fmt.Errorf("%s: runtimes.%s: %w", origin, name, err)
		}

		d.Ref = r.String()
		m.runtimes[name] = d
	}

	for _, s := range l.Settings {
		m.settings[[3]string{s.Backend, s.Domain, s.Key}] = s
	}

	return nil
}

// addPackage puts pkg, which the list origin names, in the merged list. It
// overrides the same name from a list that origin includes, or from a list
// included under the same when. Two lists included under different when must
// agree on the package, which then applies wherever either does.
func (m *merger) addPackage(name string, pkg listed, origin string) error {
	before, named := m.packages[name]
	if !named || before.list > pkg.list || before.scope.TOML() == pkg.scope.TOML() {
		m.packages[name] = pkg

		return nil
	}

	a, b := before.entry, pkg.entry
	a.When, b.When = nil, nil

	if !reflect.DeepEqual(a, b) || before.ref.String() != pkg.ref.String() || before.commit != pkg.commit {
		return fmt.Errorf(
			"%s: packages.%s differs from the one in %s, which is included under another when\n"+
				"give both the same settings, or name %s in the list that includes them",
			origin, name, before.from, name,
		)
	}

	pkg.entry.When = either(before.entry.When, pkg.entry.When)
	pkg.scope = either(before.scope, pkg.scope)
	m.packages[name] = pkg

	return nil
}

// either returns the When that matches where a or b does.
func either(a, b platform.When) platform.When {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}

	return append(slices.Clone(a), b...)
}

// inRepo fails when a path of the [files] or [secrets] of l, a list in the
// directory dir of a repo, is absolute or leaves the repo. Only a link may name
// a file of a package, and that path must stay inside the package.
func inRepo(l *list.List, dir string) error {
	check := func(what, p string) error {
		if p == "" {
			return nil
		}

		if filepath.IsAbs(p) || strings.HasPrefix(p, "/") ||
			!filepath.IsLocal(filepath.FromSlash(path.Join(dir, filepath.ToSlash(p)))) {
			return fmt.Errorf("%s %s is outside the repository", what, p)
		}

		return nil
	}

	for _, f := range l.Files {
		what := fmt.Sprintf("files.%q:", f.Target)

		if rest, ok := strings.CutPrefix(f.Link, pkgPrefix); ok {
			_, inside, _ := strings.Cut(rest, "}}")
			if !filepath.IsLocal(strings.TrimLeft(filepath.FromSlash(inside), `/\`)) {
				return fmt.Errorf("%s %s leads outside the package", what, f.Link)
			}
		} else if err := check(what, f.Link); err != nil {
			return err
		}

		for _, p := range []string{f.Render, f.Secret, f.Merge} {
			if err := check(what, p); err != nil {
				return err
			}
		}
	}

	for name, s := range l.Secrets {
		if err := check("secrets."+name+":", s.File); err != nil {
			return err
		}
	}

	return nil
}

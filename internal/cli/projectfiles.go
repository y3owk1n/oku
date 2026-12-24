package cli

import (
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/y3owk1n/oku/internal/install"
	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/netpolicy"
	"github.com/y3owk1n/oku/internal/pypi"
	"github.com/y3owk1n/oku/internal/ref"
)

// origin is a source that a project installs from. repo is the one forge repo
// it names, or "", since a user may trust that in place of its owner.
type origin struct {
	name, repo string
}

// eachOrigin calls found for each source that l names, with the entry of l that
// names it. dir is the folder of l. It also reads the manifests and lists that
// are files, since they came with the project as l did. It skips a file that it
// cannot read. The install reports that one.
func eachOrigin(l *list.List, dir string, found func(what string, o origin)) error {
	lists := map[string]bool{}

	var read func(l *list.List, dir string) error

	read = func(l *list.List, dir string) error {
		check := func(what, s string) error {
			r, err := ref.ParseIn(dir, s)
			if err != nil {
				return fmt.Errorf("%s: %w", what, err)
			}

			for _, o := range originsOf(dir, r) {
				found(what, o)
			}

			return nil
		}

		for _, name := range slices.Sorted(maps.Keys(l.Packages)) {
			if err := check(name, l.Packages[name].Ref); err != nil {
				return err
			}
		}

		for _, name := range slices.Sorted(maps.Keys(l.Runtimes)) {
			if err := check("runtime "+name, l.Runtimes[name].Ref); err != nil {
				return err
			}
		}

		for _, include := range l.Include {
			r, err := ref.ParseIn(dir, include.Ref)
			if err != nil {
				return fmt.Errorf("include %s: %w", include.Ref, err)
			}

			if r.Kind != ref.File {
				found("include "+include.Ref, origin{r.Origin(), r.Repo()})

				continue
			}

			if host := ref.Elsewhere(dir, r.Location); host != "" {
				found("include "+include.Ref, origin{name: host})

				continue
			}

			data, err := os.ReadFile(r.Location)
			if err != nil || lists[r.Location] {
				continue
			}

			lists[r.Location] = true

			sub, err := list.Parse(data, r.String())
			if err != nil {
				return err
			}

			if err := read(sub, filepath.Dir(r.Location)); err != nil {
				return err
			}
		}

		return nil
	}

	return read(l, dir)
}

// originsOf returns the source of r, which a file in dir names, or for a
// manifest file each source that it and the files it depends on name. The
// source of a file on another machine is that machine, and oku does not read it.
func originsOf(dir string, r ref.Ref) []origin {
	var (
		found []origin
		visit func(dir string, r ref.Ref)
	)

	add := func(o origin) {
		if o.name != "" && !slices.Contains(found, o) {
			found = append(found, o)
		}
	}

	files := map[string]bool{}

	visit = func(dir string, r ref.Ref) {
		if r.Kind != ref.File {
			add(origin{r.Origin(), r.Repo()})

			return
		}

		if host := ref.Elsewhere(dir, r.Location); host != "" {
			add(origin{name: host})

			return
		}

		data, err := os.ReadFile(r.Location)
		if err != nil || files[r.Location] {
			return
		}

		files[r.Location] = true

		m, err := manifest.Parse(data, r.String())
		if err != nil {
			return
		}

		for _, u := range placesOf(m) {
			add(urlOrigin(u))
		}

		for _, s := range registryRefs(m) {
			if at, err := ref.Parse(s); err == nil {
				add(origin{at.Origin(), at.Repo()})
			} else {
				add(origin{name: s})
			}
		}

		for _, d := range depsOf(m) {
			dir := filepath.Dir(r.Location)
			if at, err := ref.ParseIn(dir, d.Ref); err == nil {
				visit(dir, at)
			}
		}
	}

	visit(dir, r)

	return found
}

// placesOf returns each URL and git repo that m downloads from or finds
// versions at.
func placesOf(m *manifest.Manifest) []string {
	places := install.DownloadURLs(m)
	for _, repo := range install.GitRepos(m) {
		places = append(places, *repo)
	}

	for _, v := range versionsOf(m) {
		if place, isURL := versionPlace(v); isURL {
			places = append(places, place)
		}
	}

	return places
}

// registryRefs returns the packages of registries that m finds versions of or
// installs in a build, such as "npm:prettier".
func registryRefs(m *manifest.Manifest) []string {
	var refs []string

	for _, v := range versionsOf(m) {
		if place, isURL := versionPlace(v); place != "" && !isURL {
			refs = append(refs, place)
		}
	}

	if m.Build == nil {
		return refs
	}

	schemes := map[string]string{"npm": "npm:", "pip": "pypi:", "cargo": "cargo:", "go": "go:"}

	for _, step := range m.Build.Steps {
		if step.Vendor != nil && step.Package != "" {
			refs = append(refs, schemes[*step.Vendor]+step.Package)
		}
	}

	return refs
}

func versionsOf(m *manifest.Manifest) []manifest.Version {
	versions := []manifest.Version{m.Version}

	for _, a := range m.Artifacts {
		if a.Version != nil {
			versions = append(versions, *a.Version)
		}
	}

	return versions
}

func depsOf(m *manifest.Manifest) []manifest.Dep {
	if m.Build == nil {
		return m.Runtime.Deps
	}

	return slices.Concat(m.Runtime.Deps, m.Build.Deps)
}

// urlOrigin names who serves the download or the git repo at raw, the way
// Ref.Origin does, such as github:acme, npm:prettier or a host. It returns raw
// itself for a URL that does not say, such as one with a variable in its owner.
// It is empty for a file and for a URL of this machine. install.CheckURLs
// limits those.
func urlOrigin(raw string) origin {
	host, err := netpolicy.GitHost(raw)

	switch {
	case err != nil:
		return origin{name: raw}
	case host == "" || netpolicy.Local(host):
		return origin{}
	}

	// Git takes "user@host:path" for ssh.
	at := raw
	if !strings.Contains(raw, "://") {
		_, path, _ := strings.Cut(raw, ":")
		at = "https://" + host + "/" + strings.TrimPrefix(path, "/")
	}

	u, err := url.Parse(at)
	from := publisher(at)

	if err != nil || from == "" || climbs(raw) || strings.Contains(from, "{{") {
		return origin{name: raw}
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")

	if pkg, ok := registryPackage(strings.ToLower(host), parts); ok {
		if strings.Contains(pkg, "{{") {
			return origin{name: raw}
		}

		return origin{name: pkg}
	}

	for scheme, forgeHost := range forgeHosts {
		if owner, ok := strings.CutPrefix(from, forgeHost+"/"); ok {
			o := origin{name: scheme + ":" + owner}
			if len(parts) > 1 && !strings.Contains(parts[1], "{{") {
				o.repo = o.name + "/" + strings.TrimSuffix(parts[1], ".git")
			}

			return o
		}
	}

	return origin{name: from}
}

// registryPackage returns the package that a registry serves at the path parts,
// such as "npm:prettier", and whether host is a registry. Anyone may publish
// there, so the host alone does not say whose file it is.
func registryPackage(host string, parts []string) (string, bool) {
	switch host {
	case "registry.npmjs.org":
		// A scope is the source of all its packages.
		return "npm:" + parts[0], true
	case "static.crates.io":
		if len(parts) > 1 {
			return "cargo:" + parts[1], true
		}
	case "files.pythonhosted.org":
		// A wheel is name-version-tags.whl, and a source archive name-version.tar.gz
		// whose name may hold a "-".
		file := parts[len(parts)-1]

		end := strings.LastIndex(file, "-")
		if strings.HasSuffix(file, ".whl") {
			end = strings.Index(file, "-")
		}

		if end > 0 {
			return "pypi:" + pypi.Normalize(file[:end]), true
		}
	case "proxy.golang.org":
		if module, _, ok := strings.Cut(strings.Join(parts, "/"), "/@v/"); ok {
			return "go:" + module, true
		}
	default:
		return "", false
	}

	return "{{", true
}

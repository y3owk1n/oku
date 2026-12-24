package cli

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/y3owk1n/oku/internal/forge"
	"github.com/y3owk1n/oku/internal/infer"
	"github.com/y3owk1n/oku/internal/install"
	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/lock"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/npm"
	"github.com/y3owk1n/oku/internal/ref"
	"github.com/y3owk1n/oku/internal/source"
)

// lockedText is a manifest in a project's oku.lock that oku would not infer from
// its ref alone. The author of the lock may have written it.
type lockedText struct {
	// name is the package of the list, ref the one that oku inferred the
	// manifest for, and key what oku records once the user trusts the text.
	name, ref, key string
	// why names each download and command that does not come from the ref.
	why []string
}

// foreignTexts returns the inferred manifests of locked, and of its deps, that
// name a place or a command that inference would not write for their ref.
func (e env) foreignTexts(own *list.List, locked *lock.Lock, trusted func(string) bool) ([]lockedText, error) {
	var found []lockedText

	config, err := source.Read(e.ConfigPath())
	if err != nil {
		return nil, err
	}

	// oku asks about the runtimes of the list on their own. The ones in
	// config.toml are the user's.
	runtimes := map[string]bool{infer.UV: true}

	for name, value := range config.Runtimes {
		d, err := manifest.ParseDep(value)
		if err != nil {
			return nil, fmt.Errorf("runtimes.%s in %s: %w", name, e.ConfigPath(), err)
		}

		if d.Ref, err = config.Expand(d.Ref); err != nil {
			return nil, fmt.Errorf("runtimes.%s in %s: %w", name, e.ConfigPath(), err)
		}

		if r, err := ref.ParseIn(filepath.Dir(e.ConfigPath()), d.Ref); err == nil {
			runtimes[r.String()] = true
		}
	}

	for _, d := range own.Runtimes {
		if r, err := ref.ParseIn(e.Project, d.Ref); err == nil {
			runtimes[r.String()] = true
		}
	}

	trustedDep := func(r ref.Ref) bool {
		return r.Origin() == "" || runtimes[r.String()] || trusted(r.Origin()) || trusted(r.Repo())
	}

	var read func(name string, p lock.Package)

	read = func(name string, p lock.Package) {
		if p.Inferred && p.Manifest != "" {
			if why := foreign(e.Project, p, trustedDep); len(why) > 0 {
				found = append(found, lockedText{name: name, ref: p.Ref, key: textKey(p.Ref, p.Manifest), why: why})
			}
		}

		for _, dep := range p.Deps {
			read(name, dep)
		}
	}

	for _, p := range locked.Packages {
		read(p.Name, p)
	}

	return found, nil
}

// textKey is how trust/sources.toml names a manifest that the user trusted for
// ref. No ref has this scheme, so it never matches a source.
func textKey(ref, text string) string {
	sum := sha256.Sum256([]byte(ref + "\n" + text))

	return "manifest-sha256:" + hex.EncodeToString(sum[:])
}

// foreign says what in the inferred manifest of p does not come from its ref.
func foreign(project string, p lock.Package, trustedDep func(ref.Ref) bool) []string {
	r, err := ref.ParseIn(project, p.Ref)
	if err != nil {
		return []string{"has the ref " + printable(p.Ref) + ", which oku cannot read"}
	}

	m, err := manifest.Parse([]byte(p.Manifest), p.Name)
	if err != nil {
		return []string{"has a manifest in oku.lock that oku cannot read"}
	}

	var why []string

	add := func(what string) {
		if !slices.Contains(why, printable(what)) {
			why = append(why, printable(what))
		}
	}

	urls := install.DownloadURLs(m)
	for _, repo := range install.GitRepos(m) {
		urls = append(urls, *repo)
	}

	versions := []manifest.Version{m.Version}
	for _, a := range m.Artifacts {
		if a.Version != nil {
			versions = append(versions, *a.Version)
		}
	}

	for _, v := range versions {
		switch place, isURL := versionPlace(v); {
		case isURL:
			urls = append(urls, place)
		case place != "" && !strings.HasPrefix(registries[r.Kind]+r.Location+"/", place+"/"):
			add("downloads from " + place)
		}
	}

	for _, u := range urls {
		if !serves(r, u) {
			add("downloads from " + placeOf(r, u))
		}
	}

	deps := m.Runtime.Deps
	if m.Build != nil {
		deps = slices.Concat(deps, m.Build.Deps)
	}

	for _, d := range deps {
		at, err := ref.ParseIn(project, d.Ref)
		if err != nil || at.Origin() != r.Origin() && !trustedDep(at) {
			add("downloads from " + d.Ref)
		}
	}

	for _, command := range foreignCommands(r, m) {
		add(command)
	}

	return why
}

// registries are the schemes of the refs that a package registry serves.
var registries = map[ref.Kind]string{ref.NPM: "npm:", ref.PyPI: "pypi:", ref.Go: "go:", ref.Cargo: "cargo:"}

// versionPlace returns where v finds versions: the URL of a repo on a forge, or
// a package such as "npm:prettier". It is "" for a fixed version, and for the
// git sources, whose repos install.GitRepos returns.
func versionPlace(v manifest.Version) (place string, isURL bool) {
	onForge := func(host string) (string, bool) {
		if own, repo := forge.Split(v.Repo); own != "" {
			return "https://" + own + "/" + repo, true
		}

		return "https://" + host + "/" + v.Repo, true
	}

	switch v.From {
	case manifest.FromGitHubReleases:
		return onForge("github.com")
	case manifest.FromGitLabReleases:
		return onForge("gitlab.com")
	case manifest.FromGiteaReleases:
		return onForge("codeberg.org")
	case manifest.FromPage, manifest.FromRedirect, manifest.FromSparkle:
		return v.Repo, true
	case manifest.FromNPM:
		return "npm:" + v.Repo, false
	case manifest.FromPyPI:
		return "pypi:" + v.Repo, false
	case manifest.FromGo:
		return "go:" + v.Repo, false
	case manifest.FromCrates:
		return "cargo:" + v.Repo, false
	}

	return "", false
}

// serves reports whether the download at raw comes from the source of r: the
// owner of a forge ref, the package of a registry, or for a URL who serves it.
// A recipe such as cask:rectangle names no place, so nothing comes from it.
func serves(r ref.Ref, raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || climbs(raw) {
		return false
	}

	under := func(prefix string) bool {
		return strings.HasPrefix(strings.ToLower(raw), strings.ToLower(prefix))
	}

	switch r.Kind {
	case ref.Forge:
		host, repo := forge.Split(r.Location)
		owner, _, _ := strings.Cut(repo, "/")

		return under("https://" + cmp.Or(host, forgeHosts[r.Scheme]) + "/" + owner + "/")
	case ref.Aqua:
		// aqua names a package after its GitHub repo.
		owner, _, _ := strings.Cut(r.Location, "/")

		return under("https://github.com/" + owner + "/")
	case ref.NPM:
		return under(npm.Registry + "/" + r.Location + "/")
	case ref.Cargo:
		return under("https://static.crates.io/crates/" + r.Location + "/")
	case ref.HTTP:
		at, err := url.Parse(r.Location)

		return err == nil && u.Scheme == at.Scheme && publisher(raw) == publisher(r.Location)
	}

	return false
}

// climbs reports whether a server could read rawURL as a path outside the
// folder it starts with.
func climbs(rawURL string) bool {
	plain := strings.ReplaceAll(strings.ToLower(rawURL), "%2e", ".")

	return strings.Contains(plain, "..") || strings.Contains(plain, "\\")
}

// placeOf names who serves the download at raw, or raw itself when that says no
// more than r does.
func placeOf(r ref.Ref, raw string) string {
	from := publisher(raw)
	if from == "" || climbs(raw) || r.Origin() != "" && sameOwner(r.Origin(), from) {
		return raw
	}

	return from
}

// foreignCommands returns what m runs or sets on this machine beyond what
// inference writes, which is the vendor step of a registry package and a
// wrapper that starts node on a file of the package.
func foreignCommands(r ref.Ref, m *manifest.Manifest) []string {
	var found []string

	wraps := func(all []manifest.Wrapper) {
		for _, w := range all {
			if w.Path == "" && !startsNode(w) {
				found = append(found, "runs "+strings.Join(append([]string{w.Run}, w.Args...), " "))
			}
		}
	}

	for _, a := range m.Artifacts {
		wraps(a.Wrap)

		if a.Completions.Generate != "" {
			found = append(found, "runs "+a.Completions.Generate)
		}
	}

	for _, s := range m.Services {
		found = append(found, "runs the service "+strings.Join(append([]string{s.Command}, s.Args...), " "))
	}

	for _, name := range slices.Sorted(maps.Keys(m.Env)) {
		found = append(found, "sets "+name+"="+m.Env[name])
	}

	if len(m.Host) > 0 {
		found = append(found, "asks for [host] packages")
	}

	if m.Build == nil {
		return found
	}

	for i, step := range m.Build.Steps {
		switch {
		case step.Run != nil:
			found = append(found, "runs "+*step.Run)
		case step.Shell != "" || len(step.Env) > 0 || step.Fetch != nil || step.Extract != nil ||
			step.Copy != nil || step.Patch != nil:
			found = append(found, "has a build step that oku does not infer, number "+strconv.Itoa(i+1))
		case step.Vendor != nil && step.Package != r.Location:
			found = append(found, "installs "+cmp.Or(step.Package, "its source")+" with "+*step.Vendor)
		}

		if step.Install != nil {
			wraps(step.Install.Wrap)

			if step.Install.Completions.Generate != "" {
				found = append(found, "runs "+step.Install.Completions.Generate)
			}
		}
	}

	return found
}

// startsNode reports whether w starts node on one file of its own package, as
// inference writes for an npm package.
func startsNode(w manifest.Wrapper) bool {
	args := w.Args

	switch {
	case w.Run == "/usr/bin/env" && len(args) == 2 && args[0] == "node":
		args = args[1:]
	case !nodeRe.MatchString(w.Run):
		return false
	}

	return len(args) == 1 && !climbs(args[0]) &&
		(strings.HasPrefix(args[0], "{{pkg}}/") || strings.HasPrefix(args[0], "{{prefix}}/"))
}

var nodeRe = regexp.MustCompile(`^\{\{dep\.[a-z0-9._-]+\.prefix\}\}/bin/node(\.exe)?$`)

// printable quotes s when it holds anything but plain ASCII, since the text
// comes from a repo and goes to the terminal.
func printable(s string) string {
	if strings.ContainsFunc(s, func(c rune) bool { return c < ' ' || c > '~' }) {
		return strconv.QuoteToASCII(s)
	}

	return s
}

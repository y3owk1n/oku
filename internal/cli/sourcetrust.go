package cli

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/lock"
	"github.com/y3owk1n/oku/internal/platform"
	"github.com/y3owk1n/oku/internal/ref"
	"github.com/y3owk1n/oku/internal/source"
	"github.com/y3owk1n/oku/internal/status"
	"github.com/y3owk1n/oku/internal/trust"
	"github.com/y3owk1n/oku/internal/ui"
)

// untrustedError reports a project that names origins the user has not
// trusted.
type untrustedError struct {
	project string
	origins map[string][]string
	// downloads names, for a package of the lock, where its downloads come from
	// when that is not its source.
	downloads map[string][]string
	// texts are the manifests in the lock that do not come from their refs.
	texts []lockedText
}

// keys returns what to record once the user trusts everything in u.
func (u untrustedError) keys() []string {
	keys := slices.Sorted(maps.Keys(u.origins))
	for _, text := range u.texts {
		keys = append(keys, text.key)
	}

	return keys
}

func (u untrustedError) Error() string {
	return fmt.Sprintf(
		"%s installs from sources you have not trusted:\n%s"+
			"run `oku allow` to trust them, or pass --yes to oku sync",
		u.project, u.list(),
	)
}

// list names each origin and the entries of oku.toml that use it, one per line.
func (u untrustedError) list() string {
	var b strings.Builder

	for _, origin := range slices.Sorted(maps.Keys(u.origins)) {
		fmt.Fprintf(&b, "  %s for %s\n", ui.Line(origin), ui.Line(strings.Join(u.origins[origin], ", ")))

		for _, what := range u.origins[origin] {
			if from := u.downloads[what]; len(from) > 0 {
				fmt.Fprintf(&b, "    %s downloads from %s\n", ui.Line(what), ui.Line(strings.Join(from, ", ")))
			}
		}
	}

	for _, text := range u.texts {
		fmt.Fprintf(&b, "  the manifest that oku.lock holds for %s, which goes beyond %s\n",
			printable(text.name), printable(text.ref))

		for _, why := range text.why {
			fmt.Fprintf(&b, "    %s %s\n", printable(text.name), why)
		}
	}

	return b.String()
}

// untrusted returns what the project installs from and the user has not
// trusted, or nil. It holds the origins that the project's own oku.toml names
// in its packages, includes and runtimes, or in a file they name, each with the
// entries that name it.
// It also holds the manifests in oku.lock that do not come from their refs. The
// global list is the user's own. What a trusted ref names in turn, such as a
// dep or an include of an include, is trusted with it.
func (e env) untrusted() (*untrustedError, error) {
	if e.Project == "" {
		return nil, nil
	}

	own, err := list.Read(e.ListPath())
	if err != nil {
		return nil, err
	}

	locked, err := lock.Read(e.LockPath())
	if err != nil {
		return nil, err
	}

	trusted, err := e.trusted()
	if err != nil {
		return nil, err
	}

	texts, err := e.foreignTexts(own, locked, trusted)
	if err != nil {
		return nil, err
	}

	found := untrustedError{project: e.Project, origins: map[string][]string{}, downloads: map[string][]string{}}

	err = eachOrigin(own, e.Project, func(what string, o origin) {
		if o.name != "" && !trusted(o.name) && !trusted(o.repo) && !slices.Contains(found.origins[o.name], what) {
			found.origins[o.name] = append(found.origins[o.name], what)
		}
	})
	if err != nil {
		return nil, err
	}

	for _, text := range texts {
		if !trusted(text.key) {
			found.texts = append(found.texts, text)
		}
	}

	if len(found.origins) == 0 && len(found.texts) == 0 {
		return nil, nil
	}

	for origin, names := range found.origins {
		for _, name := range names {
			// A manifest that oku asks about names its downloads itself.
			asked := slices.ContainsFunc(found.texts, func(t lockedText) bool { return t.name == name })
			if p, ok := locked.Find(name); ok && !asked {
				if from := publishers(p, origin); len(from) > 0 {
					found.downloads[name] = from
				}
			}
		}
	}

	return &found, nil
}

// trusted returns the test for what the user trusted, in config.toml or by
// answering oku.
func (e env) trusted() (func(string) bool, error) {
	config, err := source.Read(e.ConfigPath())
	if err != nil {
		return nil, err
	}

	sources, err := trust.ReadSources(e.data)
	if err != nil {
		return nil, err
	}

	return func(s string) bool {
		return s != "" && (slices.Contains(config.Trust.Sources, s) || sources.Has(s))
	}, nil
}

// trustInferred records the manifests of locked that oku would ask about, so the
// next command does not ask. This command inferred them, or trustProject passed
// them before it.
func (e env) trustInferred(locked *lock.Lock) error {
	if e.Project == "" {
		return nil
	}

	own, err := list.Read(e.ListPath())
	if err != nil {
		return err
	}

	trusted, err := e.trusted()
	if err != nil {
		return err
	}

	texts, err := e.foreignTexts(own, locked, trusted)
	if err != nil {
		return err
	}

	var keys []string
	for _, text := range texts {
		keys = append(keys, text.key)
	}

	if len(keys) == 0 {
		return nil
	}

	sources, err := trust.ReadSources(e.data)
	if err != nil {
		return err
	}

	return sources.Add(keys...)
}

// trustProject asks the user to trust what the project installs from and they
// have not trusted yet, and records the answer. yes trusts it without asking,
// and without a terminal oku refuses.
func (e env) trustProject(cmd *cobra.Command, opts Options, yes bool) error {
	found, err := e.untrusted()
	if err != nil || found == nil {
		return err
	}

	if !yes {
		if !interactive(cmd, opts) {
			return *found
		}

		defer status.Pause(cmd.Context())()

		terminal := cmd.ErrOrStderr()
		printf(terminal, "%s installs from sources you have not trusted:\n%s", e.Project, found.list())

		if !confirm(cmd.InOrStdin(), terminal, "trust them?") {
			return errors.New("not trusted, nothing was installed")
		}
	}

	return e.recordTrust(cmd, found)
}

// publishers names who serves the downloads that p pins for this machine, or
// for every platform when it pins none for this one, leaving out the ones that
// origin already names. A registry's package downloads from the registry, which
// says nothing more than origin does. oku reads the sources of a manifest file
// from the file.
func publishers(p lock.Package, origin string) []string {
	r, err := ref.Parse(p.Ref)
	if err != nil || r.Kind == ref.File || r.Kind == ref.NPM || r.Kind == ref.PyPI || r.Kind == ref.Cargo || r.Kind == ref.Go {
		return nil
	}

	entries := slices.Collect(maps.Values(p.Platforms))
	if entry, ok := p.Platforms[platform.Host().String()]; ok {
		entries = []lock.Platform{entry}
	}

	var found []string

	for _, entry := range entries {
		if from := publisher(entry.URL); from != "" && !sameOwner(origin, from) && !slices.Contains(found, from) {
			found = append(found, from)
		}
	}

	slices.Sort(found)

	return found
}

// sharedHosts serve files of many owners, so the first part of the path, the
// owner, says who published a file there.
var sharedHosts = []string{
	"github.com", "gitlab.com", "codeberg.org", "bitbucket.org",
	"storage.googleapis.com", "s3.amazonaws.com", "sourceforge.net", "downloads.sourceforge.net",
}

// publisher is who serves the file at rawURL: the host, or on a shared host the
// host and the owner, such as github.com/acme. It is "" for a file on this
// machine.
func publisher(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" || u.Scheme == "file" {
		return ""
	}

	host := strings.ToLower(u.Hostname())

	// GitHub serves the files and the archives of a repo from hosts of their own.
	if host == "raw.githubusercontent.com" || host == "codeload.github.com" {
		host = "github.com"
	}

	if !slices.Contains(sharedHosts, host) {
		return host
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")

	// SourceForge puts its projects under /projects/ and /project/.
	if len(parts) > 1 && (parts[0] == "projects" || parts[0] == "project") {
		parts = parts[1:]
	}

	return host + "/" + parts[0]
}

// forgeHosts are the hosts that a forge ref without a host of its own reads.
var forgeHosts = map[string]string{"github": "github.com", "gitlab": "gitlab.com", "codeberg": "codeberg.org"}

// sameOwner reports whether publisher is the owner or host that origin names,
// as github.com/acme is github:acme.
func sameOwner(origin, publisher string) bool {
	scheme, owner, ok := strings.Cut(origin, ":")
	if !ok {
		return strings.EqualFold(origin, publisher)
	}

	if host, known := forgeHosts[scheme]; known && !strings.Contains(owner, "/") {
		owner = host + "/" + owner
	}

	// A forge of the user's own serves its files from its host.
	if host, _, _ := strings.Cut(owner, "/"); strings.EqualFold(host, publisher) {
		return true
	}

	return strings.EqualFold(owner, publisher)
}

// trustTyped trusts the origin of a ref the user typed. In a project that is
// each source a manifest file names, which oku would ask about later.
func (e env) trustTyped(r ref.Ref) error {
	sources, err := trust.ReadSources(e.data)
	if err != nil {
		return err
	}

	if r.Kind != ref.File || e.Project == "" {
		return sources.Add(r.Origin())
	}

	var names []string
	for _, o := range originsOf(e.Project, r) {
		names = append(names, o.name)
	}

	return sources.Add(names...)
}

// recordTrust saves everything in found as trusted and says so.
func (e env) recordTrust(cmd *cobra.Command, found *untrustedError) error {
	sources, err := trust.ReadSources(e.data)
	if err != nil {
		return err
	}

	if err := sources.Add(found.keys()...); err != nil {
		return err
	}

	for _, origin := range slices.Sorted(maps.Keys(found.origins)) {
		finished(cmd.ErrOrStderr(), "trusted %s", ui.Line(origin))
	}

	for _, text := range found.texts {
		finished(cmd.ErrOrStderr(), "trusted the manifest that oku.lock holds for %s", printable(text.name))

		for _, why := range text.why {
			printf(cmd.ErrOrStderr(), "  %s %s\n", printable(text.name), why)
		}
	}

	return nil
}

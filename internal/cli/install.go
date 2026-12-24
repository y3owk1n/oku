package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/y3owk1n/oku/internal/host"
	"github.com/y3owk1n/oku/internal/infer"
	"github.com/y3owk1n/oku/internal/lock"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/netpolicy"
	"github.com/y3owk1n/oku/internal/platform"
	"github.com/y3owk1n/oku/internal/profile"
	"github.com/y3owk1n/oku/internal/ref"
	"github.com/y3owk1n/oku/internal/resolve"
	"github.com/y3owk1n/oku/internal/source"
	"github.com/y3owk1n/oku/internal/status"
	"github.com/y3owk1n/oku/internal/store"
	"github.com/y3owk1n/oku/internal/ui"
)

const (
	strategyArtifact = "artifact"
	strategyBuild    = "build"
)

var errManifestChanged = errors.New("the manifest changed since oku.lock was written")

// installed is one package after oku fetched its manifest and realized it.
type installed struct {
	profile profile.Package
	lock    lock.Package
	// closure holds the store paths of every dep, direct and indirect.
	closure  []string
	firstUse bool
	// firstUseOthers names the other platforms whose download oku trusted.
	firstUseOthers []string
	// inferred is the manifest text when oku inferred it during this install.
	inferred string
	// bins are the programs of an inferred manifest, and found the other
	// programs beside them that it leaves out.
	bins, found []string
	// unsupported holds the platforms install was asked for that the manifest
	// has no artifact and no build for. when is then the entry's when narrowed to
	// the platforms it fits, or empty when it fits none of them.
	unsupported []platform.Platform
	when        platform.When
	// support holds every platform the manifest has an artifact or a build for.
	support []platform.Platform
	// lockOnly says that nothing was installed, since the manifest does not fit
	// the host or the request only locks.
	lockOnly bool
	// unsandboxed says why the build ran without the sandbox, or is empty.
	unsandboxed string
	// substituted reports that the package came from a cache, and cacheNotes
	// lists the cache entries oku ignored. Both cover the deps too.
	substituted []string
	cacheNotes  []string
	// unnamedScripts are the packages of an npm step whose install scripts did
	// not run, since its scripts does not name them.
	unnamedScripts []string
	// host holds the [host] requirements of the package and its deps that match
	// the machine.
	host []host.Requirement
	// notes are warnings about the manifest, for the deps too: a key this oku
	// does not know, and a store package that a build loads without naming it in
	// runtime.deps.
	notes []string
	// ageUnknown lists the versions that oku picked while their source gives no
	// release time, so the minimum release age could not check them.
	ageUnknown []string
	// notTaken is the version oku did not take for that reason, keeping the
	// locked one, or empty.
	notTaken string
	// notApproved says why the package kept its locked version, when the build
	// of the new one was not approved, or is empty.
	notApproved string
	// malwareUnchecked is the version that oku could not ask OSV about, and
	// why, or is empty.
	malwareUnchecked string
}

// errNotTaken reports a version whose source gives no release time and that
// [lock] unknown_release_age, or the user's answer, turned down.
var errNotTaken = errors.New("not taken")

// fitMode says what install does with a platform that the manifest has no
// artifact and no build for.
type fitMode int

const (
	// fitStrict makes it an error, as for a dep, `oku shell` and `manifest test`.
	fitStrict fitMode = iota
	// fitNarrow leaves it out, and the result has the narrowed when, which add
	// and update write to the list. A package that fits none is an error.
	fitNarrow
	// fitReport leaves it out, and sync reports the package. A package that fits
	// none keeps its lock entry and installs nothing.
	fitReport
)

// request says what install should fetch and what it must match.
type request struct {
	ref ref.Ref
	// commit pins where the manifest is read from. Empty means the newest.
	commit string
	// previous is the package's current lock entry, or the zero value.
	previous lock.Package
	// wantManifest is the manifest hash to insist on. A different one returns
	// errManifestChanged before anything is downloaded. Empty accepts any.
	wantManifest string
	// acceptDigest lets a digest stated by the manifest replace the one pinned in
	// previous. "oku update" sets it.
	acceptDigest bool
	// acceptKey lets the manifest's signing key differ from the one pinned in
	// previous. "--accept-key" sets it.
	acceptKey bool
	// acceptWeaker lets oku check a download more weakly than it checked the one
	// pinned in previous. "--accept-weaker-check" sets it.
	acceptWeaker bool
	// signingKey and signerWorkflow are the signer that the list pins for the
	// package, in place of the manifest's at the first install.
	signingKey, signerWorkflow string
	// keepVersion installs the version in previous without listing versions
	// again. "oku sync" sets it.
	keepVersion bool
	// asset and bins name the asset and the programs for an inferred manifest.
	// "--asset" and "--bin", or the list entry, set them.
	asset string
	bins  []string
	// name is the package's name in the list, which an inferred manifest takes.
	name string
	// verbose adds the inferred manifest to an error from it.
	verbose bool
	// service enables the package's services.
	service bool
	// system puts the package's apps, fonts and services in system scope.
	system bool
	// runAs is the list's run_as for the package's system services.
	runAs string
	// fromSource builds even when a prebuilt artifact fits the host.
	fromSource bool
	// platforms are the platforms besides the host that the lock entry covers.
	// With strictPlatforms, one that install cannot pin is an error and sync pins
	// the missing ones too. Without it, add and update pin the ones they can.
	platforms       []platform.Platform
	strictPlatforms bool
	// releaseAge passes over versions released less than this long ago when oku
	// picks one. Deps inherit it. Zero takes the newest.
	releaseAge time.Duration
	// rebuild builds the package again when the store holds its build. "sync
	// --rebuild" sets it. Deps do not inherit it.
	rebuild bool
	// lockOnly pins the package for platforms and installs nothing. sync sets it
	// for a package whose when leaves out the host.
	lockOnly bool
	// npmScripts names the packages whose install scripts the manifest that oku
	// translates from an npm: ref runs.
	npmScripts []string
	// when is the list entry's when, and fit says what install does with a
	// platform the manifest has no artifact or build for.
	when platform.When
	fit  fitMode
	// approve decides whether a manifest may run its build commands, or, with an
	// artifact, the command that generates the artifact's completions.
	approve func(m *manifest.Manifest, host platform.Platform, a *manifest.Artifact) error
	// checkAge decides whether oku takes a version of the package called name
	// whose source gives no release time, and whether to say that it took it
	// unchecked. locked is the version the package keeps when it does not, or
	// empty. An error that wraps errNotTaken refuses the version. Nil takes it
	// and says so.
	checkAge func(name, version, locked string) (note bool, err error)
	// checkTrust decides whether oku trusts the first download of version of the
	// package called name for p, which nothing states a digest for. Nil trusts
	// it. An error that wraps errNotApproved keeps a locked version.
	checkTrust func(name, version string, p platform.Platform) error
	// log receives the output of build commands, or is nil.
	log io.Writer
	// constraint limits the version of a dep, as a range such as ">=3" or a
	// prefix such as "22", as Pick reads it. A version pin in ref overrides it.
	constraint string
	// progress reports each build step of this package, and may be nil. Deps do
	// not inherit it.
	progress func(step, total int, kind string, err error)
	// stack holds the refs being installed above this one. A ref that is already
	// in it is a dependency cycle.
	stack []string
	// root names the package of the list that this install belongs to.
	root string
	// deps holds the deps this run installs, so packages that share a dep install
	// it once. With nil, install installs every dep again.
	deps *depCache
}

// buildMu lets one package build at a time. A build uses every core, and its
// approval prompt needs the terminal to itself.
var buildMu sync.Mutex

// depCache shares deps between the packages of one run, which install in
// parallel.
type depCache struct {
	mu      sync.Mutex
	entries map[string]*depEntry
	// waiting holds the key each root waits for. A cycle between the deps of two
	// roots would otherwise leave both waiting forever.
	waiting map[string]string
}

type depEntry struct {
	root string
	done chan struct{}
	got  installed
	err  error
}

func newDepCache() *depCache {
	return &depCache{entries: map[string]*depEntry{}, waiting: map[string]string{}}
}

// do returns what install gives for key, and runs install once for all roots.
func (c *depCache) do(root, key string, install func() (installed, error)) (installed, error) {
	if c == nil {
		return install()
	}

	c.mu.Lock()

	entry, ok := c.entries[key]
	if !ok {
		entry = &depEntry{root: root, done: make(chan struct{})}
		c.entries[key] = entry
		c.mu.Unlock()

		got, err := install()

		// Only the first package reports the dep's cache notes.
		entry.got = installed{profile: got.profile, lock: got.lock, closure: got.closure}
		entry.err = err
		close(entry.done)

		return got, err
	}

	select {
	case <-entry.done:
		c.mu.Unlock()

		return entry.got, entry.err
	default:
	}

	for at := entry; ; {
		if at.root == root {
			c.mu.Unlock()

			return installed{}, errors.New("dependency cycle between the deps of two packages")
		}

		next, waits := c.entries[c.waiting[at.root]]
		if !waits {
			break
		}

		at = next
	}

	c.waiting[root] = key
	c.mu.Unlock()

	<-entry.done

	c.mu.Lock()
	delete(c.waiting, root)
	c.mu.Unlock()

	return entry.got, entry.err
}

// install fetches the manifest, realizes the host's artifact and returns the
// profile and lock entries for it. It changes the store only. When the user
// does not approve the build of a new version of a package that oku.lock holds,
// the package keeps its locked version and the rest of the command goes on.
func (e env) install(ctx context.Context, opts Options, req request) (installed, error) {
	got, err := e.installOnce(ctx, opts, req)

	previous := req.previous
	if !errors.Is(err, errNotApproved) || req.keepVersion || previous.Version == "" ||
		previous.Ref != req.ref.String() {
		return got, err
	}

	// The locked version installs from the manifest the lock pins, whose build
	// was approved when it was locked.
	locked := req
	locked.keepVersion, locked.commit, locked.acceptDigest = true, previous.Commit, false
	locked.wantManifest = previous.ManifestSHA256

	got, lockedErr := e.installOnce(ctx, opts, locked)
	if lockedErr != nil {
		return installed{}, err
	}

	if declined := (notApprovedError{}); errors.As(err, &declined) {
		got.notApproved = cmp.Or(declined.kept, fmt.Sprintf(
			"the build of %s was not approved, since %s", declined.version, declined.why,
		))
	}

	return got, nil
}

func (e env) installOnce(ctx context.Context, opts Options, req request) (installed, error) {
	fetched, inferred, err := e.manifestData(ctx, opts, req)
	if err != nil {
		return installed{}, err
	}

	m, err := manifest.Parse(fetched.Data, req.ref.String())
	if err != nil {
		return installed{}, err
	}

	// install drops a platform that the manifest has no artifact and no build
	// for from the request, so the rest of the list still installs there.
	fits, unsupported := supportedTargets(m, req)
	if req.fit == fitStrict {
		unsupported = nil
	}

	if len(unsupported) > 0 && len(fits) == 0 {
		if req.fit == fitNarrow {
			return installed{}, noSupportError(m, unsupported)
		}

		// sync keeps what oku.lock pins, installs nothing, and reports the package.
		return installed{
			lock: req.previous, lockOnly: true, unsupported: unsupported,
			when: narrowedWhen(m, req.when), notes: unknownNotes(m),
		}, nil
	}

	if len(unsupported) > 0 {
		req.platforms = slices.DeleteFunc(slices.Clone(req.platforms), func(p platform.Platform) bool {
			return !m.Supports(p)
		})
		req.lockOnly = req.lockOnly || !m.Supports(platform.Host())
	}

	got, err := e.installFrom(ctx, opts, req, fetched, inferred.Text)

	// The tree of an npm: package holds packages with install scripts, which a
	// program may need. oku translates it again with them named, and the build
	// approval lists them before any runs.
	if err == nil && req.ref.Kind == ref.NPM && req.npmScripts == nil && len(got.unnamedScripts) > 0 {
		req.npmScripts = got.unnamedScripts

		return e.install(ctx, opts, req)
	}

	// The user never saw an inferred manifest, so an error from it says what oku
	// chose and what to type instead.
	if err != nil && inferred.Text != "" {
		return installed{}, fmt.Errorf("%w\n%s", err, inferredHints(req, inferred))
	}

	got.bins, got.found = inferred.Bins, inferred.Found
	got.lockOnly = req.lockOnly
	got.notes = append(unknownNotes(m), got.notes...)
	got.support = slices.DeleteFunc(platform.All(), func(p platform.Platform) bool {
		return !m.Supports(p)
	})

	if len(unsupported) > 0 {
		got.unsupported = unsupported
		got.when = narrowedWhen(m, req.when)
	}

	return got, err
}

// supportedTargets splits the platforms install works for, the host unless
// req only locks and the platforms of req, into those that m has an artifact
// or a build for and the rest.
func supportedTargets(m *manifest.Manifest, req request) (fits, unsupported []platform.Platform) {
	targets := req.platforms
	if !req.lockOnly {
		targets = append([]platform.Platform{platform.Host()}, targets...)
	}

	for _, p := range targets {
		if m.Supports(p) {
			fits = append(fits, p)
		} else {
			unsupported = append(unsupported, p)
		}
	}

	return fits, unsupported
}

// narrowedWhen returns the when that leaves out every platform m has no
// artifact or build for, within the platforms that when already matches. It is
// empty when no platform is left.
func narrowedWhen(m *manifest.Manifest, when platform.When) platform.When {
	left := slices.DeleteFunc(when.Of(), func(p platform.Platform) bool { return !m.Supports(p) })
	if len(left) == 0 {
		return nil
	}

	return platform.Cover(left)
}

// noSupportError says that m fits none of the platforms oku works for, and
// which ones it does fit.
func noSupportError(m *manifest.Manifest, unsupported []platform.Platform) error {
	var has []string

	for _, p := range platform.All() {
		if m.Supports(p) {
			has = append(has, p.String())
		}
	}

	if len(has) == 0 {
		return fmt.Errorf(
			"%s has no artifact and no build for %s, nor for any other platform",
			m.Package.Name, platformNames(unsupported),
		)
	}

	return fmt.Errorf(
		"%s has no artifact or build for %s, only for %s",
		m.Package.Name, platformNames(unsupported), strings.Join(has, ", "),
	)
}

// inferredHints tells the user what oku chose from the release and how to
// choose otherwise. With verbose it ends with the manifest.
func inferredHints(req request, inferred infer.Inferred) string {
	var b strings.Builder

	if slices.Contains([]ref.Kind{ref.Cask, ref.Scoop, ref.Aqua, ref.Winget}, req.ref.Kind) {
		fmt.Fprintf(&b, "oku translated %s into a manifest", req.ref)
	} else {
		fmt.Fprintf(&b, "oku inferred a manifest for %s from its release", req.ref)
	}

	if !req.verbose {
		b.WriteString(", --verbose prints it")
	}

	if inferred.Asset != "" {
		fmt.Fprintf(&b, "\nit chose the asset %s for %s", inferred.Asset, infer.Machine(req.target()))
	}

	if len(inferred.Others) > 0 {
		fmt.Fprintf(
			&b, "\nthese fit too: %s\npick one with: oku add %s --asset %s",
			strings.Join(inferred.Others, ", "), req.ref, inferred.Others[0],
		)
	}

	if req.verbose {
		fmt.Fprintf(&b, "\n\n%s", strings.TrimSpace(inferred.Text))
	}

	return b.String()
}

// installFrom installs the manifest in fetched, which is inferred when oku
// wrote it during this install.
func (e env) installFrom(
	ctx context.Context,
	opts Options,
	req request,
	fetched ref.Fetched,
	inferred string,
) (installed, error) {
	m, release, keep, unchecked, err := e.pickRelease(ctx, opts, req, fetched)
	if err != nil {
		return installed{}, err
	}

	notTaken, unchecked, err := gateAge(req, m, &release, keep, unchecked)
	if err != nil {
		return installed{}, err
	}

	malwareUnchecked, err := e.checkMalware(ctx, opts, req, release, keep)
	if err != nil {
		return installed{}, err
	}

	ctx = status.Scope(ctx, m.Package.Name+" "+m.Version.Value)

	var got installed
	if req.lockOnly {
		got, err = e.resolveOnly(ctx, opts, req, m, release, fetched, inferred)
	} else {
		got, err = e.installHere(ctx, opts, req, m, release, keep, fetched, inferred)
	}

	if err != nil {
		return got, err
	}

	got.ageUnknown, got.notTaken, got.malwareUnchecked = unchecked, notTaken, malwareUnchecked

	return got, nil
}

// gateAge applies the minimum release age to a release that has no publish
// time. When oku keeps the locked version in its place, gateAge returns the
// version it did not take. When oku takes the release without knowing its age,
// it adds the release's version to unchecked.
func gateAge(
	req request,
	m *manifest.Manifest,
	release *resolve.Release,
	keep bool,
	unchecked []string,
) (string, []string, error) {
	r, previous := req.ref, req.previous

	// A version named exactly skips the age, as it does in resolve.
	exact := r.Version != "" && release.Version == r.Version

	due := !keep && !exact && req.releaseAge > 0 && release.Published.IsZero() &&
		ageKnowable(m.Version) && release.Version != previous.Version
	if !due {
		return "", unchecked, nil
	}

	// A package that has a locked version keeps it when oku does not take the
	// new one, and the rest of the command goes on.
	locked := ""
	if allowed, _ := resolve.Matches(previous.Version, r.Version); allowed && !m.PerArtifact() {
		locked = previous.Version
	}

	note := true

	var err error
	if req.checkAge != nil {
		note, err = req.checkAge(m.Package.Name, release.Version, locked)
	}

	switch {
	case errors.Is(err, errNotTaken) && locked != "":
		notTaken := release.Version
		*release = resolve.Release{
			Version: previous.Version, Tag: cmp.Or(previous.Tag, previous.Version),
			Commit: previous.TagCommit,
		}
		m.Version.Value, m.Tag, m.TagCommit = release.Version, release.Tag, release.Commit

		return notTaken, unchecked, nil
	case err != nil:
		return "", nil, err
	case note:
		unchecked = append(unchecked, release.Version)
	}

	return "", unchecked, nil
}

// checkMalware refuses a new version of a registry package that OSV lists as
// malicious. When oku cannot ask, it returns why, and the install goes on.
func (e env) checkMalware(
	ctx context.Context,
	opts Options,
	req request,
	release resolve.Release,
	keep bool,
) (string, error) {
	r := req.ref

	ecosystem := osvEcosystems[r.Kind]
	if ecosystem == "" || keep || release.Version == req.previous.Version {
		return "", nil
	}

	ids, err := e.osv(opts).Malicious(ctx, ecosystem, r.Location, release.Version)

	switch {
	case err != nil:
		return fmt.Sprintf("%s: %v", release.Version, err), nil
	case len(ids) > 0:
		return "", maliciousError(r, release.Version, ids)
	}

	return "", nil
}

// hostInstall is what the ways of installing a release on this machine share.
type hostInstall struct {
	ctx     context.Context
	opts    Options
	req     request
	m       *manifest.Manifest
	release resolve.Release
	host    platform.Platform
	deps    *depSet
	// pinnedVendor and pinnedSource are the digests oku.lock pins for a build's
	// vendor step and source archive, and sourceCheck how oku checks the source.
	pinnedVendor, pinnedSource, sourceCheck string
}

// installHere installs release of m on this machine: its deps, then the
// package from a cache, by a build or by a download.
func (e env) installHere(
	ctx context.Context,
	opts Options,
	req request,
	m *manifest.Manifest,
	release resolve.Release,
	keep bool,
	fetched ref.Fetched,
	inferred string,
) (installed, error) {
	r, previous, host := req.ref, req.previous, platform.Host()

	artifact, build, err := hostStrategy(m, req, host)
	if err != nil {
		return installed{}, err
	}

	// oku installs deps first. A build links against its build deps, and every dep
	// stays in the closure so that gc keeps it. A dep whose when leaves out this
	// machine is only pinned, so it counts for neither.
	platforms := keptPlatforms(previous, m, r)

	byHost := maps.Clone(platforms)
	byHost[host.String()] = lock.Platform{}

	if build {
		byHost[host.String()] = lock.Platform{Strategy: strategyBuild}
	}

	forBuild := buildDepsOf(m, byHost, req.fromSource)

	wanted, buildDeps := append(forBuild, m.Runtime.Deps...), 0
	for _, dep := range forBuild {
		if dep.When.Matches(host) {
			buildDeps++
		}
	}

	deps, err := e.installDeps(ctx, opts, req, fetched, wanted)
	if err != nil {
		return installed{}, err
	}

	h := &hostInstall{ctx: ctx, opts: opts, req: req, m: m, release: release, host: host, deps: &deps}

	var (
		realized store.Realized
		entry    lock.Platform
		cached   bool
	)

	// A locked build must download the same packages again. Update drops the pin.
	if at := previous.Platforms[host.String()]; req.keepVersion &&
		previous.ManifestSHA256 == m.SHA256 {
		h.pinnedVendor = at.VendorSHA256
	}

	// The digest of a source archive stays pinned for the version it was pinned
	// for. Update drops it only together with the version, or when the manifest
	// now states a digest itself.
	if at := previous.Platforms[host.String()]; previous.VersionOn(host.String()) == m.Version.Value &&
		at.Strategy == strategyBuild && !req.acceptDigest {
		h.pinnedSource = at.SHA256
	}

	if req.rebuild && !build {
		return installed{}, fmt.Errorf(
			"%s is a download on %s, and --rebuild is for a package that oku builds",
			m.Package.Name, host,
		)
	}

	// A build checks its source archive the same way whether it runs here or
	// comes from a cache.
	if build {
		h.sourceCheck = sourceVerified(m, release, host, h.pinnedSource != "", previous.Platforms[host.String()])
		if err := req.checkVerified(host, h.sourceCheck); err != nil {
			return installed{}, err
		}

		if h.sourceCheck == lock.VerifiedFirstUse && h.pinnedSource == "" {
			if err := req.trust(m.Package.Name, m.Version.Value, host); err != nil {
				return installed{}, err
			}
		}

		buildMu.Lock()
		defer buildMu.Unlock()

		realized.Path = e.store().BuildPath(m, host, deps.prefixes)

		// A rebuild runs the build on this machine and takes none from a cache.
		if !req.rebuild {
			var notes []string
			if cached, notes, err = e.substitute(ctx, realized.Path); err != nil {
				return installed{}, fmt.Errorf("%s: %w", m.Package.Name, err)
			}

			deps.cacheNotes = append(deps.cacheNotes, notes...)
		}
	}

	switch {
	case cached:
		entry, err = e.fromCache(h, realized.Path)
	case build:
		var scripts []string
		if realized, entry, scripts, err = e.buildHere(h, realized.Path, buildDeps); len(scripts) > 0 {
			return installed{unnamedScripts: scripts}, nil
		}
	default:
		realized, entry, err = e.download(h, artifact, keep)
	}

	if err != nil {
		return installed{}, err
	}

	if m.PerArtifact() {
		entry.Version = m.Version.Value
		entry.Tag = m.Tags[host.String()]
	}

	env := map[string]string{}

	// A build puts its files at the top of the store path. An artifact's
	// download is unpacked under "pkg".
	files := realized.Path
	if !build {
		files = filepath.Join(realized.Path, "pkg")
	}

	for name, value := range m.Env {
		expanded, err := manifest.Expand(value, map[string]string{
			"prefix": realized.Path, "pkg": files, "version": m.Version.Value, "tag": m.Tag,
		})
		if err != nil {
			return installed{}, fmt.Errorf("env.%s: %w", name, err)
		}

		env[name] = expanded
	}

	platforms[host.String()] = entry

	firstUseOthers, err := e.lockOthers(ctx, opts, req, m, h.release, platforms, hostBuild{
		entry: entry, deps: deps.prefixes, npmRegistry: opts.NPMRegistry,
		pypiIndex: opts.PyPIIndex, goProxy: opts.GoProxy, log: req.log,
	})
	if err != nil {
		return installed{}, err
	}

	return installed{
		profile: profile.Package{
			Name:      m.Package.Name,
			Version:   m.Version.Value,
			Ref:       r.String(),
			StorePath: realized.Path,
			Closure:   deps.closure,
			BuildOnly: deps.buildOnly(buildDeps),
			Env:       env,
			Service:   req.service,
			System:    req.system,
			RunAs:     req.runAs,
		},
		lock:           lockEntry(req, m, fetched, inferred, platforms, deps.locks),
		closure:        append([]string{realized.Path}, deps.closure...),
		firstUse:       realized.FirstUse,
		firstUseOthers: firstUseOthers,
		inferred:       inferred,
		unsandboxed:    realized.Unsandboxed,
		unnamedScripts: realized.UnnamedScripts,
		substituted:    deps.substituted,
		cacheNotes:     deps.cacheNotes,
		notes:          deps.notes,
		host:           append(hostHere(m.Host), deps.host...),
	}, nil
}

// fromCache takes the build at path that a cache had, and returns its lock
// entry.
func (e env) fromCache(h *hostInstall, path string) (lock.Platform, error) {
	m, req, host, previous, deps := h.m, h.req, h.host, h.req.previous, h.deps

	// A package from a cache runs none of the manifest's commands. Only its
	// [env] needs approval, and an empty artifact makes the approver ask about
	// that alone. A cache never holds an impure package.
	if err := req.approve(m, host, &manifest.Artifact{}); err != nil {
		return lock.Platform{}, err
	}

	deps.substituted = append(deps.substituted, m.Package.Name)

	// The cache entry holds the pins of the build that made it.
	meta, _ := store.ReadMeta(path)
	if h.pinnedVendor != "" && meta.VendorSHA256 != "" && h.pinnedVendor != meta.VendorSHA256 {
		return lock.Platform{}, fmt.Errorf(
			"%s: %w: oku.lock pinned %s, the build in the cache downloaded %s",
			m.Package.Name, store.ErrVendorChanged, h.pinnedVendor, meta.VendorSHA256,
		)
	}

	return keepPins(lock.Platform{
		Strategy:     strategyBuild,
		VendorSHA256: meta.VendorSHA256,
		URL:          meta.URL,
		SHA256:       meta.SHA256,
		Verified:     h.sourceCheck,
	}, previous, m, host), nil
}

// buildHere builds the package at path on this machine. When the tree of an
// npm: package holds install scripts that the manifest does not name, it
// returns them instead, so the package can be translated again with them.
func (e env) buildHere(
	h *hostInstall,
	path string,
	buildDeps int,
) (store.Realized, lock.Platform, []string, error) {
	ctx, opts, m, req, host, previous, deps := h.ctx, h.opts, h.m, h.req, h.host, h.req.previous, h.deps

	// The tree of an npm: package may hold install scripts. oku installs it in
	// a temporary directory with no scripts to find them, then translates the
	// package again with them named. The one approval lists them, and the one
	// build runs them. oku looked for them when it made a build that is in the
	// store.
	_, stored := store.ReadMeta(path)
	if req.ref.Kind == ref.NPM && req.npmScripts == nil && (stored != nil || req.rebuild) &&
		store.CanCrossVendor(m.Build, host) {
		found, err := e.store().Build(ctx, m, host, store.BuildOptions{
			Deps: deps.prefixes, Log: req.log, NPMRegistry: opts.NPMRegistry, VendorOnly: true,
		})
		if err != nil {
			return store.Realized{}, lock.Platform{}, nil, fmt.Errorf("%s: %w", m.Package.Name, err)
		}

		if len(found.UnnamedScripts) > 0 {
			return store.Realized{}, lock.Platform{}, found.UnnamedScripts, nil
		}
	}

	if err := req.approve(m, host, nil); err != nil {
		return store.Realized{}, lock.Platform{}, nil, err
	}

	// A failed build names what the host lacks.
	missing, err := hostSystem(opts).Check(hostHere(m.Host))
	if err != nil {
		return store.Realized{}, lock.Platform{}, nil, err
	}

	built := publishedSource(m, h.release, host)

	realized, err := e.store().Build(ctx, built, host, store.BuildOptions{
		Deps: deps.prefixes, Log: req.log, PinnedVendor: h.pinnedVendor, Progress: req.progress,
		NPMRegistry: opts.NPMRegistry, PyPIIndex: opts.PyPIIndex, GoProxy: opts.GoProxy,
		PinnedSource: h.pinnedSource, Rebuild: req.rebuild,
		RuntimeDeps: deps.prefixes[buildDeps:],
	})
	if err != nil {
		for _, lack := range missing {
			err = fmt.Errorf("%w\n%s", err, missingLine(lack, nil))
		}

		return store.Realized{}, lock.Platform{}, nil, fmt.Errorf("%s: %w", m.Package.Name, err)
	}

	if realized.MalwareUnchecked != "" {
		deps.notes = append(deps.notes, fmt.Sprintf(
			"%s: oku could not ask OSV about the packages of the %s", m.Package.Name, realized.MalwareUnchecked,
		))
	}

	// A manifest of the user's names its scripts itself, so oku only says so.
	if len(realized.UnnamedScripts) > 0 && req.ref.Kind != ref.NPM {
		deps.notes = append(deps.notes, fmt.Sprintf(
			"%s: the install scripts of %s did not run, since the npm step's scripts does not name them",
			m.Package.Name, strings.Join(realized.UnnamedScripts, ", "),
		))
	}

	for _, missing := range realized.MissingDeps {
		deps.notes = append(deps.notes, fmt.Sprintf(
			"%s: %s loads %s, which is not in runtime.deps, so it breaks after `oku gc` or on another machine",
			m.Package.Name,
			missing.File,
			missing.Package,
		))
	}

	entry := keepPins(lock.Platform{
		Strategy: strategyBuild, Impure: realized.Impure, VendorSHA256: realized.VendorSHA256,
		URL: realized.SourceURL, SHA256: realized.SHA256, Verified: h.sourceCheck,
	}, previous, m, host)

	// A build from before oku recorded the source archive has no pin for it.
	if entry.SHA256 == "" {
		pin, err := e.store().PinBuild(ctx, built, host, store.BuildPin{})
		if err != nil {
			return store.Realized{}, lock.Platform{}, nil, fmt.Errorf("%s: %w", m.Package.Name, err)
		}

		entry.URL, entry.SHA256, entry.Verified = pin.SourceURL, pin.SHA256, h.sourceCheck
		realized.FirstUse = realized.FirstUse || pin.FirstUse
	}

	return realized, entry, nil, nil
}

// download installs artifact, the download that fits this machine. keep
// reports that the release is the one oku.lock pins.
func (e env) download(
	h *hostInstall,
	artifact manifest.Artifact,
	keep bool,
) (store.Realized, lock.Platform, error) {
	ctx, opts, m, req, host, deps := h.ctx, h.opts, h.m, h.req, h.host, h.deps
	// When upstream left a locked moving tag in place, download refreshes the
	// release's digests, and the pins of the other platforms use them too.
	r, previous, release := req.ref, req.previous, &h.release

	// A digest that oku.lock pinned for this version and URL still applies,
	// even when the manifest gives none.
	pinned := ""
	if at := previous.Platforms[host.String()]; previous.VersionOn(host.String()) == m.Version.Value &&
		at.URL == artifact.URL {
		pinned = at.SHA256
	}

	// The locked build of a moving tag is gone once upstream moved the tag, so
	// a download would be a newer build under the locked version.
	if keep && m.Version.Tag != "" && !e.store().Has(m, artifact, host, pinned, deps.prefixes) {
		now, err := e.resolver(opts).Pick(ctx, m.Version, "")
		if err != nil {
			return store.Realized{}, lock.Platform{}, fmt.Errorf("%s: %w", r, err)
		}

		if now.Commit != previous.TagCommit {
			return store.Realized{}, lock.Platform{}, fmt.Errorf(
				"upstream moved the tag %s to %s since oku.lock was written, "+
					"and the locked build %s is gone\nrun `oku update %s` to take the new build",
				m.Version.Tag, now.Version, previous.Version, m.Package.Name,
			)
		}

		release.Digests = now.Digests
	}

	stated := artifactVerified(m, artifact, *release)

	if artifact.SHA256 == "" && artifact.SHA256URL == "" {
		artifact.SHA256 = release.Digests[artifact.URL]
	}

	// The npm registry publishes a sha512 for every version's download.
	if artifact.SHA256 == "" && artifact.SHA256URL == "" && artifact.Integrity == "" {
		artifact.Integrity = release.Integrity[artifact.URL]
	}

	if req.acceptDigest && (artifact.SHA256 != "" || artifact.SHA256URL != "") {
		pinned = ""
	}

	verified := pinVerified(stated, pinned != "", previous.Platforms[host.String()])
	if err := req.checkVerified(host, verified); err != nil {
		return store.Realized{}, lock.Platform{}, err
	}

	if verified == lock.VerifiedFirstUse && pinned == "" {
		if err := req.trust(m.Package.Name, m.Version.Value, host); err != nil {
			return store.Realized{}, lock.Platform{}, err
		}
	}

	auth := e.fetcher(opts).Hosts.AuthFor(m.Version.From, m.Version.Repo)

	if artifact.Completions.Generate != "" || len(m.Env) > 0 {
		if err := req.approve(m, host, &artifact); err != nil {
			return store.Realized{}, lock.Platform{}, err
		}
	}

	realized, err := e.store().As(auth).SignedAfter(req.signedAfter(host, m.Version.Value)).Realize(
		ctx, m, artifact, host, pinned, deps.prefixes,
	)
	if err != nil {
		return store.Realized{}, lock.Platform{}, err
	}

	entry := lock.Platform{
		Strategy: strategyArtifact,
		URL:      artifact.URL,
		SHA256:   realized.SHA256,
		Verified: verified,
		Commands: artifact.Completions.Generate != "",
		SignedAt: realized.SignedAt,
	}

	// A download that the lock pins, which the store had, keeps its time.
	if was := previous.Platforms[host.String()]; entry.SignedAt == 0 && was.SHA256 == entry.SHA256 {
		entry.SignedAt = was.SignedAt
	}

	return realized, entry, nil
}

// pickRelease parses the manifest in fetched and picks the release of it that
// req installs, which it sets in m. keep reports that the release is the one
// oku.lock pins.
func (e env) pickRelease(
	ctx context.Context,
	opts Options,
	req request,
	fetched ref.Fetched,
) (m *manifest.Manifest, release resolve.Release, keep bool, unchecked []string, err error) {
	r, previous := req.ref, req.previous

	m, err = manifest.Parse(fetched.Data, r.String())
	if err != nil {
		return nil, resolve.Release{}, false, nil, err
	}

	if !opts.FileDownloads {
		if err := localURLs(r, m, e.project); err != nil {
			return nil, resolve.Release{}, false, nil, err
		}
	}

	if req.wantManifest != "" && req.wantManifest != m.SHA256 {
		return nil, resolve.Release{}, false, nil, errManifestChanged
	}

	if err := req.pinSigner(m); err != nil {
		return nil, resolve.Release{}, false, nil, err
	}

	// A manifest without a signer also fails the check of a download that
	// oku.lock checked against a signature, so the hint names both flags.
	again := "--accept-key"
	if m.Package.SigningKey == "" && m.Package.SignerWorkflow == "" && !req.acceptWeaker &&
		previous.CheckedSignature() {
		again += " --accept-weaker-check"
	}

	// A signer that the list pins replaces the one the lock holds.
	if pinned := previous.SigningKey; pinned != "" && pinned != m.Package.SigningKey &&
		!req.acceptKey && req.signingKey == "" {
		now := "no signing key"
		if m.Package.SigningKey != "" {
			now = "the signing key " + m.Package.SigningKey
		}

		return nil, resolve.Release{}, false, nil, fmt.Errorf(
			"oku.lock pinned the signing key %s, and the manifest now has %s\n"+
				"if the developer announced this change, run the command again with %s",
			pinned, now, again,
		)
	}

	if pinned := previous.SignerWorkflow; pinned != "" && pinned != m.Package.SignerWorkflow &&
		!req.acceptKey && req.signerWorkflow == "" {
		now := "no signer workflow"
		if m.Package.SignerWorkflow != "" {
			now = "the signer workflow " + m.Package.SignerWorkflow
		}

		return nil, resolve.Release{}, false, nil, fmt.Errorf(
			"oku.lock pinned the signer workflow %s, and the manifest now has %s\n"+
				"if the developer announced this change, run the command again with %s",
			pinned, now, again,
		)
	}

	// A version in the list limits the versions oku may pick. sync stays on the
	// locked version while the list allows it, and add and update take the
	// newest that it allows.
	release = resolve.Release{
		Version: previous.Version, Tag: previous.Tag, Commit: previous.TagCommit,
	}

	if m.PerArtifact() && (r.Version != "" || req.constraint != "") {
		return nil, resolve.Release{}, false, nil, fmt.Errorf(
			"%s: each artifact finds its own version, so you cannot pick one", r,
		)
	}

	allowed, err := resolve.Matches(previous.Version, r.Version)
	if err != nil {
		return nil, resolve.Release{}, false, nil, fmt.Errorf("%s: %w", r, err)
	}

	keep = req.keepVersion && previous.Version != "" && allowed

	// waiting is a newer release that the minimum release age held back.
	var waiting resolve.Release

	switch {
	case m.PerArtifact():
		release, unchecked, err = e.artifactVersions(ctx, opts, req, m, keep)
	case keep:
	case r.Version == "" && req.constraint != "":
		release, waiting, err = e.resolverAged(opts, req.releaseAge).
			PickWaiting(ctx, m.Version, req.constraint)
	default:
		release, waiting, err = e.resolverAged(opts, req.releaseAge).
			PickWaiting(ctx, m.Version, r.Version)
	}

	// The minimum release age never takes a package back from a version the
	// lock holds, as one taken with --min-release-age 0.
	if waiting.Version != "" && allowed && previous.Version != "" &&
		(errors.Is(err, resolve.ErrTooNew) ||
			err == nil && resolve.Compare(previous.Version, release.Version) > 0) {
		release, err = resolve.Release{
			Version: previous.Version, Tag: previous.Tag, Commit: previous.TagCommit,
		}, nil
	}

	if err != nil {
		return nil, resolve.Release{}, false, nil, fmt.Errorf("%s: %w", r, err)
	}

	if release.Tag == "" {
		release.Tag = release.Version
	}

	if err := manifest.CheckVersion(release.Version); err != nil {
		return nil, resolve.Release{}, false, nil, fmt.Errorf("%s: %w", r, err)
	}

	m.Version.Value, m.Tag, m.TagCommit = release.Version, release.Tag, release.Commit

	return m, release, keep, unchecked, nil
}

// hostStrategy returns the artifact of m for host, and whether oku builds m
// from source there instead.
func hostStrategy(
	m *manifest.Manifest,
	req request,
	host platform.Platform,
) (manifest.Artifact, bool, error) {
	artifact, ok, err := m.Select(host)
	if err != nil {
		return manifest.Artifact{}, false, err
	}

	// A platform whose lock entry says "build" is built from source again.
	build := req.fromSource || req.previous.Platforms[host.String()].Strategy == strategyBuild &&
		req.previous.VersionOn(host.String()) == m.Version.Value

	switch {
	case (build || !ok) && m.BuildsOn(host):
		build = true
	case build:
		return manifest.Artifact{}, false, cannotBuild(m, host)
	case !ok:
		return manifest.Artifact{}, false, fmt.Errorf(
			"%s has no artifact for %s", m.Package.Name, host,
		)
	}

	return artifact, build, nil
}

// builds reports whether p builds m from source: when --from-source asks, when
// at, the entry of p in oku.lock at this version, is a build, or when no
// artifact fits p.
func builds(m *manifest.Manifest, p platform.Platform, at lock.Platform, fromSource bool) bool {
	_, ok, _ := m.Select(p)

	return (fromSource || at.Strategy == strategyBuild || !ok) && m.BuildsOn(p)
}

// buildDepsOf returns the build deps of m, each with its when narrowed to the
// platforms that build m, so any machine pins them for the same platforms.
// platforms holds the entry of each platform in oku.lock.
func buildDepsOf(
	m *manifest.Manifest,
	platforms map[string]lock.Platform,
	fromSource bool,
) []manifest.Dep {
	builders := slices.DeleteFunc(platform.All(), func(p platform.Platform) bool {
		return !builds(m, p, platforms[p.String()], fromSource)
	})

	// An empty When matches every platform.
	if len(builders) == 0 {
		return nil
	}

	var (
		deps  []manifest.Dep
		cover = platform.Cover(builders)
	)

	for _, dep := range m.Build.Deps {
		if when, ok := dep.When.And(cover); ok {
			dep.When = when
			deps = append(deps, dep)
		}
	}

	return deps
}

// cannotBuild reports why oku cannot build m from source on p.
func cannotBuild(m *manifest.Manifest, p platform.Platform) error {
	if m.HasBuild() {
		return fmt.Errorf("the [build] of %s leaves out %s in its when", m.Package.Name, p)
	}

	return fmt.Errorf("%s has no [build], so it cannot be built from source", m.Package.Name)
}

// keepPins fills the pins that entry lacks from the entry of the same build in
// previous. A store path from before oku recorded the pins of a build reports
// none, and the lock would lose them otherwise.
func keepPins(
	entry lock.Platform,
	previous lock.Package,
	m *manifest.Manifest,
	host platform.Platform,
) lock.Platform {
	at := previous.Platforms[host.String()]
	if at.Strategy != strategyBuild || previous.ManifestSHA256 != m.SHA256 ||
		previous.VersionOn(host.String()) != m.Version.Value {
		return entry
	}

	entry.VendorSHA256 = cmp.Or(entry.VendorSHA256, at.VendorSHA256)

	if entry.SHA256 == "" {
		entry.URL, entry.SHA256, entry.Verified = at.URL, at.SHA256, at.Verified
	}

	return entry
}

// keptPlatforms returns the platform entries of previous that still describe m.
// When each artifact finds its own version, an entry stays unless oku found
// another version for its platform.
func keptPlatforms(
	previous lock.Package,
	m *manifest.Manifest,
	r ref.Ref,
) map[string]lock.Platform {
	platforms := map[string]lock.Platform{}

	if previous.ManifestSHA256 != m.SHA256 || previous.Ref != r.String() {
		return platforms
	}

	if !m.PerArtifact() {
		if previous.Version == m.Version.Value {
			maps.Copy(platforms, previous.Platforms)
		}

		return platforms
	}

	for key, at := range previous.Platforms {
		if now := m.Versions[key]; now == "" || now == at.Version {
			platforms[key] = at
		}
	}

	return platforms
}

// lockedVersion returns the version that the lock entry of m names. When each
// artifact finds its own version, that is the version of the first platform in
// order, so every machine writes the same one.
func lockedVersion(m *manifest.Manifest, platforms map[string]lock.Platform) string {
	if at, ok := summaryPlatform(m, platforms); ok {
		return at.Version
	}

	return m.Version.Value
}

// summaryPlatform returns the platform whose version and tag stand for a
// manifest whose artifacts find their own versions: the first in order that
// has a version, so every machine writes the same lock.
func summaryPlatform(m *manifest.Manifest, platforms map[string]lock.Platform) (lock.Platform, bool) {
	if !m.PerArtifact() {
		return lock.Platform{}, false
	}

	for _, key := range slices.Sorted(maps.Keys(platforms)) {
		if platforms[key].Version != "" {
			return platforms[key], true
		}
	}

	return lock.Platform{}, false
}

// artifactVersions finds the version of each platform that req installs or
// pins, for a manifest whose artifacts find their own versions, and keeps them
// in m.Versions. With keep, a platform keeps the version oku.lock pins for it.
// It returns the release of the platform that req installs.
func (e env) artifactVersions(
	ctx context.Context,
	opts Options,
	req request,
	m *manifest.Manifest,
	keep bool,
) (resolve.Release, []string, error) {
	targets := []platform.Platform{req.target()}

	// lockOthers pins other platforms only then.
	if !req.keepVersion || req.strictPlatforms || req.lockOnly {
		targets = append(targets, req.platforms...)
	}

	m.Versions, m.Tags = map[string]string{}, map[string]string{}
	// A version source is its printed form, since it holds a list.
	found := map[string]resolve.Release{}
	// The digests that hosts report for every platform's release, so oku checks
	// each platform's download against its own.
	digests := map[string]string{}

	var unchecked []string

	for _, p := range targets {
		i := slices.IndexFunc(m.Artifacts, func(a manifest.Artifact) bool { return a.Match.Matches(p) })
		if i < 0 {
			continue
		}

		source := *m.Artifacts[i].Version

		var release resolve.Release
		if keep {
			at := req.previous.Platforms[p.String()]
			release = resolve.Release{Version: at.Version, Tag: at.Tag}
		}

		if release.Version == "" {
			release = found[fmt.Sprintf("%#v", source)]
		}

		if release.Version == "" {
			var err error

			release, err = e.resolverAged(opts, req.releaseAge).Pick(ctx, source, "")

			// lockOthers skips a platform it cannot pin, unless the platforms are
			// strict.
			if err != nil && p != req.target() && !req.strictPlatforms {
				continue
			}

			if err != nil {
				return resolve.Release{}, nil, fmt.Errorf("%s for %s: %w", m.Package.Name, p, err)
			}

			found[fmt.Sprintf("%#v", source)] = release

			// A source with no release time asks, as the package's own version
			// does, for each platform's new version.
			if req.checkAge != nil && req.releaseAge > 0 && release.Published.IsZero() &&
				ageKnowable(source) && release.Version != req.previous.Platforms[p.String()].Version {
				shown := release.Version
				if p != req.target() {
					shown += " for " + p.String()
				}

				note, err := req.checkAge(m.Package.Name, shown, "")
				if err != nil {
					return resolve.Release{}, nil, err
				}

				if note {
					unchecked = append(unchecked, shown)
				}
			}
		}

		if err := manifest.CheckVersion(release.Version); err != nil {
			return resolve.Release{}, nil, fmt.Errorf("%s for %s: %w", m.Package.Name, p, err)
		}

		m.Versions[p.String()] = release.Version
		if release.Tag != "" && release.Tag != release.Version {
			m.Tags[p.String()] = release.Tag
		}

		maps.Copy(digests, release.Digests)
	}

	version := m.Versions[req.target().String()]

	return resolve.Release{
		Version: version, Tag: cmp.Or(m.Tags[req.target().String()], version), Digests: digests,
	}, unchecked, nil
}

// lockEntry returns the lock entry of m.
func lockEntry(
	req request,
	m *manifest.Manifest,
	fetched ref.Fetched,
	inferred string,
	platforms map[string]lock.Platform,
	deps []lock.Package,
) lock.Package {
	return lock.Package{
		Name:           m.Package.Name,
		Ref:            req.ref.String(),
		Commit:         fetched.Commit,
		ManifestSHA256: m.SHA256,
		Version:        lockedVersion(m, platforms),
		SigningKey:     m.Package.SigningKey,
		SignerWorkflow: m.Package.SignerWorkflow,
		Tag:            tagFor(m, platforms),
		TagCommit:      m.TagCommit,
		Inferred:       inferred != "" || req.previous.Inferred && req.keepVersion,
		Manifest:       inferredText(inferred, req),
		Asset:          inferredAs(inferred, req, req.inferAsset()),
		Bins:           inferredAs(inferred, req, req.inferBins()),
		Platforms:      platforms,
		Deps:           deps,
	}
}

// resolveOnly returns the lock entry of m for the platforms of req, none of
// which is the host, and the entries of its deps. It installs nothing.
func (e env) resolveOnly(
	ctx context.Context,
	opts Options,
	req request,
	m *manifest.Manifest,
	release resolve.Release,
	fetched ref.Fetched,
	inferred string,
) (installed, error) {
	platforms := keptPlatforms(req.previous, m, req.ref)

	firstUse, err := e.lockOthers(ctx, opts, req, m, release, platforms, hostBuild{})
	if err != nil {
		return installed{}, err
	}

	// A platform that builds needs the build deps too.
	wanted := append(buildDepsOf(m, platforms, req.fromSource), m.Runtime.Deps...)

	deps, err := e.installDeps(ctx, opts, req, fetched, wanted)
	if err != nil {
		return installed{}, err
	}

	return installed{
		lock:           lockEntry(req, m, fetched, inferred, platforms, deps.locks),
		firstUseOthers: firstUse,
		inferred:       inferred,
	}, nil
}

// lockOthers pins m in platforms for each platform of req that has no entry
// yet, or whose build entry lacks a pin. It installs nothing.
// host is the install on this machine, or the zero value. It returns the
// platforms whose download it trusted on first use.
func (e env) lockOthers(
	ctx context.Context,
	opts Options,
	req request,
	m *manifest.Manifest,
	release resolve.Release,
	platforms map[string]lock.Platform,
	host hostBuild,
) ([]string, error) {
	// A package built from source pins a build in place of each download.
	downloads := req.fromSource && slices.ContainsFunc(req.platforms, func(p platform.Platform) bool {
		return platforms[p.String()].Strategy != strategyBuild
	})

	if req.keepVersion && !req.strictPlatforms && !req.lockOnly && !downloads {
		return nil, nil
	}

	var firstUse []string

	auth := e.fetcher(opts).Hosts.AuthFor(m.Version.From, m.Version.Repo)

	for _, p := range req.platforms {
		// An artifact that is pinned is complete. A build may still lack a pin that
		// an older oku did not write, and pinFor adds only what is missing.
		at, kept := platforms[p.String()]

		// update labels the check of each kept entry again, as it does on this
		// machine, so the label does not depend on which machine ran it. A
		// download is pinned again only where something states its digest.
		relabel := kept && req.acceptDigest && p != platform.Host()

		if kept && at.Strategy != strategyBuild {
			switch {
			case req.fromSource:
				at = lock.Platform{}
			case !relabel || !statesDigest(m, release, p):
				continue
			}
		}

		// Progress names the version of p, not the host's.
		scoped := ctx
		if m.PerArtifact() {
			scoped = status.Scope(ctx, m.Package.Name+" "+m.Versions[p.String()])
		}

		version := cmp.Or(m.Versions[p.String()], m.Version.Value)

		entry, trusted, err := pinFor(
			scoped, e.store().As(auth).SignedAfter(req.signedAfter(p, version)), m, release, p, host, at,
			req.fromSource, relabel,
		)
		if err != nil && (req.strictPlatforms || req.fromSource) {
			return nil, err
		}

		if err != nil {
			continue
		}

		// A new label of the same file weakens nothing.
		sameFile := relabel && entry.URL == at.URL && entry.SHA256 == at.SHA256
		if err := req.checkVerified(p, entry.Verified); err != nil && !sameFile {
			return nil, err
		}

		if trusted {
			if err := req.trust(m.Package.Name, cmp.Or(m.Versions[p.String()], m.Version.Value), p); err != nil {
				return nil, err
			}

			firstUse = append(firstUse, p.String())
		}

		platforms[p.String()] = entry
	}

	return firstUse, nil
}

// hostBuild is what pinning another platform takes from the install on this
// machine: its lock entry, and the deps and options of its build.
type hostBuild struct {
	entry       lock.Platform
	deps        []store.Dep
	npmRegistry string
	pypiIndex   string
	goProxy     string
	log         io.Writer
}

// pinFor returns the lock entry of m for platform p, and whether oku trusted a
// download for it. host is the install on this machine, and at is the entry
// that oku.lock holds for p, whose pins stay. fromSource pins a build even
// where an artifact fits. relabel takes the check from what states the digest
// now, not from at.
func pinFor(
	ctx context.Context,
	s *store.Store,
	m *manifest.Manifest,
	release resolve.Release,
	p platform.Platform,
	host hostBuild,
	at lock.Platform,
	fromSource, relabel bool,
) (lock.Platform, bool, error) {
	artifact, ok, err := m.Select(p)

	switch {
	case err != nil:
		return lock.Platform{}, false, err
	case fromSource && !m.BuildsOn(p):
		return lock.Platform{}, false, cannotBuild(m, p)
	case builds(m, p, at, fromSource):
		pin, err := s.PinBuild(ctx, publishedSource(m, release, p), p, store.BuildPin{SourceURL: at.URL, SHA256: at.SHA256})
		if err != nil {
			return lock.Platform{}, false, fmt.Errorf("%s for %s: %w", m.Package.Name, p, err)
		}

		pinned := at.SHA256 != "" && at.URL == pin.SourceURL && !relabel
		entry := lock.Platform{
			Strategy: strategyBuild, Impure: pin.Impure, URL: pin.SourceURL, SHA256: pin.SHA256,
			Verified: sourceVerified(m, release, p, pinned, at), VendorSHA256: at.VendorSHA256,
		}

		// Go and cargo vendor the same files on every platform, so the digest of
		// the build on this machine holds for p too. npm installs the packages of
		// the platform it is told, so oku downloads those of p and builds nothing.
		switch {
		case host.entry.Strategy != strategyBuild || entry.VendorSHA256 != "":
		case store.VendorPortable(m.Build, platform.Host(), p):
			entry.VendorSHA256 = host.entry.VendorSHA256
		case store.CanCrossVendor(m.Build, p):
			vendored, err := s.Build(ctx, m, p, store.BuildOptions{
				Deps: host.deps, Log: host.log, NPMRegistry: host.npmRegistry,
				PyPIIndex: host.pypiIndex, GoProxy: host.goProxy, VendorOnly: true,
			})
			if err != nil {
				return lock.Platform{}, false, fmt.Errorf("%s for %s: %w", m.Package.Name, p, err)
			}

			entry.VendorSHA256 = vendored.VendorSHA256
		}

		// The install on this machine already reported the archive they share.
		return entry, pin.FirstUse && pin.SourceURL != host.entry.URL, nil
	case !ok:
		return lock.Platform{}, false, fmt.Errorf("%s has no artifact for %s", m.Package.Name, p)
	}

	verified := pinVerified(artifactVerified(m, artifact, release), false, at)

	if artifact.SHA256 == "" && artifact.SHA256URL == "" {
		artifact.SHA256 = release.Digests[artifact.URL]
		artifact.Integrity = cmp.Or(artifact.Integrity, release.Integrity[artifact.URL])
	}

	pin, err := s.Pin(ctx, m, artifact)
	if err != nil {
		return lock.Platform{}, false, fmt.Errorf("%s for %s: %w", m.Package.Name, p, err)
	}

	return lock.Platform{
		Strategy: strategyArtifact, URL: artifact.URL, SHA256: pin.SHA256, Verified: verified,
		Commands: artifact.Completions.Generate != "", Version: m.Versions[p.String()],
		Tag: m.Tags[p.String()], SignedAt: pin.SignedAt,
	}, pin.FirstUse, nil
}

// statesDigest reports whether something states the digest of the artifact of
// m for p, so oku can check it again without a download.
func statesDigest(m *manifest.Manifest, release resolve.Release, p platform.Platform) bool {
	artifact, ok, err := m.Select(p)

	return err == nil && ok && artifactVerified(m, artifact, release) != ""
}

// target returns the platform that an inferred manifest must fit. That is the
// host, or the first platform of a request that only locks.
func (req request) target() platform.Platform {
	if req.lockOnly {
		return req.platforms[0]
	}

	return platform.Host()
}

// manifestData returns the manifest for req. A GitHub repo without a manifest
// gets an inferred one, which is returned a second time as text. Sync reuses the
// inferred text in the lock, so it installs from what the user saw.
func (e env) manifestData(
	ctx context.Context,
	opts Options,
	req request,
) (ref.Fetched, infer.Inferred, error) {
	// The manifest inferred for the locked version holds that release's assets
	// and signatures, so a list version that leaves out the locked one infers
	// again.
	if allowed, _ := resolve.Matches(req.previous.Version, req.ref.Version); req.keepVersion &&
		req.previous.Inferred && allowed {
		return ref.Fetched{
			Data:   []byte(req.previous.Manifest),
			Commit: req.previous.Commit,
		}, infer.Inferred{}, nil
	}

	if write := e.inferrerOf(req.ref.Kind); write != nil {
		text, err := e.inferAt(ctx, opts, cmp.Or(req.ref.Version, req.constraint), req.releaseAge, func(version string) (string, string, error) {
			at := req
			at.ref.Version = version
			text, err := write(ctx, opts, at)

			return text, "", err
		})

		return ref.Fetched{Data: []byte(text)}, infer.Inferred{Text: text}, err
	}

	defer e.prefetch(ctx, opts, req)()

	fetched, err := e.fetcher(opts).Fetch(ctx, req.ref, req.commit, ref.Manifest)

	if req.ref.Kind == ref.HTTP && isDownload(req.ref, fetched.Data, err) {
		if req.asset != "" {
			return fetched, infer.Inferred{}, fmt.Errorf("--asset does not apply, %s is the asset", req.ref)
		}

		text, err := e.inferrer(opts).FromURL(ctx, req.ref.Location, req.target(), req.inferBins())
		if err != nil {
			return ref.Fetched{}, infer.Inferred{}, err
		}

		return ref.Fetched{Data: []byte(text)}, infer.Inferred{Text: text}, nil
	}

	if err == nil && (req.asset != "" || len(req.bins) > 0) {
		return fetched, infer.Inferred{}, fmt.Errorf(
			"--asset and --bin apply when oku infers a manifest, and %s has one", req.ref,
		)
	}

	if err == nil || !errors.Is(err, ref.ErrNotFound) ||
		req.ref.Kind != ref.Forge || req.ref.Fragment != "" {
		return fetched, infer.Inferred{}, err
	}

	var (
		inferred infer.Inferred
		first    error
	)

	// A release with no asset for the host may still have one for a platform of
	// the lock, which add and sync then pin without installing it here.
	targets := []platform.Platform{req.target()}
	if req.fit != fitStrict && !req.lockOnly {
		targets = append(targets, req.platforms...)
	}

	for i, target := range targets {
		_, err = e.inferAt(ctx, opts, cmp.Or(req.ref.Version, req.constraint), req.releaseAge, func(version string) (string, string, error) {
			var err error

			inferred, err = e.inferrer(opts).Manifest(
				ctx, req.ref.Scheme, req.ref.Location, target, infer.Options{
					Version:   version,
					Asset:     req.inferAsset(),
					Bins:      req.inferBins(),
					Platforms: req.platforms,
					Name:      req.name,
				},
			)

			return inferred.Text, inferred.Tag, err
		})

		if i == 0 && err != nil {
			first = err
		}

		if !errors.Is(err, infer.ErrNoAsset) {
			break
		}
	}

	// The host's error names the assets, unless another platform failed for a
	// reason of its own.
	if errors.Is(err, infer.ErrNoAsset) {
		err = first
	}

	if err != nil {
		return ref.Fetched{}, infer.Inferred{}, err
	}

	return ref.Fetched{Data: []byte(inferred.Text), Commit: fetched.Commit}, inferred, nil
}

// prefetch starts two lookups that inferring req again makes once it finds no
// manifest: the newest release and the first page of the release list. It does
// so only when the lock says oku inferred req before. The answers of the
// command keep them, so inference and the version pick read them without
// waiting on the manifest. The returned function waits for the lookups.
func (e env) prefetch(ctx context.Context, opts Options, req request) func() {
	var wg sync.WaitGroup

	if !req.previous.Inferred || req.ref.Kind != ref.Forge || req.ref.Fragment != "" {
		return wg.Wait
	}

	server, repo, err := e.fetcher(opts).Hosts.Open(req.ref.Scheme, req.ref.Location)
	if err != nil {
		return wg.Wait
	}

	// inferAt reads the newest release for no version, and picks from the list
	// unless it has no version and no release age.
	want := cmp.Or(req.ref.Version, req.constraint)
	if want == "" {
		wg.Go(func() { _, _ = server.Release(ctx, repo, "") })
	}

	if want != "" || req.releaseAge > 0 {
		wg.Go(func() { _, _, _ = server.Releases(ctx, repo, false) })
	}

	return wg.Wait
}

// inferAt infers a manifest with write for the version that want selects. An
// inferrer reads one exact version, and a forge inferrer falls back to the
// newest release when no tag matches. write returns the manifest, and the tag
// of the release it read when it knows it. inferAt then picks a version from
// the first manifest's versions. It infers again only when the pick is not the
// release the first inference read, as for a range, a prefix such as "22", or a
// newest release that is too new.
func (e env) inferAt(
	ctx context.Context,
	opts Options,
	want string,
	age time.Duration,
	write func(version string) (string, string, error),
) (string, error) {
	// The newest release may be too new, so the pick from the versions decides.
	if want == "" && age == 0 {
		text, _, err := write("")

		return text, err
	}

	first := want
	if resolve.IsRange(want) {
		first = ""
	}

	text, tag, err := write(first)
	if errors.Is(err, infer.ErrNoVersion) {
		first = ""
		text, tag, err = write(first)
	}

	if err != nil {
		return "", err
	}

	m, err := manifest.Parse([]byte(text), "the inferred manifest")
	if err != nil {
		return "", err
	}

	release, err := e.resolverAged(opts, age).Pick(ctx, m.Version, want)

	// pickRelease decides what to do when every version is too new, since the
	// lock may hold one.
	if errors.Is(err, resolve.ErrTooNew) {
		return text, nil
	}

	if err != nil || release.Version == first || tag != "" && release.Tag == tag {
		return text, err
	}

	// Forge inference gets the tag, which names the release exactly. The version
	// would make it try a bare tag and then a "v" tag.
	version := release.Version
	if tag != "" {
		version = release.Tag
	}

	text, _, err = write(version)

	return text, err
}

// isDownload reports whether a URL is the package itself and not a manifest.
// data and err are what reading it as a manifest gave. A path that ends in
// ".toml" is always a manifest, and so is a URL that does not exist, so that
// the user sees that error. Anything else is a download unless it parses as a
// manifest. Reading a download over the manifest size limit fails, so err is
// set for it.
func isDownload(r ref.Ref, data []byte, err error) bool {
	at, parseErr := url.Parse(r.Location)
	if parseErr != nil || strings.HasSuffix(at.Path, ".toml") || errors.Is(err, ref.ErrNotFound) {
		return false
	}

	if err != nil {
		return true
	}

	_, err = manifest.Parse(data, r.String())

	return err != nil
}

// inferNPM writes the manifest of an npm ref. The programs run through the
// package that [runtimes] of the list names for node, else the one config.toml
// names, else through the node on PATH.
func (e env) inferNPM(ctx context.Context, opts Options, req request) (string, error) {
	if req.asset != "" || len(req.bins) > 0 {
		return "", fmt.Errorf(
			"--asset and --bin do not apply, %s lists its download and its programs", req.ref,
		)
	}

	npmOpts := infer.NPMOptions{Registry: opts.NPMRegistry, Version: req.ref.Version, Scripts: req.npmScripts}

	var err error

	npmOpts.Node, npmOpts.NodeName, err = e.runtime(ctx, opts, "node")
	if err != nil {
		return "", err
	}

	if npmOpts.Node.Ref == "" && platform.Host().OS == "windows" {
		return "", fmt.Errorf(
			"%s needs node, and Windows cannot run a script through PATH\n%s",
			req.ref, runtimeHint("node", "node", e.listPath()),
		)
	}

	text, err := e.inferrer(opts).FromNPM(ctx, req.ref.Location, npmOpts)
	if errors.Is(err, infer.ErrNeedsNPM) {
		return "", fmt.Errorf("%w\n%s", err, runtimeHint("node", "node and npm", e.listPath()))
	}

	return text, err
}

// runtimeHint tells the user to name a package for the runtime name in the list
// at where. It links an example manifest and the guide.
func runtimeHint(name, provides, where string) string {
	return fmt.Sprintf(
		"set runtimes.%s in %s to the ref of a package that provides %s\n"+
			"example: https://github.com/y3owk1n/oku/blob/main/examples/runtimes/%s.toml\n"+
			"guide: https://github.com/y3owk1n/oku/blob/main/docs/guides/npm-pypi-go-cargo.md"+
			"#name-the-toolchains-in-runtimes",
		name, where, provides, name,
	)
}

// fromRegistry reports whether a ref of kind names a package of a registry,
// whose manifest oku always infers.
func fromRegistry(kind ref.Kind) bool {
	return slices.Contains(
		[]ref.Kind{ref.NPM, ref.PyPI, ref.Go, ref.Cargo, ref.Cask, ref.Scoop, ref.Aqua, ref.Winget}, kind,
	)
}

// inferrerOf returns what writes the manifest of a ref of a registry, or nil
// for a ref that points at a manifest.
func (e env) inferrerOf(kind ref.Kind) func(context.Context, Options, request) (string, error) {
	return map[ref.Kind]func(context.Context, Options, request) (string, error){
		ref.NPM: e.inferNPM, ref.PyPI: e.inferPyPI, ref.Go: e.inferGo, ref.Cargo: e.inferCargo,
		ref.Cask: e.translate, ref.Scoop: e.translate, ref.Aqua: e.translate, ref.Winget: e.translate,
	}[kind]
}

// translate writes the manifest of a cask, scoop, aqua or winget ref from its
// recipe. The manifest downloads from the vendor and follows the vendor's
// versions.
func (e env) translate(ctx context.Context, opts Options, req request) (string, error) {
	if req.asset != "" || len(req.bins) > 0 {
		return "", fmt.Errorf("--asset and --bin do not apply, %s names its downloads and programs", req.ref)
	}

	switch req.ref.Kind {
	case ref.Cask:
		if strings.Contains(req.ref.Location, "/") {
			return e.inferrer(opts).FromTap(ctx, req.ref.Location)
		}

		return e.inferrer(opts).FromCask(ctx, req.ref.Location, opts.CaskAPI)
	case ref.Aqua:
		return e.inferrer(opts).FromAqua(ctx, req.ref.Location)
	case ref.Winget:
		return e.inferrer(opts).FromWinget(ctx, req.ref.Location)
	}

	return e.inferrer(opts).FromScoop(ctx, req.ref.Location)
}

// inferCargo writes the manifest of a cargo ref. The build runs the cargo of
// the package that [runtimes] names for rust, else the cargo on the user's PATH.
func (e env) inferCargo(ctx context.Context, opts Options, req request) (string, error) {
	if req.asset != "" || len(req.bins) > 0 {
		return "", fmt.Errorf("--asset and --bin do not apply, %s names its programs", req.ref)
	}

	rust, _, err := e.runtime(ctx, opts, "rust")
	if err != nil {
		return "", err
	}

	return e.inferrer(opts).FromCrates(ctx, req.ref.Location, infer.CratesOptions{
		API: opts.CratesAPI, Downloads: opts.CrateDownloads, Version: req.ref.Version, Rust: rust,
	})
}

// inferGo writes the manifest of a go ref. The build runs the go of the
// package that [runtimes] names for go, else the go on the user's PATH.
func (e env) inferGo(ctx context.Context, opts Options, req request) (string, error) {
	if req.asset != "" || len(req.bins) > 0 {
		return "", fmt.Errorf(
			"--asset and --bin do not apply, %s names its program", req.ref,
		)
	}

	goRef, _, err := e.runtime(ctx, opts, "go")
	if err != nil {
		return "", err
	}

	return e.inferrer(opts).FromGo(ctx, req.ref.Location, infer.GoOptions{
		Proxy: opts.GoProxy, Version: req.ref.Version, Go: goRef,
	})
}

// inferPyPI writes the manifest of a pypi ref. uv installs the package, and the
// programs run through the package that [runtimes] names for python. An upgrade
// of a python from PATH would break the programs, so oku requires that package.
func (e env) inferPyPI(ctx context.Context, opts Options, req request) (string, error) {
	if req.asset != "" || len(req.bins) > 0 {
		return "", fmt.Errorf(
			"--asset and --bin do not apply, %s lists its download and its programs", req.ref,
		)
	}

	python, _, err := e.runtime(ctx, opts, "python")
	if err != nil {
		return "", err
	}

	if python.Ref == "" {
		return "", fmt.Errorf(
			"%s needs python\n%s", req.ref, runtimeHint("python", "python3", e.listPath()),
		)
	}

	uv, _, err := e.runtime(ctx, opts, "uv")
	if err != nil {
		return "", err
	}

	return e.inferrer(opts).FromPyPI(ctx, req.ref.Location, infer.PyPIOptions{
		Index: opts.PyPIIndex, Version: req.ref.Version, Python: python, UV: uv,
	})
}

// runtime returns the package that [runtimes] names for the interpreter name,
// in the list or else in config.toml, with its version constraint, and that
// package's name. Both are empty when neither names one. The lock stores the
// manifest that holds the ref, so runtime names a package inside the list's
// directory relative to that directory. The lock then works in another checkout
// or home directory.
func (e env) runtime(ctx context.Context, opts Options, name string) (manifest.Dep, string, error) {
	// The list's refs are resolved already. A relative path in config.toml
	// starts at the directory of config.toml, not at the working directory.
	d, origin := e.runtimes[name], e.listPath()
	if d.Ref == "" {
		config, err := source.Read(e.configPath())
		if err != nil {
			return manifest.Dep{}, "", err
		}

		origin = e.configPath()

		if value, ok := config.Runtimes[name]; ok {
			if d, err = manifest.ParseDep(value); err != nil {
				return manifest.Dep{}, "", fmt.Errorf("runtimes.%s in %s: %w", name, origin, err)
			}

			if d.Ref, err = config.Expand(d.Ref); err != nil {
				return manifest.Dep{}, "", fmt.Errorf("runtimes.%s in %s: %w", name, origin, err)
			}
		}
	}

	if d.Ref == "" {
		return manifest.Dep{}, "", nil
	}

	r, err := ref.ParseIn(filepath.Dir(e.configPath()), d.Ref)
	if err != nil {
		return manifest.Dep{}, "", fmt.Errorf("runtimes.%s in %s: %w", name, origin, err)
	}

	fetched, err := e.fetcher(opts).Fetch(ctx, r, "", ref.Manifest)
	if err != nil {
		return manifest.Dep{}, "", fmt.Errorf("runtimes.%s in %s: %w", name, origin, err)
	}

	m, err := manifest.Parse(fetched.Data, r.String())
	if err != nil {
		return manifest.Dep{}, "", fmt.Errorf("runtimes.%s in %s: %w", name, origin, err)
	}

	d.Ref = ref.InDir(e.listDir(), r.String())

	return d, m.Package.Name, nil
}

// inferAsset and inferBins are the asset and the programs to infer with. A
// flag wins, and without one an update infers the way the lock recorded.
func (r request) inferAsset() string {
	if r.asset != "" {
		return r.asset
	}

	return r.previous.Asset
}

func (r request) inferBins() []string {
	if len(r.bins) > 0 {
		return r.bins
	}

	return r.previous.Bins
}

// inferredAs returns v for the lock entry of an inferred manifest, and the zero
// value for any other.
func inferredAs[T any](inferred string, req request, v T) T {
	if inferred != "" || req.previous.Inferred && req.keepVersion {
		return v
	}

	var zero T

	return zero
}

func inferredText(inferred string, req request) string {
	if inferred == "" && req.previous.Inferred && req.keepVersion {
		return req.previous.Manifest
	}

	return inferred
}

// warn prints a note the user should read but need not act on. On a terminal
// it starts with a glyph, and the lines after the first are indented under it.
func warn(w io.Writer, format string, args ...any) {
	s := ui.For(w)
	text := fmt.Sprintf(format, args...)

	if s.On() {
		text = s.Wrap(s.Note()+" "+strings.ReplaceAll(s.Code(s.Homes(text)), "\n", "\n  "), 2)
	}

	fmt.Fprintln(w, text)
}

// finished prints a line for something a command did, with a check in front
// on a terminal.
func finished(w io.Writer, format string, args ...any) {
	s := ui.For(w)
	fmt.Fprintln(w, s.Done(s.Homes(fmt.Sprintf(format, args...))))
}

// removed prints a line for something a command took away, with a minus in
// front on a terminal.
func removed(w io.Writer, format string, args ...any) {
	s := ui.For(w)
	fmt.Fprintln(w, s.Gone(s.Homes(fmt.Sprintf(format, args...))))
}

// reportNarrowed says which platforms the package has no artifact or build
// for, and the when that list now says for it.
func reportNarrowed(w io.Writer, got installed, listPath string) {
	if len(got.unsupported) == 0 {
		return
	}

	warn(
		w, "%s has no artifact or build for %s, so its entry in %s says when = %s",
		got.lock.Name, platformNames(got.unsupported), listPath, got.when.TOML(),
	)
}

// platformNames joins the names of platforms with commas.
func platformNames(platforms []platform.Platform) string {
	names := make([]string, len(platforms))
	for i, p := range platforms {
		names[i] = p.String()
	}

	return strings.Join(names, ", ")
}

// reportUnsandboxed warns that a build's commands ran without the sandbox.
func reportUnsandboxed(w io.Writer, got installed) {
	if got.unsandboxed != "" {
		warn(
			w, "%s was built without the sandbox, because %s\n"+
				"its build commands could use the network and read your files",
			got.lock.Name, got.unsandboxed,
		)
	}
}

// unknownNotes warns of each key of m that this oku does not know and left
// out. A manifest for a newer oku still installs, and a misspelt key, such as
// match or sha256, shows.
func unknownNotes(m *manifest.Manifest) []string {
	notes := make([]string, 0, len(m.Unknown))
	for _, key := range m.Unknown {
		notes = append(notes, fmt.Sprintf(
			"%s: %s in the manifest, which this oku left out. "+
				"It is a typo, or the manifest is for a newer oku", m.Package.Name, key,
		))
	}

	return notes
}

// reportNotes prints the warnings about the manifests of a package and its
// deps.
func reportNotes(w io.Writer, got installed) {
	for _, note := range got.notes {
		warn(w, "%s", note)
	}
}

// reportCache says which packages came from a cache and which entries oku ignored.
func reportCache(w io.Writer, got installed) {
	for _, note := range got.cacheNotes {
		warn(w, "%s", note)
	}

	for _, name := range got.substituted {
		fmt.Fprintf(w, "%s came from a cache, nothing was built\n", name)
	}
}

// reportInferred says that oku just inferred a manifest, and prints the
// manifest itself when verbose.
func reportInferred(w io.Writer, got installed, verbose bool) {
	if got.inferred == "" {
		return
	}

	why, _ := inferredWhy(got)

	if verbose {
		fmt.Fprintf(w, "%s %s:\n\n%s\n", got.lock.Ref, why, got.inferred)
	} else {
		warn(w, "%s %s, --verbose prints it", got.lock.Ref, why)
	}

	reportNodeRuntime(w, got)
	reportFound(w, got)
}

// reportFound names the programs beside an inferred package's own that its
// manifest leaves out, and the command that adds them.
func reportFound(w io.Writer, got installed) {
	if len(got.found) > 0 {
		warn(w, "%s also holds %s, which oku left out\nadd them with: %s",
			got.lock.Name, strings.Join(got.found, ", "), addBins(got.lock.Ref, got.bins, got.found))
	}
}

// addBins is the oku add command that exposes bins and found.
func addBins(ref string, bins, found []string) string {
	cmd := "oku add " + ref
	for _, bin := range append(slices.Clone(bins), found...) {
		cmd += " --bin " + bin
	}

	return cmd
}

// inferredWhy says where oku took an inferred manifest from, for one package
// and for several.
func inferredWhy(got installed) (one, many string) {
	switch {
	case strings.HasPrefix(got.lock.Ref, "npm:"):
		return "is an npm package, so oku inferred a manifest from the registry",
			"are npm packages, so oku inferred their manifests from the registry"
	case strings.HasPrefix(got.lock.Ref, "cask:"), strings.HasPrefix(got.lock.Ref, "scoop:"),
		strings.HasPrefix(got.lock.Ref, "aqua:"), strings.HasPrefix(got.lock.Ref, "winget:"):
		return "is a recipe of another package manager, so oku translated it into a manifest",
			"are recipes of other package managers, so oku translated each into a manifest"
	case strings.HasPrefix(got.lock.Ref, "http"):
		return "is a download and no manifest, so oku inferred one from it",
			"are downloads and no manifests, so oku inferred one from each"
	}

	return "has no manifest, so oku inferred one from its newest release",
		"have no manifest, so oku inferred one for each from its newest release"
}

// reportInferredTogether is reportInferred for the packages of one sync on a
// terminal: one note for each source of manifests, which names the packages.
func reportInferredTogether(w io.Writer, all []installed) {
	var (
		order  []string
		groups = map[string][]installed{}
	)

	for _, got := range all {
		if got.inferred == "" {
			continue
		}

		one, _ := inferredWhy(got)
		if _, ok := groups[one]; !ok {
			order = append(order, one)
		}

		groups[one] = append(groups[one], got)
	}

	for _, one := range order {
		group := groups[one]
		if len(group) == 1 {
			reportInferred(w, group[0], false)

			continue
		}

		names := make([]string, len(group))
		for i, got := range group {
			names[i] = got.lock.Name
		}

		_, many := inferredWhy(group[0])
		warn(w, "%d packages %s: %s, --verbose prints them", len(group), many, strings.Join(names, ", "))

		for _, got := range group {
			reportNodeRuntime(w, got)
			reportFound(w, got)
		}
	}
}

// reportNodeRuntime warns that an npm package runs the node on PATH.
func reportNodeRuntime(w io.Writer, got installed) {
	if strings.HasPrefix(got.lock.Ref, "npm:") && !strings.Contains(got.inferred, "[runtime]") {
		warn(w, "its programs run the node on PATH. To pin one, %s",
			runtimeHint("node", "node", "config.toml"))
	}
}

// ageKnowable reports whether the minimum release age applies to a release of
// v. A fixed version is not picked, and a moving tag and a branch are new by
// design.
func ageKnowable(v manifest.Version) bool {
	return v.From != "" && v.Tag == "" && v.From != manifest.FromGitBranch
}

// reportAge warns that oku could not check the release time of a version it
// picked, or that it kept the locked version since it did not take the new one
// or its build was not approved.
func reportAge(w io.Writer, got installed) {
	if got.notApproved != "" {
		warn(w, "%s stays at %s: %s", got.lock.Name, got.lock.Version, got.notApproved)
	}

	if got.notTaken != "" {
		warn(w, "%s stays at %s: %s was not taken, since its source gives no release time",
			got.lock.Name, got.lock.Version, got.notTaken)
	}

	if got.malwareUnchecked != "" {
		warn(w, "%s %s, so oku could not check whether OSV lists it as malicious",
			got.lock.Name, got.malwareUnchecked)
	}

	for _, version := range got.ageUnknown {
		warn(w, "%s %s: its source gives no release time, so the minimum release age did not check it",
			got.lock.Name, version)
	}
}

// reportFirstUse tells the user that oku trusted a download unverified.
func (e env) reportFirstUse(w io.Writer, got installed) {
	if len(got.firstUseOthers) > 0 {
		warn(
			w,
			"%s publishes no checksum for %s, so oku trusted those downloads and pinned them in %s",
			got.lock.Name,
			strings.Join(got.firstUseOthers, ", "),
			e.lockPath(),
		)
	}

	if !got.firstUse {
		return
	}

	// A terminal gets the start of the checksum, which is enough to compare.
	sum := got.lock.Platforms[platform.Host().String()].SHA256
	if ui.For(w).On() && len(sum) > 12 {
		sum = sum[:12]
	}

	warn(
		w,
		"%s publishes no checksum, so oku trusted this download and pinned sha256 %s in %s",
		got.lock.Name, sum, e.lockPath(),
	)
}

// tagFor returns the tag to lock. A tag equal to the version is left out.
func tagFor(m *manifest.Manifest, platforms map[string]lock.Platform) string {
	if at, ok := summaryPlatform(m, platforms); ok {
		return at.Tag
	}

	if m.Tag == m.Version.Value {
		return ""
	}

	return m.Tag
}

// depSet is what installing a package's deps produced.
type depSet struct {
	prefixes []store.Dep
	locks    []lock.Package
	closure  []string
	// runtimes holds, for each dep in the order of prefixes, the dep and the
	// store paths it needs at run time.
	runtimes [][]string
	// substituted, cacheNotes and notes collect what the deps report, see
	// installed.
	substituted []string
	cacheNotes  []string
	notes       []string
	host        []host.Requirement
}

// installDeps installs the deps of the package in parent, each through the same
// pipeline, so a dep may be an artifact or a build and may have deps of its own.
// at is where the parent's manifest was read. A relative dep of a manifest in a
// repo or at a URL is the file beside it there, read at the same commit.
func (e env) installDeps(
	ctx context.Context,
	opts Options,
	parent request,
	at ref.Fetched,
	wanted []manifest.Dep,
) (depSet, error) {
	var set depSet

	base := ""

	switch parent.ref.Kind {
	case ref.File:
		base = filepath.Dir(parent.ref.Location)
	case ref.NPM, ref.PyPI, ref.Go, ref.Cargo:
		// These infer a manifest that names its runtime relative to the list.
		base = e.listDir()
	}

	remote := parent.ref.Kind == ref.Forge || parent.ref.Kind == ref.Git ||
		parent.ref.Kind == ref.HTTP

	for _, dep := range wanted {
		beside := remote && ref.IsRelative(dep.Ref)

		var (
			r   ref.Ref
			err error
		)

		if beside {
			r, err = ref.Beside(parent.ref, at, dep.Ref)
		} else {
			r, err = ref.ParseIn(base, dep.Ref)
		}

		if err != nil {
			return set, fmt.Errorf("dep %s: %w", dep.Ref, err)
		}

		if base == "" && r.Kind == ref.File {
			return set, fmt.Errorf(
				"dep %s: a remote manifest cannot depend on a local path",
				dep.Ref,
			)
		}

		// A dep is for the platforms its when matches. This machine installs it
		// only when it is one of them, and the others pin it.
		onHost := !parent.lockOnly && dep.When.Matches(platform.Host())
		platforms := slices.DeleteFunc(slices.Clone(parent.platforms), func(p platform.Platform) bool {
			return !dep.When.Matches(p)
		})

		keys := make([]string, 0, len(platforms)+1)
		if onHost {
			keys = append(keys, platform.Host().String())
		}

		for _, p := range platforms {
			keys = append(keys, p.String())
		}

		// Nothing here resolves the dep. The entry that a machine of its platforms
		// pinned stays in the lock, as a package's entries for other platforms do.
		if !onHost && len(platforms) == 0 {
			var theirs []string
			for _, p := range dep.When.Of() {
				theirs = append(theirs, p.String())
			}

			if kept := parent.previous.FindDepFor(r.String(), theirs); kept.Ref != "" &&
				slices.ContainsFunc(theirs, func(key string) bool { return kept.Platforms[key] != (lock.Platform{}) }) {
				set.locks = append(set.locks, kept)
			}

			continue
		}

		stack := append(slices.Clone(parent.stack), parent.ref.String())
		if slices.Contains(stack, r.String()) {
			return set, fmt.Errorf(
				"dependency cycle: %s",
				strings.Join(append(stack, r.String()), " -> "),
			)
		}

		previous := parent.previous.FindDepFor(r.String(), keys)
		keep := parent.keepVersion && previous.Ref != ""

		commit, wantManifest := "", ""

		switch {
		case keep:
			commit, wantManifest = previous.Commit, previous.ManifestSHA256
		case beside:
			commit = at.Commit
		}

		// Each package pins its own deps, so install reuses a dep only when the
		// ref, the constraint and the lock entry all match.
		key := fmt.Sprintf(
			"%s %s %v %v %v %v %v", r, dep.Version, keep, parent.acceptDigest, previous,
			platforms, !onHost,
		)

		got, err := parent.deps.do(parent.root, key, func() (installed, error) {
			return e.install(ctx, opts, request{
				ref:             r,
				commit:          commit,
				previous:        previous,
				wantManifest:    wantManifest,
				acceptDigest:    parent.acceptDigest,
				acceptKey:       parent.acceptKey,
				acceptWeaker:    parent.acceptWeaker,
				releaseAge:      parent.releaseAge,
				keepVersion:     keep,
				platforms:       platforms,
				strictPlatforms: parent.strictPlatforms,
				lockOnly:        !onHost,
				approve:         parent.approve,
				checkAge:        parent.checkAge,
				checkTrust:      parent.checkTrust,
				log:             parent.log,
				constraint:      dep.Version,
				stack:           stack,
				root:            parent.root,
				deps:            parent.deps,
			})
		})
		if err != nil {
			return set, fmt.Errorf("dep %s: %w", r, err)
		}

		set.locks = append(set.locks, got.lock)

		// A dep that is only pinned is not on this machine.
		if !onHost {
			continue
		}

		set.prefixes = append(
			set.prefixes,
			store.Dep{Name: got.lock.Name, Prefix: got.profile.StorePath},
		)
		set.substituted = append(set.substituted, got.substituted...)
		set.cacheNotes = append(set.cacheNotes, got.cacheNotes...)
		set.notes = append(set.notes, got.notes...)
		set.host = append(set.host, got.host...)

		for _, path := range got.closure {
			if !slices.Contains(set.closure, path) {
				set.closure = append(set.closure, path)
			}
		}

		var runtime []string

		for _, path := range got.closure {
			if !slices.Contains(got.profile.BuildOnly, path) {
				runtime = append(runtime, path)
			}
		}

		set.runtimes = append(set.runtimes, runtime)
	}

	return set, nil
}

// buildOnly returns the paths of set.closure that no dep from the index first
// on needs at run time. The deps before first are build deps.
func (set depSet) buildOnly(first int) []string {
	var runtime []string
	for _, paths := range set.runtimes[first:] {
		runtime = append(runtime, paths...)
	}

	var only []string

	for _, path := range set.closure {
		if !slices.Contains(runtime, path) {
			only = append(only, path)
		}
	}

	return only
}

// within reports whether path is dir or below it, after both follow their
// links. A path that does not exist yet follows the links of its folder.
func within(dir, path string) bool {
	resolve := func(p string) string {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			return real
		}

		if real, err := filepath.EvalSymlinks(filepath.Dir(p)); err == nil {
			return filepath.Join(real, filepath.Base(p))
		}

		return filepath.Clean(p)
	}

	rel, err := filepath.Rel(resolve(dir), resolve(path))

	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

// gitPath returns the folder that a local source.git value names. A relative
// one starts from the folder of the manifest at manifestPath. A home path
// stays as written, so it is in no project.
func gitPath(git, manifestPath string) string {
	git = strings.TrimSpace(git)

	if u, err := url.Parse(git); err == nil && strings.EqualFold(u.Scheme, "file") {
		if path, err := store.LocalPath(u, runtime.GOOS); err == nil {
			return path
		}
	}

	if filepath.IsAbs(git) || strings.HasPrefix(git, "~") {
		return git
	}

	return filepath.Join(filepath.Dir(manifestPath), git)
}

// localGit reports whether the git source url names a repo on this machine: a
// file: URL, an absolute, relative or home path, or a Windows drive. A remote
// one has a scheme such as https:// or ssh://, or is host:path as scp writes it.
func localGit(url string) bool {
	url = strings.TrimSpace(url)

	switch {
	case url == "":
		return false
	case strings.HasPrefix(strings.ToLower(url), "file:"), strings.HasPrefix(url, "/"),
		strings.HasPrefix(url, "."), strings.HasPrefix(url, "~"), strings.HasPrefix(url, `\`):
		return true
	case len(url) > 2 && url[1] == ':' && (url[2] == '\\' || url[2] == '/'):
		return true
	}

	return !strings.Contains(url, ":")
}

// localURLs fails when a manifest from elsewhere names a file:// URL or a URL
// of this machine. A file:// URL reads a file of this machine, such as a key
// under ~/.ssh, into the store or into a build. A URL of this machine reaches
// its local services, and a version a page source reads from one can carry
// their answer to another host. A manifest from a file or a git repo on this
// machine may name both, and one served from this machine may name its URLs.
// A manifest file in project, which came with the project, may name files and
// a local repo of the project only.
func localURLs(r ref.Ref, m *manifest.Manifest, project string) error {
	inProject := r.Kind == ref.File && project != "" && within(project, r.Location)
	if !inProject && (r.Kind == ref.File || r.Kind == ref.Git && strings.HasPrefix(r.Location, "file://")) {
		return nil
	}

	served := inProject
	if u, err := url.Parse(r.Location); err == nil && r.Kind == ref.HTTP {
		served = netpolicy.Local(u.Hostname())
	}

	var urls []string

	switch m.Version.From {
	case manifest.FromPage, manifest.FromRedirect, manifest.FromSparkle:
		urls = append(urls, m.Version.Repo)
	}

	for _, a := range m.Artifacts {
		urls = append(urls, a.URL, a.SHA256URL, a.SigstoreBundle, a.SHA256URLBundle, a.SigstoreSignature,
			a.SigstoreCertificate, a.SHA256URLSignature, a.SHA256URLCertificate, a.Provenance)
	}

	if m.Build != nil {
		urls = append(urls, m.Build.Source.URL, m.Build.Source.SHA256URL)

		// oku clones the source outside the sandbox, so a local repo, such as a
		// password store, would reach the build.
		if git := m.Build.Source.Git; localGit(git) && (!inProject || !within(project, gitPath(git, r.Location))) {
			if inProject {
				return fmt.Errorf("%s clones %s, and a manifest in a project may clone only a repo in the project", r, git)
			}

			return fmt.Errorf("%s clones %s, and only a manifest on this machine may name a local repo", r, git)
		}

		for _, step := range m.Build.Steps {
			if step.Fetch != nil {
				urls = append(urls, step.Fetch.URL, step.Fetch.SHA256URL)
			}
		}
	}

	for _, u := range urls {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(u)), "file:") {
			if !inProject {
				return fmt.Errorf("%s names %s, and only a manifest on this machine may read a local file", r, u)
			}

			parsed, err := url.Parse(strings.TrimSpace(u))
			if err != nil {
				return fmt.Errorf("%s names %s: %w", r, u, err)
			}

			if path, err := store.LocalPath(parsed, runtime.GOOS); err != nil || !within(project, path) {
				return fmt.Errorf("%s names %s, and a manifest in a project may read only files of the project", r, u)
			}

			continue
		}

		if parsed, err := url.Parse(strings.TrimSpace(u)); err == nil && !served && netpolicy.Local(parsed.Hostname()) {
			return fmt.Errorf("%s names %s, and only a manifest on this machine may name a URL of this machine", r, u)
		}
	}

	return nil
}

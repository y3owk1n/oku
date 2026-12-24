package cli

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/y3owk1n/oku/internal/infer"
	"github.com/y3owk1n/oku/internal/install"
	"github.com/y3owk1n/oku/internal/lock"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/platform"
	"github.com/y3owk1n/oku/internal/ref"
	"github.com/y3owk1n/oku/internal/store"
	"github.com/y3owk1n/oku/internal/ui"
)

// planFlags are the flags of add that change what a plan finds.
type planFlags struct {
	manifest   bool
	fromSource bool
	asset      string
	bins       []string
	verbose    bool
	acceptKey  bool
	// acceptWeaker plans a download that oku checks more weakly than oku.lock
	// did, as add --accept-weaker-check installs it.
	acceptWeaker bool
	when         platform.When
}

// planned is what add would do for one ref. oku finds it without installing
// the package or changing the machine.
type planned struct {
	Ref         string `json:"ref"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
	Homepage    string `json:"homepage,omitempty"`
	License     string `json:"license,omitempty"`
	// Manifest is the file oku read, and empty for a manifest oku inferred.
	Manifest    string   `json:"manifest,omitempty"`
	Commit      string   `json:"commit,omitempty"`
	Inferred    bool     `json:"inferred"`
	Asset       string   `json:"asset,omitempty"`
	OtherAssets []string `json:"other_assets"`
	// OtherPrograms are the programs beside an inferred package's own that its
	// manifest leaves out.
	OtherPrograms []string `json:"other_programs"`
	// Install is "download", "build", or "pin" for a package that has nothing
	// for this machine and goes in oku.lock only.
	Install  string `json:"install"`
	Platform string `json:"platform"`
	URL      string `json:"url,omitempty"`
	Verify   string `json:"verify,omitempty"`
	// Verified is what oku checks the download against, as oku.lock records it.
	Verified   string `json:"verified,omitempty"`
	SigningKey string `json:"signing_key,omitempty"`
	// SignerWorkflow is the GitHub Actions workflow whose Sigstore signature the
	// manifest asks for.
	SignerWorkflow string   `json:"signer_workflow,omitempty"`
	Commands       bool     `json:"commands"`
	Needs          []string `json:"needs"`
	Deps           []string `json:"deps"`
	BuildDeps      []string `json:"build_deps"`
	Programs       []string `json:"programs"`
	Apps           []string `json:"apps"`
	Fonts          []string `json:"fonts"`
	Services       []string `json:"services"`
	Env            []string `json:"env"`
	Platforms      []string `json:"platforms"`
	Installed      string   `json:"installed,omitempty"`
	List           string   `json:"list"`
	// Notes are warnings, such as a check that oku could not make.
	Notes []string `json:"notes"`
}

// runPlan prints, for each ref in args, what add would do, or with
// flags.manifest the manifest it would use. It changes nothing.
func runPlan(cmd *cobra.Command, opts Options, args []string, flags planFlags) error {
	var plans []planned

	for _, arg := range args {
		e, req, locked, err := addRequest(cmd, opts, arg, flags.when, flags.asset)
		if err != nil {
			return err
		}

		req.FromSource, req.Bins = flags.fromSource, flags.bins
		req.AcceptKey, req.AcceptWeaker, req.Verbose = flags.acceptKey, flags.acceptWeaker, flags.verbose

		if flags.manifest {
			// A manifest to keep serves every platform, not only the lock's.
			req.Platforms = slices.DeleteFunc(platform.All(), func(p platform.Platform) bool {
				return p == platform.Host()
			})

			fetched, _, err := e.ManifestData(cmd.Context(), opts.Options, req)
			if err != nil {
				return notFound(arg, err)
			}

			fmt.Fprint(cmd.OutOrStdout(), string(fetched.Data))

			// Only an install of the tree shows which of its packages have install
			// scripts, and --manifest installs nothing.
			if m, err := manifest.Parse(fetched.Data, req.Ref.String()); err == nil &&
				req.Ref.Kind == ref.NPM && store.CanCrossVendor(m.Build, platform.Host()) {
				warn(
					cmd.ErrOrStderr(),
					"this manifest names no install scripts, since oku finds them when npm installs the tree. `oku add %s` names them in scripts and asks first.",
					arg,
				)
			}

			continue
		}

		p, err := e.planAdd(cmd.Context(), opts, req, locked)
		if err != nil {
			return notFound(arg, err)
		}

		// A script can always iterate over a list, so none is null.
		for _, list := range []*[]string{
			&p.OtherAssets, &p.OtherPrograms, &p.Needs, &p.Deps, &p.BuildDeps, &p.Programs, &p.Apps,
			&p.Fonts, &p.Services, &p.Env, &p.Platforms, &p.Notes,
		} {
			if *list == nil {
				*list = []string{}
			}
		}

		plans = append(plans, p)

		for _, note := range p.Notes {
			warn(cmd.ErrOrStderr(), "%s", note)
		}
	}

	if flags.manifest {
		return nil
	}

	if wantJSON(cmd) {
		return printJSON(cmd, plans)
	}

	out := cmd.OutOrStdout()
	s := ui.For(out)

	for i, p := range plans {
		if i > 0 {
			fmt.Fprintln(out)
		}

		if err := s.KV(out, p.pairs(s)...); err != nil {
			return err
		}

		if len(p.OtherAssets) > 0 {
			hint(out, fmt.Sprintf("pick another asset with `oku add %s --asset %s`", p.Ref, p.OtherAssets[0]))
		}

		if len(p.OtherPrograms) > 0 {
			hint(out, fmt.Sprintf("add the other programs with `%s`", addBins(p.Ref, p.Programs, p.OtherPrograms)))
		}

		if p.Inferred {
			hint(out, fmt.Sprintf("`oku add %s --manifest` prints the inferred manifest", p.Ref))
		}
	}

	fmt.Fprintln(out, s.Dim("dry run: nothing was changed"))

	return nil
}

// planAdd finds what add would install for req. It reads the manifest, or infers
// one, picks the version and the download or build for this machine, and checks
// that the download is there. It downloads no package and runs no manifest
// command.
func (e env) planAdd(
	ctx context.Context,
	opts Options,
	req install.Request,
	locked *lock.Lock,
) (planned, error) {
	fetched, inferred, err := e.ManifestData(ctx, opts.Options, req)
	if err != nil {
		return planned{}, err
	}

	p, err := e.planFrom(ctx, opts, req, locked, fetched, inferred)

	// The error has the hints of add, because the user never saw the inferred
	// manifest.
	if err != nil && inferred.Text != "" {
		return planned{}, fmt.Errorf("%w\n%s", err, install.InferredHints(req, inferred))
	}

	return p, err
}

// planFrom is planAdd for the manifest in fetched.
func (e env) planFrom(
	ctx context.Context,
	opts Options,
	req install.Request,
	locked *lock.Lock,
	fetched ref.Fetched,
	inferred infer.Inferred,
) (planned, error) {
	m, err := manifest.Parse(fetched.Data, req.Ref.String())
	if err != nil {
		return planned{}, err
	}

	// add pins a package in oku.lock only, when nothing fits this machine but a
	// platform of the lock.
	host := platform.Host()

	fits, unsupported := install.SupportedTargets(m, req)
	if len(fits) == 0 {
		return planned{}, install.NoSupportError(m, unsupported)
	}

	if len(unsupported) > 0 {
		req.Platforms = slices.DeleteFunc(slices.Clone(req.Platforms), func(p platform.Platform) bool {
			return !m.Supports(p)
		})
		req.LockOnly = req.LockOnly || !m.Supports(host)
	}

	m, release, keep, _, err := e.PickRelease(ctx, opts.Options, req, fetched)
	if err != nil {
		return planned{}, err
	}

	// The plan stops where add would, at a version that OSV lists as malicious.
	malwareUnchecked, err := e.CheckMalware(ctx, opts.Options, req, release, keep)
	if err != nil {
		return planned{}, err
	}

	var notes []string
	if malwareUnchecked != "" {
		notes = append(notes, m.Package.Name+" "+malwareUnchecked)
	}

	if install.AgeUnknown(req, m, release, keep) {
		notes = append(notes, install.AgeUnknownNote(m.Package.Name, release.Version))
	}

	p := planned{
		Ref:            req.Ref.String(),
		Name:           m.Package.Name,
		Version:        m.Version.Value,
		Description:    m.Package.Description,
		Homepage:       m.Package.Homepage,
		License:        m.Package.License,
		Manifest:       fetched.Path,
		Commit:         fetched.Commit,
		Inferred:       inferred.Text != "",
		Asset:          inferred.Asset,
		OtherAssets:    inferred.Others,
		OtherPrograms:  inferred.Found,
		Platform:       host.String(),
		SigningKey:     m.Package.SigningKey,
		SignerWorkflow: m.Package.SignerWorkflow,
		Deps:           depNames(m.Runtime.Deps),
		List:           e.ListPath(),
		Notes:          notes,
	}

	for _, at := range platform.All() {
		if m.Supports(at) {
			p.Platforms = append(p.Platforms, at.String())
		}
	}

	if entry, ok := locked.Find(m.Package.Name); ok {
		p.Installed = entry.VersionOn(host.String())
	}

	for _, svc := range m.ServicesFor(host) {
		p.Services = append(p.Services, svc.Name)
	}

	p.Env = slices.Sorted(maps.Keys(m.Env))

	if req.LockOnly {
		p.Install = "pin"

		return p, nil
	}

	artifact, build, err := install.HostStrategy(m, req, host)
	if err != nil {
		return planned{}, err
	}

	previous := req.Previous.Platforms[host.String()]
	sameVersion := req.Previous.VersionOn(host.String()) == p.Version

	if build {
		p.Install = "build"
		p.BuildDeps = depNames(m.Build.Deps)
		p.Needs = m.Build.Needs
		p.Commands = len(m.Build.CommandSteps(host)) > 0

		// The same variables the build expands in its source.
		vars := map[string]string{
			"version": m.Version.Value, "tag": m.Tag, "os": host.OS, "arch": host.Arch, "libc": host.Libc,
		}
		src := m.Build.Source

		switch {
		case src.Git != "":
			tag, err := manifest.Expand(src.Tag, vars)
			if err != nil {
				return planned{}, err
			}

			p.URL = src.Git + " at " + tag
		case src.URL != "":
			if p.URL, err = manifest.Expand(src.URL, vars); err != nil {
				return planned{}, err
			}

			pinned := sameVersion && previous.Strategy == install.StrategyBuild && previous.SHA256 != "" &&
				!req.AcceptDigest

			p.Verified = install.SourceVerified(m, release, host, pinned, previous)
			if err := req.CheckVerified(host, p.Verified); err != nil {
				return planned{}, err
			}

			p.Verify = verifyText(p.Verified, src.SHA256URL, pinned, false)

			if err := e.Store().Reachable(ctx, p.URL); err != nil {
				return planned{}, fmt.Errorf("%s: %w", m.Package.Name, err)
			}
		}

		return p, nil
	}

	// add would fail on a file it fetches that is not there, so the plan fails
	// too.
	urls := []string{artifact.URL}
	if artifact.SHA256URL != "" {
		urls = append(urls, artifact.SHA256URL)
	}

	if m.Package.SigningKey != "" && !manifest.CosignKey(m.Package.SigningKey) {
		urls = append(urls, artifact.URL+".minisig")
	}

	for _, signature := range []string{
		artifact.SigstoreBundle, artifact.SHA256URLBundle, artifact.SigstoreSignature,
		artifact.SigstoreCertificate, artifact.SHA256URLSignature, artifact.SHA256URLCertificate,
		artifact.Provenance,
	} {
		if signature != "" {
			urls = append(urls, signature)
		}
	}

	auth := e.Fetcher(opts.Options).Hosts.AuthFor(m.Version.From, m.Version.Repo)
	for _, url := range urls {
		if err := e.Store().As(auth).Reachable(ctx, url); err != nil {
			return planned{}, err
		}
	}

	p.Install = "download"
	p.URL = artifact.URL
	p.Commands = artifact.Completions.Generate != ""
	p.Fonts = artifact.Font

	for _, app := range artifact.App {
		p.Apps = append(p.Apps, cmp.Or(app.Name, path.Base(app.Path)))
	}

	for _, bin := range artifact.Bin {
		p.Programs = append(p.Programs, filepath.Base(bin))
	}

	for _, w := range artifact.Wrap {
		p.Programs = append(p.Programs, w.Name)
	}

	// The same digest that install keeps from oku.lock.
	stated := artifact.SHA256 != "" || artifact.SHA256URL != "" || release.Digests[artifact.URL] != ""
	pinned := sameVersion && previous.URL == artifact.URL && previous.SHA256 != "" &&
		(!req.AcceptDigest || !stated)

	p.Verified = install.PinVerified(install.ArtifactVerified(m, artifact, release), pinned, previous)
	if err := req.CheckVerified(host, p.Verified); err != nil {
		return planned{}, err
	}

	registry := artifact.Integrity == "" && release.Digests[artifact.URL] == "" &&
		release.Integrity[artifact.URL] != ""
	p.Verify = verifyText(p.Verified, artifact.SHA256URL, pinned, registry)

	return p, nil
}

// verifyText says in words how oku checks a download, from the check verified.
// pinned reports that oku.lock holds its digest, and registry that the digest
// is the sha512 of a package registry.
func verifyText(verified, sha256URL string, pinned, registry bool) string {
	switch {
	case verified == lock.VerifiedSigstore:
		return "Sigstore signature by the manifest's signer workflow"
	case verified == lock.VerifiedMinisign:
		return "minisign signature by the manifest's signing key"
	case verified == lock.VerifiedManifest:
		return "digest from the manifest"
	case verified == lock.VerifiedChecksumFile:
		return "sha256 from " + sha256URL
	case verified == lock.VerifiedPublished && registry:
		return "sha512 the registry publishes"
	case verified == lock.VerifiedPublished:
		return "sha256 the release publishes"
	case pinned && verified == lock.VerifiedFirstUse:
		return "sha256 pinned in oku.lock, where oku trusted the first download"
	case pinned:
		return "sha256 pinned in oku.lock"
	default:
		return "none, so oku pins the sha256 of the first download in oku.lock"
	}
}

// depNames writes each dep as its ref and version constraint.
func depNames(deps []manifest.Dep) []string {
	names := make([]string, 0, len(deps))

	for _, d := range deps {
		names = append(names, strings.TrimSpace(d.Ref+" "+d.Version))
	}

	return names
}

// pairs are the rows of the plan on a terminal.
func (p planned) pairs(s ui.Style) [][2]string {
	install := map[string]string{
		"download": "download for " + p.Platform,
		"build":    "build from source on " + p.Platform,
		"pin":      "pin in oku.lock only, nothing fits " + p.Platform,
	}[p.Install]

	source := "url"
	if p.Install == "build" {
		source = "source"
	}

	commands := ""
	if p.Commands {
		commands = s.Warn("runs commands from the manifest after you approve them")
	}

	signed := ""

	switch {
	case p.SignerWorkflow != "":
		signed = "Sigstore, by the workflow " + p.SignerWorkflow
	case manifest.CosignKey(p.SigningKey):
		signed = "cosign key " + p.SigningKey
	case p.SigningKey != "":
		signed = "minisign key " + p.SigningKey
	}

	manifestRow := s.Home(p.Manifest)

	switch {
	case p.Inferred:
		manifestRow = "inferred by oku, because the ref has none"
	case p.Manifest == p.Ref:
		// A local file is its own manifest, which the ref row already names.
		manifestRow = ""
	}

	// A terminal gets the start of the commit, as in "oku info".
	commit := p.Commit
	if s.On() && len(commit) > 12 {
		commit = commit[:12]
	}

	installed := "no"
	if p.Installed != "" {
		installed = p.Name + " " + p.Installed
	}

	// Everything but oku's own words comes from the manifest or its source.
	c := ui.Line
	list := func(items []string) string { return c(strings.Join(items, ", ")) }

	return [][2]string{
		{"name", s.Bold(c(p.Name))},
		{"version", c(p.Version)},
		{"about", c(p.Description)},
		{"homepage", c(p.Homepage)},
		{"license", c(p.License)},
		{"ref", s.Home(c(p.Ref))},
		{"manifest", c(manifestRow)},
		{"commit", c(commit)},
		{"asset", c(p.Asset)},
		{"also fits", list(p.OtherAssets)},
		{"install", install},
		{source, c(p.URL)},
		{"verify", c(p.Verify)},
		{"signed", c(signed)},
		{"commands", commands},
		{"needs", list(p.Needs)},
		{"build deps", list(p.BuildDeps)},
		{"deps", list(p.Deps)},
		{"programs", list(p.Programs)},
		{"also holds", list(p.OtherPrograms)},
		{"apps", list(p.Apps)},
		{"fonts", list(p.Fonts)},
		{"services", list(p.Services)},
		{"env", list(p.Env)},
		{"platforms", list(p.Platforms)},
		{"installed", c(installed)},
		{"list", s.Home(c(p.List))},
	}
}

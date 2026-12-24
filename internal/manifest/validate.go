package manifest

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/y3owk1n/oku/internal/crates"
	"github.com/y3owk1n/oku/internal/goproxy"
	"github.com/y3owk1n/oku/internal/host"
	"github.com/y3owk1n/oku/internal/platform"
	"github.com/y3owk1n/oku/internal/pypi"
)

// validate fills in the fields that TOML leaves raw and returns everything that is
// wrong with the manifest.
func (m *Manifest) validate() error {
	errs := slices.Concat(m.checkPackage(), m.checkBuild())

	if len(m.OldApps) > 0 {
		errs = append(errs, errors.New(
			"[[app]] is gone, name the app in the artifact's app, as "+
				`app = [{ path = "bin/foo", name = "Foo" }]`,
		))
	}

	errs = append(errs, m.checkServices()...)

	for _, name := range slices.Sorted(maps.Keys(m.Env)) {
		if !envNameRe.MatchString(name) || ReservedEnv(name) {
			errs = append(errs, fmt.Errorf(
				"env.%s: a package may not set this variable, because it changes how other programs load or run",
				name,
			))
		}
	}

	deps, err := parseDeps(m.Runtime.RawDeps)
	if err != nil {
		errs = append(errs, fmt.Errorf("runtime.%w", err))
	}

	m.Runtime.Deps = deps

	if !nameRe.MatchString(m.Package.Name) {
		errs = append(errs, fmt.Errorf(
			"package.name %q must be lowercase letters, digits, '.', '_' or '-'",
			m.Package.Name,
		))
	}

	errs = append(errs, m.checkVersion()...)
	errs = append(errs, m.checkArtifacts()...)
	errs = append(errs, m.checkHost()...)

	return errors.Join(errs...)
}

// checkPackage returns what is wrong with the signer of [package].
func (m *Manifest) checkPackage() []error {
	var errs []error

	if text := m.Package.SigningKey; text != "" {
		if err := CheckSigningKey(text); err != nil {
			errs = append(errs, fmt.Errorf("package.signing_key %w", err))
		}
	}

	if w := m.Package.SignerWorkflow; w != "" {
		if err := CheckSignerWorkflow(w); err != nil {
			errs = append(errs, fmt.Errorf("package.signer_workflow %w", err))
		}
	}

	if m.Package.Attestations && m.Package.SignerWorkflow == "" {
		errs = append(errs, errors.New("package.attestations needs package.signer_workflow, which signs them"))
	}

	return errs
}

// checkBuild fills in the parsed fields of [build] and returns what is wrong with
// it.
func (m *Manifest) checkBuild() []error {
	if m.Build == nil {
		return nil
	}

	var errs []error

	for i, step := range m.Build.Steps {
		switch kinds := step.Kinds(); len(kinds) {
		case 0:
			errs = append(errs, fmt.Errorf(
				"build.step[%d]: needs one of run, install, patch, fetch, extract, copy, vendor",
				i,
			))
		case 1:
		default:
			errs = append(errs, fmt.Errorf(
				"build.step[%d]: has %s, a step takes exactly one",
				i,
				strings.Join(kinds, " and "),
			))
		}
	}

	for i := range m.Build.Steps {
		errs = append(errs, m.Build.Steps[i].check(i)...)
	}

	deps, err := parseDeps(m.Build.RawDeps)
	if err != nil {
		errs = append(errs, fmt.Errorf("build.%w", err))
	}

	m.Build.Deps = deps

	when, err := platform.ParseWhen(m.Build.RawWhen)
	if err != nil {
		errs = append(errs, fmt.Errorf("build.%w", err))
	}

	m.Build.When = when

	return errs
}

// check fills in the parsed fields of the build step at index i and returns what is
// wrong with it.
func (s *Step) check(i int) []error {
	var errs []error

	when, err := platform.ParseWhen(s.RawWhen)
	if err != nil {
		errs = append(errs, fmt.Errorf("build.step[%d].%w", i, err))
	}

	s.When = when

	if s.Install != nil {
		var err error

		s.Install.Bin, s.Install.Wrap, err = splitBin(s.Install.RawBin)
		if err != nil {
			errs = append(errs, fmt.Errorf("build.step[%d]: install.%w", i, err))
		}

		s.Install.Completions, err = parseCompletions(
			s.Install.RawCompletions,
			binNames(s.Install.Bin, s.Install.Wrap),
		)
		if err != nil {
			errs = append(errs, fmt.Errorf("build.step[%d]: install.%w", i, err))
		}

		if s.Install.App, err = splitApp(s.Install.RawApp); err != nil {
			errs = append(errs, fmt.Errorf("build.step[%d]: install.%w", i, err))
		}
	}

	return append(errs, s.checkVendored(i)...)
}

// checkVendored returns what is wrong with the package and the scripts of a vendor
// step.
func (s *Step) checkVendored(i int) []error {
	var errs []error

	switch {
	case s.Package != "" && s.Vendor != nil && *s.Vendor == "cargo":
		if !crates.ValidName(s.Package) {
			errs = append(errs, fmt.Errorf(
				`build.step[%d]: package must be a crate name such as "ripgrep"`, i,
			))
		}

		if len(s.Scripts) > 0 {
			errs = append(errs, fmt.Errorf(
				`build.step[%d]: scripts needs vendor = "npm" with package`, i,
			))
		}
	case s.Package != "" && s.Vendor != nil && *s.Vendor == "go":
		if !goproxy.ValidPath(s.Package) {
			errs = append(errs, fmt.Errorf(
				`build.step[%d]: package must be a module path such as "golang.org/x/tools/gopls"`, i,
			))
		}

		if len(s.Scripts) > 0 {
			errs = append(errs, fmt.Errorf(
				`build.step[%d]: scripts needs vendor = "npm" with package`, i,
			))
		}
	case s.Package == "" || s.Vendor != nil && *s.Vendor == "pip":
		if len(s.Scripts) > 0 {
			errs = append(errs, fmt.Errorf(
				`build.step[%d]: scripts needs vendor = "npm" with package`, i,
			))
		}

		if s.Package != "" && !pypi.ValidName(s.Package) {
			errs = append(errs, fmt.Errorf(
				`build.step[%d]: package must be a Python package name such as "black"`, i,
			))
		}
	case s.Vendor == nil || *s.Vendor != "npm":
		errs = append(errs, fmt.Errorf(
			`build.step[%d]: package needs vendor = "npm", "pip", "go" or "cargo"`, i,
		))
	case !npmNameRe.MatchString(s.Package):
		errs = append(errs, fmt.Errorf(
			`build.step[%d]: package must be an npm package name such as "@scope/name"`, i,
		))
	}

	for _, name := range s.Scripts {
		if !npmNameRe.MatchString(name) {
			errs = append(errs, fmt.Errorf(
				`build.step[%d]: scripts must name npm packages such as "@scope/name", not %q`,
				i,
				name,
			))
		}
	}

	return errs
}

// checkServices fills in the when of each service and returns what is wrong with
// the services.
func (m *Manifest) checkServices() []error {
	var errs []error

	for i := range m.Services {
		svc := &m.Services[i]

		when, err := platform.ParseWhen(svc.RawWhen)
		if err != nil {
			errs = append(errs, fmt.Errorf("service[%d].%w", i, err))
		}

		svc.When = when

		switch {
		case !nameRe.MatchString(svc.Name):
			errs = append(errs, fmt.Errorf(
				"service[%d]: name %q must be lowercase letters, digits, '.', '_' or '-'",
				i,
				svc.Name,
			))
		case svc.Command == "":
			errs = append(errs, fmt.Errorf("service[%d]: command is required", i))
		case svc.Restart != "" && svc.Restart != "never" && svc.Restart != "on-failure" &&
			svc.Restart != "always":
			errs = append(errs, fmt.Errorf(
				"service[%d]: restart %q must be never, on-failure or always", i, svc.Restart,
			))
		case svc.Schedule != nil && svc.Restart != "" && svc.Restart != "never":
			errs = append(errs, fmt.Errorf(
				"service[%d]: a service with a schedule runs and ends, so it takes no restart", i,
			))
		case svc.Schedule != nil && svc.Interactive:
			errs = append(errs, fmt.Errorf(
				"service[%d]: a service with a schedule runs with no one waiting on it, so it takes no interactive", i,
			))
		case svc.Schedule != nil:
			if err := svc.Schedule.Parse(); err != nil {
				errs = append(errs, fmt.Errorf("service[%d]: %w", i, err))
			}
		}
	}

	return errs
}

// checkVersion returns what is wrong with [version].
func (m *Manifest) checkVersion() []error {
	var errs []error

	switch {
	case m.PerArtifact():
		errs = append(errs, perArtifactErrors(m)...)
	case m.Version.From == "" && m.Version.Value == "":
		errs = append(errs, errors.New("set version.value or version.from"))
	case m.Version.From != "" && m.Version.Value != "":
		errs = append(errs, errors.New("set version.value or version.from, not both"))
	case CheckVersion(m.Version.Value) != nil:
		errs = append(errs, fmt.Errorf("version.value: %w", CheckVersion(m.Version.Value)))
	case m.Version.From == FromGitHubReleases && !repoRe.MatchString(m.Version.Repo):
		errs = append(
			errs,
			errors.New(
				`version.repo must be "owner/repo" or "host/owner/repo" for github-releases`,
			),
		)
	case m.Version.From == FromGiteaReleases && !giteaRepoRe.MatchString(m.Version.Repo):
		errs = append(errs, errors.New(`version.repo must be "host/owner/repo" for gitea-releases`))
	case m.Version.From == FromGitLabReleases && !gitlabRepoRe.MatchString(m.Version.Repo):
		errs = append(
			errs,
			errors.New(
				`version.repo must be "group/project" or "host/group/project" for gitlab-releases`,
			),
		)
	case m.Version.From == FromNPM && !npmNameRe.MatchString(m.Version.Repo):
		errs = append(
			errs, errors.New(`version.repo must be a package name such as "@scope/name" for npm`),
		)
	case m.Version.From == FromNPM && m.Version.StripPrefix != "":
		errs = append(
			errs,
			errors.New("version.strip_prefix does not apply to npm, which has no tags"),
		)
	case m.Version.From == FromPyPI && !pypi.ValidName(m.Version.Repo):
		errs = append(errs, errors.New(`version.repo must be a package name such as "black" for pypi`))
	case m.Version.From == FromGo && !goproxy.ValidPath(m.Version.Repo):
		errs = append(errs, errors.New(
			`version.repo must be a module path such as "golang.org/x/tools/gopls" for go`,
		))
	case m.Version.From == FromCrates && !crates.ValidName(m.Version.Repo):
		errs = append(errs, errors.New(`version.repo must be a crate name such as "ripgrep" for crates`))
	case (m.Version.From == FromPyPI || m.Version.From == FromGo || m.Version.From == FromCrates) &&
		m.Version.StripPrefix != "":
		errs = append(
			errs,
			errors.New("version.strip_prefix does not apply to pypi, go or crates, which list versions"),
		)
	case m.Version.From == FromGitTags && m.Version.Repo == "":
		errs = append(errs, errors.New("version.repo must be a git URL for git-tags"))
	case m.Version.From == FromGitBranch && (m.Version.Repo == "" || m.Version.Branch == ""):
		errs = append(errs, errors.New(
			"version.repo must be a git URL and version.branch a branch for git-branch",
		))
	case m.Version.From == FromGitBranch && m.Version.StripPrefix != "":
		errs = append(errs, errors.New(
			"version.strip_prefix does not apply to git-branch, which reads no tags",
		))
	case m.Version.From == FromRedirect || m.Version.From == FromPage || m.Version.From == FromSparkle:
		errs = append(errs, scrapeErrors(m.Version, "version")...)
	case m.Version.From != "" && !slices.Contains(
		[]string{
			FromGitHubReleases, FromGiteaReleases, FromGitLabReleases, FromGitTags,
			FromGitBranch, FromNPM, FromPyPI, FromGo, FromCrates, FromRedirect, FromPage,
			FromSparkle,
		},
		m.Version.From,
	):
		errs = append(errs, fmt.Errorf(
			"version.from %q must be %q, %q, %q, %q, %q, %q, %q, %q, %q, %q, %q or %q", m.Version.From,
			FromGitHubReleases, FromGiteaReleases, FromGitLabReleases, FromGitTags,
			FromGitBranch, FromNPM, FromPyPI, FromGo, FromCrates, FromRedirect, FromPage, FromSparkle,
		))
	}

	errs = append(errs, readErrors(m.Version, "version")...)

	if m.Version.Branch != "" && m.Version.From != FromGitBranch {
		errs = append(errs, errors.New(`version.branch needs version.from = "git-branch"`))
	}

	switch {
	case m.Version.Tag == "":
	case !slices.Contains(
		[]string{FromGitHubReleases, FromGiteaReleases, FromGitLabReleases}, m.Version.From,
	):
		errs = append(errs, errors.New(
			`version.tag needs version.from = "github-releases", "gitea-releases" or "gitlab-releases"`,
		))
	case m.Version.StripPrefix != "":
		errs = append(errs, errors.New("set version.tag or version.strip_prefix, not both"))
	}

	switch {
	case !m.Version.Latest:
	case !slices.Contains(
		[]string{FromGitHubReleases, FromGiteaReleases, FromGitLabReleases}, m.Version.From,
	):
		errs = append(errs, errors.New(
			`version.latest needs version.from = "github-releases", "gitea-releases" or "gitlab-releases"`,
		))
	case m.Version.Tag != "":
		errs = append(errs, errors.New("set version.tag or version.latest, not both"))
	}

	return errs
}

// checkArtifacts fills in the programs of each artifact and returns what is wrong
// with the artifacts.
func (m *Manifest) checkArtifacts() []error {
	var errs []error

	for i := range m.Artifacts {
		if err := m.Artifacts[i].splitBin(); err != nil {
			errs = append(errs, fmt.Errorf("artifact[%d]: %w", i, err))
		}
	}

	for i := range m.Artifacts {
		errs = append(errs, m.checkArtifact(i)...)
	}

	return errs
}

// checkArtifact returns what is wrong with the artifact at index i.
func (m *Manifest) checkArtifact(i int) []error {
	var errs []error

	a := m.Artifacts[i]

	if a.URL == "" {
		errs = append(errs, fmt.Errorf("artifact[%d]: url is required", i))
	}

	if a.SHA256 != "" && !sha256Re.MatchString(a.SHA256) {
		errs = append(errs, fmt.Errorf(
			"artifact[%d]: sha256 must be 64 lowercase hex characters",
			i,
		))
	}

	if a.Integrity != "" && !integrityRe.MatchString(a.Integrity) {
		errs = append(errs, fmt.Errorf(
			`artifact[%d]: integrity must be "sha512-" and 88 base64 characters`, i,
		))
	}

	if a.SHA256 != "" && a.SHA256URL != "" {
		errs = append(errs, fmt.Errorf("artifact[%d]: set sha256 or sha256_url, not both", i))
	}

	keyed := CosignKey(m.Package.SigningKey)

	if a.Sigstore() && m.Package.SignerWorkflow == "" && !keyed {
		errs = append(errs, fmt.Errorf(
			"artifact[%d]: a Sigstore signature needs package.signer_workflow or a cosign "+
				"package.signing_key, which signs it", i,
		))
	}

	if (a.SHA256URLBundle != "" || a.SHA256URLSignature != "") && a.SHA256URL == "" {
		errs = append(errs, fmt.Errorf("artifact[%d]: a signature of sha256_url needs sha256_url", i))
	}

	if a.Provenance != "" && (m.Version.From != FromGitHubReleases || strings.Count(m.Version.Repo, "/") != 1) {
		errs = append(errs, fmt.Errorf(
			"artifact[%d]: provenance names the repo of the releases, so it needs version.from = %q with owner/repo",
			i, FromGitHubReleases,
		))
	}

	switch {
	case keyed && (a.SigstoreCertificate != "" || a.SHA256URLCertificate != ""):
		errs = append(errs, fmt.Errorf(
			"artifact[%d]: a signature by the cosign package.signing_key has no certificate", i,
		))
	case !keyed && ((a.SigstoreSignature == "") != (a.SigstoreCertificate == "") ||
		(a.SHA256URLSignature == "") != (a.SHA256URLCertificate == "")):
		errs = append(errs, fmt.Errorf("artifact[%d]: a cosign signature needs its certificate", i))
	}

	exposes := len(a.Bin)+len(a.Wrap)+len(a.Man)+len(a.App)+len(a.Font)+
		len(a.Lib)+len(a.Include)+len(a.Share) > 0 || !a.Completions.Empty()

	switch {
	case !exposes && !a.Data:
		errs = append(errs, fmt.Errorf(
			"artifact[%d]: set at least one of bin, lib, include, share, man, completions, app "+
				"or font, or data = true for a package that only holds files",
			i,
		))
	case exposes && a.Data:
		errs = append(errs, fmt.Errorf(
			"artifact[%d]: data = true says the package exposes nothing, so remove data or the outputs",
			i,
		))
	}

	if a.Strip < 0 {
		errs = append(errs, fmt.Errorf("artifact[%d]: strip must not be negative", i))
	}

	if err := a.Match.Check(); err != nil {
		errs = append(errs, fmt.Errorf("artifact[%d].match: %w", i, err))
	}

	if a.Match.Host != "" {
		errs = append(errs, fmt.Errorf("artifact[%d].match.host names one machine, so it belongs in oku.toml", i))
	}

	return errs
}

// checkHost fills in the requirements of [host] and returns what is wrong with them.
func (m *Manifest) checkHost() []error {
	var errs []error

	m.Host = nil

	for _, name := range slices.Sorted(maps.Keys(m.RawHost)) {
		r, err := host.Parse(name, m.RawHost[name], platform.ParseWhen)
		if err != nil {
			errs = append(errs, err)

			continue
		}

		r.Package = m.Package.Name
		m.Host = append(m.Host, r)
	}

	return errs
}

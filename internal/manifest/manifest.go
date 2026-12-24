// Package manifest reads and validates package manifests.
package manifest

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"aead.dev/minisign"

	"github.com/pelletier/go-toml/v2"

	"github.com/y3owk1n/oku/internal/host"
	"github.com/y3owk1n/oku/internal/platform"
)

// Manifest is one TOML file describing one package.
type Manifest struct {
	Package   Package    `toml:"package"`
	Version   Version    `toml:"version"`
	Artifacts []Artifact `toml:"artifact"`
	Build     *Build     `toml:"build"`
	Runtime   Runtime    `toml:"runtime"`
	// OldApps is a top-level [[app]], which an artifact's app replaced. Parse
	// refuses it.
	OldApps []any `toml:"app"`
	// Services holds long-running programs the OS's service manager can run.
	Services []Service `toml:"service"`
	// Env holds variables the shell hook exports while the package is installed.
	// Values expand {{prefix}} and {{version}}.
	Env map[string]string `toml:"env"`
	// RawHost is [host] as TOML gives it, and Host the requirements Parse reads
	// from it: what the machine needs that oku does not install.
	RawHost map[string]any     `toml:"host"`
	Host    []host.Requirement `toml:"-"`

	// SHA256 is the hex digest of the manifest data. The store hash includes it.
	SHA256 string `toml:"-"`
	// Unknown names each key of the data, with its line, that this oku does not
	// know and left out.
	Unknown []string `toml:"-"`
	// Tag is the upstream tag of the chosen version. {{tag}} expands to it.
	Tag string `toml:"-"`
	// TagCommit is the commit a moving tag pointed at when the version was
	// chosen.
	TagCommit string `toml:"-"`
	// Versions holds the version of each platform, keyed by
	// platform.Platform.String(), for artifacts that find their own version.
	Versions map[string]string `toml:"-"`
	// Tags holds the upstream tag of each platform's version when it differs
	// from the version, keyed like Versions.
	Tags map[string]string `toml:"-"`
}

type Package struct {
	Name        string `toml:"name"`
	Description string `toml:"description"`
	Homepage    string `toml:"homepage"`
	License     string `toml:"license"`
	// Relocatable declares that the built files contain no store path, so the
	// result works under any store root.
	Relocatable bool `toml:"relocatable"`
	// SigningKey is the developer's public key. A minisign key signs every
	// artifact, whose signature is at its URL with ".minisig" appended. A cosign
	// key, the base64 between the lines of its PEM, signs the Sigstore
	// signatures that the artifacts name.
	SigningKey string `toml:"signing_key"`
	// SignerWorkflow is the GitHub Actions workflow whose Sigstore certificate
	// signs the releases, as owner/repo/.github/workflows/<file>.
	SignerWorkflow string `toml:"signer_workflow"`
	// Attestations makes oku check each artifact against the GitHub artifact
	// attestations that SignerWorkflow made for it.
	Attestations bool `toml:"attestations"`
}

// Version is either fixed by Value or discovered from From.
type Version struct {
	Value string `toml:"value"`
	// From is FromGitHubReleases, FromGiteaReleases, FromGitLabReleases,
	// FromGitTags, FromGitBranch, FromNPM, FromPyPI, FromGo, FromCrates,
	// FromRedirect or FromPage.
	From string `toml:"from"`
	// Repo is "owner/repo" or "host/owner/repo" for GitHub releases,
	// "host/owner/repo" for Gitea releases, and a git URL for git tags.
	Repo string `toml:"repo"`
	// StripPrefix is cut off a tag to get the version, such as "v". A tag
	// without it is ignored.
	StripPrefix string `toml:"strip_prefix"`
	// Tag names one tag that upstream moves, such as "nightly". oku follows that
	// release instead of listing releases.
	Tag string `toml:"tag"`
	// Latest makes the release that the forge marks as latest the newest, so oku
	// passes over a higher version of an older stream.
	Latest bool `toml:"latest"`
	// Branch names the branch that FromGitBranch follows, such as "main".
	Branch string `toml:"branch"`
	// Regex finds the version for FromRedirect and FromPage. Its groups, joined
	// with Join, are the version.
	Regex string `toml:"regex"`
	// Join is what joins the groups of Regex, "." when it is empty. A "+" keeps
	// the parts apart for {{version_part1}} and the like. With FromSparkle it
	// joins the short version and the build.
	Join string `toml:"join"`
	// JSON holds paths into the JSON that FromPage reads, such as
	// "releases.0.version". Their values, one per line, are the text Regex reads,
	// or without Regex the parts of the version. A "*" goes through a list, and
	// the newest version found wins.
	JSON []string `toml:"json"`
}

// UnmarshalText refuses a version given as a string, which TOML would
// otherwise report as a type mismatch deep in the decoder.
func (v *Version) UnmarshalText([]byte) error {
	return errors.New(
		`version must be a table: [version] with value = "1.2.3" or from, ` +
			`or version = { from, repo, regex } in an artifact`,
	)
}

const (
	FromGitHubReleases = "github-releases"
	// FromGiteaReleases reads a Gitea or Forgejo server, such as codeberg.org.
	FromGiteaReleases = "gitea-releases"
	// FromGitLabReleases reads gitlab.com, or a GitLab server when the repo
	// starts with its host.
	FromGitLabReleases = "gitlab-releases"
	FromGitTags        = "git-tags"
	// FromGitBranch follows the newest commit of a branch. It has no releases,
	// so a manifest that uses it builds from source.
	FromGitBranch = "git-branch"
	// FromNPM reads the versions of a package in the npm registry.
	FromNPM = "npm"
	// FromPyPI reads the versions of a package in the Python Package Index.
	FromPyPI = "pypi"
	// FromGo reads the versions of a Go module from the module proxy.
	FromGo = "go"
	// FromCrates reads the versions of a crate from crates.io.
	FromCrates = "crates"
	// FromRedirect reads one version from where a URL redirects to.
	FromRedirect = "redirect"
	// FromPage reads one version from the body of a URL.
	FromPage = "page"
	// FromSparkle reads the newest version of a Sparkle appcast, the update feed
	// of many macOS apps.
	FromSparkle = "sparkle"
)

// Artifact is a prebuilt download for the platforms its selector matches.
type Artifact struct {
	Match     platform.Selector `toml:"match"`
	URL       string            `toml:"url"`
	SHA256    string            `toml:"sha256"`
	SHA256URL string            `toml:"sha256_url"`
	// SigstoreBundle is a Sigstore bundle in which SignerWorkflow signs the
	// download, and SHA256URLBundle one in which it signs the file at SHA256URL.
	SigstoreBundle  string `toml:"sigstore_bundle"`
	SHA256URLBundle string `toml:"sha256_url_bundle"`
	// SigstoreSignature and SigstoreCertificate are a cosign signature of the
	// download and its certificate, and SHA256URLSignature and
	// SHA256URLCertificate those of the file at SHA256URL.
	SigstoreSignature    string `toml:"sigstore_signature"`
	SigstoreCertificate  string `toml:"sigstore_certificate"`
	SHA256URLSignature   string `toml:"sha256_url_signature"`
	SHA256URLCertificate string `toml:"sha256_url_certificate"`
	// Provenance is the SLSA provenance of the download, as slsa-github-generator
	// writes it: a Sigstore bundle or a signed envelope on each line.
	Provenance string `toml:"provenance"`
	// Version finds the version of this artifact alone, for a vendor whose
	// platforms are at different versions. Only FromRedirect, FromPage and
	// FromSparkle.
	Version *Version `toml:"version"`
	// Integrity is a sha512 digest the way npm publishes it, "sha512-" and the
	// digest in base64.
	Integrity string `toml:"integrity"`
	Strip     int    `toml:"strip"`
	// RawBin is "bin" as TOML gives it. Parse splits it into Bin, the files that
	// are programs, and Wrap, the programs that oku writes.
	RawBin []any     `toml:"bin"`
	Bin    []string  `toml:"-"`
	Wrap   []Wrapper `toml:"-"`
	Man    []string  `toml:"man"`
	// RawCompletions is "completions" as TOML gives it. Parse reads it into
	// Completions.
	RawCompletions any         `toml:"completions"`
	Completions    Completions `toml:"-"`
	// Lib, Include and Share hold files and directories for the package's lib,
	// include and share directories, which a build that depends on the package
	// finds there.
	Lib     []string `toml:"lib"`
	Include []string `toml:"include"`
	Share   []string `toml:"share"`
	// RawApp is "app" as TOML gives it. Parse reads it into App, the desktop
	// apps of the download. Font holds font files.
	RawApp []any      `toml:"app"`
	App    []AppEntry `toml:"-"`
	Font   []string   `toml:"font"`
	// Data marks a package that only holds files and exposes nothing, such as a
	// repo of templates. A list reaches them with {{pkg.<name>}}.
	Data bool `toml:"data"`
}

// CheckSigningKey reports an error when text is not a minisign public key, or
// a cosign one as the base64 between the lines of its PEM.
func CheckSigningKey(text string) error {
	var key minisign.PublicKey
	if key.UnmarshalText([]byte(text)) != nil && !CosignKey(text) {
		return errors.New("is not a minisign public key, or a cosign one as the base64 between the lines of its PEM")
	}

	return nil
}

// CosignKey reports whether text is a cosign public key, as the base64 between
// the lines of its PEM.
func CosignKey(text string) bool {
	der, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return false
	}

	_, err = x509.ParsePKIXPublicKey(der)

	return err == nil
}

// CheckSignerWorkflow reports an error when w is not a workflow file of a
// GitHub repo.
func CheckSignerWorkflow(w string) error {
	if !signerWorkflowRe.MatchString(w) {
		return fmt.Errorf("%q is not owner/repo/.github/workflows/<file>.yml", w)
	}

	return nil
}

// Sigstore reports whether the manifest names a Sigstore signature of a or of
// its checksum file.
func (a Artifact) Sigstore() bool {
	return a.SigstoreBundle != "" || a.SHA256URLBundle != "" || a.SigstoreSignature != "" ||
		a.SHA256URLSignature != ""
}

// Service is a long-running program, from a [[service]] table. Command is a
// path inside the installed package, such as "bin/food".
type Service struct {
	Name    string            `toml:"name"`
	Command string            `toml:"command"`
	Args    []string          `toml:"args"`
	Env     map[string]string `toml:"env"`
	Restart string            `toml:"restart"`
	// Interactive asks the OS to schedule the service like an app, for a
	// program that draws UI or handles input.
	Interactive bool `toml:"interactive,omitempty"`
	// Schedule makes the service a job that runs at set times. It is nil for a
	// program that runs until it is stopped.
	Schedule *Schedule `toml:"schedule,omitempty"`
	// RawWhen is "when" as TOML gives it. Parse converts it into When, which
	// limits the service to matching platforms. The empty When matches all.
	RawWhen any           `toml:"when,omitempty"`
	When    platform.When `toml:"-"`
}

// AppEntry is one entry of "app": a macOS bundle such as "Foo.app", a Linux
// desktop entry such as "share/applications/foo.desktop", or a program that
// gets a launcher, such as "bin/foo.exe". Name and Icon set what the file does
// not say.
type AppEntry struct {
	Path string
	Name string
	Icon string
}

// Bundle reports whether e is a macOS app bundle.
func (e AppEntry) Bundle() bool {
	return strings.HasSuffix(strings.TrimSuffix(e.Path, "/"), ".app")
}

// Wrapper is a program that oku writes into the package. It runs Run with Args
// before the user's own arguments, the way a shell script with "exec" does. An
// interpreted program needs one, such as "node script.js".
type Wrapper struct {
	Name string
	// Run and Args expand {{prefix}}, {{dep.<name>.prefix}} and the artifact
	// variables.
	Run  string
	Args []string
	// Path names a file inside the package that becomes the program instead,
	// under Name, which lets one package expose ffmpeg and ffprobe by their own
	// names. A wrapper has Run or Path, never both.
	Path string
}

var (
	nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
	repoRe = regexp.MustCompile(
		`^([A-Za-z0-9][A-Za-z0-9-]*(\.[A-Za-z0-9-]+)+/)?[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`,
	)
	giteaRepoRe = regexp.MustCompile(
		`^[A-Za-z0-9][A-Za-z0-9-]*(\.[A-Za-z0-9-]+)+/[A-Za-z0-9][A-Za-z0-9._-]*/[A-Za-z0-9._-]+$`,
	)
	gitlabRepoRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(/[A-Za-z0-9_][A-Za-z0-9._-]*)+$`)
	npmNameRe    = regexp.MustCompile(`^(@[a-z0-9][a-z0-9._~-]*/)?[a-z0-9][a-z0-9._~-]*$`)
	sha256Re     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	integrityRe  = regexp.MustCompile(`^sha512-[A-Za-z0-9+/]{86}==$`)
	// signerWorkflowRe is a workflow file of a GitHub repo, with no ref.
	signerWorkflowRe = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+/\.github/workflows/[^/@]+\.ya?ml$`)
	templateRe       = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}`)
)

// Parse validates manifest data. origin names the data in error messages.
func Parse(data []byte, origin string) (*Manifest, error) {
	var m Manifest
	if err := toml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse manifest %s: %s%w", origin, position(err), err)
	}

	// A manifest written for a newer oku still installs (D27), and the install
	// warns of each key it left out.
	m.Unknown, _ = unknownKeys(data, &schema{})

	if err := m.validate(); err != nil {
		return nil, fmt.Errorf("invalid manifest %s: %w", origin, err)
	}

	// A completions table maps shells, so its keys are no part of the schema.
	for _, a := range m.Artifacts {
		for _, key := range a.Completions.Unknown {
			m.Unknown = append(m.Unknown, "unknown key artifact.completions."+key)
		}
	}

	// git on Windows may check a manifest out with CRLF line endings. The digest
	// reads them as LF, so oku.lock holds one digest on every platform.
	sum := sha256.Sum256(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	m.SHA256 = hex.EncodeToString(sum[:])

	return &m, nil
}

// ServicesFor returns the services whose when matches p, without their when.
// The store keeps them for p only, and an older oku cannot read a when that
// is an array.
func (m *Manifest) ServicesFor(p platform.Platform) []Service {
	var services []Service

	for _, svc := range m.Services {
		if svc.When.Matches(p) {
			svc.RawWhen, svc.When = nil, nil
			services = append(services, svc)
		}
	}

	return services
}

// PerArtifact reports whether the artifacts find their own versions.
func (m *Manifest) PerArtifact() bool {
	return slices.ContainsFunc(m.Artifacts, func(a Artifact) bool { return a.Version != nil })
}

// perArtifactErrors checks a manifest whose artifacts find their own versions.
func perArtifactErrors(m *Manifest) []error {
	var errs []error

	if !reflect.ValueOf(m.Version).IsZero() {
		errs = append(errs, errors.New("set [version] or a version in each artifact, not both"))
	}

	if m.Build != nil {
		errs = append(errs, errors.New("a [build] needs [version], not a version in each artifact"))
	}

	for i, a := range m.Artifacts {
		key := fmt.Sprintf("artifact[%d].version", i)

		switch v := a.Version; {
		case v == nil:
			errs = append(errs, fmt.Errorf("artifact[%d]: version is required when another artifact has one", i))
		case !slices.Contains(artifactSources, v.From):
			errs = append(errs, fmt.Errorf("%s.from must be %s", key, oneOf(artifactSources)))
		case v.Value != "" || v.Tag != "" || v.Branch != "":
			errs = append(errs, fmt.Errorf(
				"%s takes from, repo, regex, json, join, strip_prefix and latest only", key,
			))
		case v.Latest && !slices.Contains(
			[]string{FromGitHubReleases, FromGiteaReleases, FromGitLabReleases}, v.From,
		):
			errs = append(errs, fmt.Errorf(
				`%s.latest needs from = "github-releases", "gitea-releases" or "gitlab-releases"`, key,
			))
		case v.From == FromRedirect || v.From == FromPage || v.From == FromSparkle:
			errs = append(errs, scrapeErrors(*v, key)...)
		default:
			errs = append(errs, releaseErrors(*v, key)...)
		}

		if a.Version != nil {
			errs = append(errs, readErrors(*a.Version, key)...)
		}
	}

	return errs
}

// readErrors checks that regex, json and join of v fit its source. key names
// v in the errors.
func readErrors(v Version, key string) []error {
	var errs []error

	if v.Regex != "" && v.From != FromRedirect && v.From != FromPage {
		errs = append(errs, fmt.Errorf(`%s.regex needs %s.from = "redirect" or "page"`, key, key))
	}

	if v.Join != "" && v.Regex == "" && len(v.JSON) == 0 && v.From != FromSparkle {
		errs = append(errs, fmt.Errorf("%s.join needs %s.regex or %s.json, whose parts it joins", key, key, key))
	}

	if len(v.JSON) > 0 && v.From != FromPage {
		errs = append(errs, fmt.Errorf(`%s.json needs %s.from = "page"`, key, key))
	}

	return errs
}

// artifactSources are the sources an artifact's own version may read. A moving
// tag and a branch name commits, and registries serve builds, so they need
// [version].
var artifactSources = []string{
	FromGitHubReleases, FromGiteaReleases, FromGitLabReleases, FromGitTags,
	FromRedirect, FromPage, FromSparkle,
}

// oneOf quotes items as "a", "b" or "c".
func oneOf(items []string) string {
	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = strconv.Quote(item)
	}

	last := len(quoted) - 1

	return strings.Join(quoted[:last], ", ") + " or " + quoted[last]
}

// releaseErrors checks an artifact's version that reads releases or tags. key
// names it in the errors.
func releaseErrors(v Version, key string) []error {
	var errs []error

	switch {
	case v.From == FromGitHubReleases && !repoRe.MatchString(v.Repo):
		errs = append(errs, fmt.Errorf(
			`%s.repo must be "owner/repo" or "host/owner/repo" for github-releases`, key,
		))
	case v.From == FromGiteaReleases && !giteaRepoRe.MatchString(v.Repo):
		errs = append(errs, fmt.Errorf(`%s.repo must be "host/owner/repo" for gitea-releases`, key))
	case v.From == FromGitLabReleases && !gitlabRepoRe.MatchString(v.Repo):
		errs = append(errs, fmt.Errorf(
			`%s.repo must be "group/project" or "host/group/project" for gitlab-releases`, key,
		))
	case v.From == FromGitTags && v.Repo == "":
		errs = append(errs, fmt.Errorf("%s.repo must be a git URL for git-tags", key))
	}

	if v.Regex != "" || v.Join != "" {
		errs = append(errs, fmt.Errorf(`%s.regex and %s.join need from = "redirect" or "page"`, key, key))
	}

	return errs
}

// scrapeErrors checks a version that FromRedirect, FromPage or FromSparkle
// finds. key names it in the errors.
func scrapeErrors(v Version, key string) []error {
	var errs []error

	if !strings.HasPrefix(v.Repo, "https://") && !strings.HasPrefix(v.Repo, "http://") {
		errs = append(errs, fmt.Errorf("%s.repo must be an http(s) URL for %s", key, v.From))
	}

	if v.StripPrefix != "" {
		finds := "regex"
		if v.From == FromSparkle {
			finds = "feed"
		}

		errs = append(errs, fmt.Errorf(
			"%s.strip_prefix does not apply to %s, whose %s finds the version", key, v.From, finds,
		))
	}

	errs = append(errs, jsonPathErrors(v.JSON, key)...)

	switch re, err := regexp.Compile(v.Regex); {
	case v.From == FromSparkle:
		// Validate rejects a regex beside sparkle.
	case v.Regex == "" && len(v.JSON) > 0:
		// The values of the paths are the version.
	case v.Regex == "":
		errs = append(errs, fmt.Errorf("%s.regex is required for %s", key, v.From))
	case err != nil:
		errs = append(errs, fmt.Errorf("%s.regex: %w", key, err))
	case re.NumSubexp() == 0:
		errs = append(errs, fmt.Errorf(
			"%s.regex needs a group, such as ([0-9.]+), around the version", key,
		))
	}

	if v.Join != "" && !slices.Contains([]string{".", "+", "-", "_"}, v.Join) {
		errs = append(errs, fmt.Errorf(`%s.join must be ".", "+", "-" or "_", which a version may hold`, key))
	}

	return errs
}

// HasBuild reports whether the manifest declares a source build.
func (m *Manifest) HasBuild() bool {
	return m.Build != nil && len(m.Build.Steps) > 0
}

// BuildsOn reports whether the manifest's [build] applies to p.
func (m *Manifest) BuildsOn(p platform.Platform) bool {
	return m.HasBuild() && m.Build.When.Matches(p)
}

// Supports reports whether the manifest has an artifact or a build for p.
func (m *Manifest) Supports(p platform.Platform) bool {
	return m.BuildsOn(p) || slices.ContainsFunc(m.Artifacts, func(a Artifact) bool {
		return a.Match.Matches(p)
	})
}

// Select returns the first artifact whose selector matches p and expands the
// template variables in its URLs.
func (m *Manifest) Select(p platform.Platform) (Artifact, bool, error) {
	for _, a := range m.Artifacts {
		if !a.Match.Matches(p) {
			continue
		}

		version, tag := m.Version.Value, m.Tag
		if a.Version != nil {
			version = m.Versions[p.String()]
			tag = cmp.Or(m.Tags[p.String()], version)

			if version == "" {
				return Artifact{}, false, fmt.Errorf("no version was found for %s", p)
			}
		}

		vars := map[string]string{
			"version": version,
			"tag":     tag,
			"os":      p.OS,
			"arch":    p.Arch,
			"libc":    p.Libc,
		}

		var err error
		if a.URL, err = Expand(a.URL, vars); err != nil {
			return Artifact{}, false, fmt.Errorf("artifact url: %w", err)
		}

		if a.SHA256URL, err = Expand(a.SHA256URL, vars); err != nil {
			return Artifact{}, false, fmt.Errorf("artifact sha256_url: %w", err)
		}

		if a.SigstoreBundle, err = Expand(a.SigstoreBundle, vars); err != nil {
			return Artifact{}, false, fmt.Errorf("artifact sigstore_bundle: %w", err)
		}

		for _, field := range []struct {
			key  string
			text *string
		}{
			{"sha256_url_bundle", &a.SHA256URLBundle},
			{"sigstore_signature", &a.SigstoreSignature},
			{"sigstore_certificate", &a.SigstoreCertificate},
			{"sha256_url_signature", &a.SHA256URLSignature},
			{"sha256_url_certificate", &a.SHA256URLCertificate},
			{"provenance", &a.Provenance},
		} {
			if *field.text, err = Expand(*field.text, vars); err != nil {
				return Artifact{}, false, fmt.Errorf("artifact %s: %w", field.key, err)
			}
		}

		return a, true, nil
	}

	return Artifact{}, false, nil
}

var envNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ValidName reports whether name can name a package or a service.
func ValidName(name string) bool {
	return nameRe.MatchString(name)
}

// ValidEnvName reports whether name can name an environment variable.
func ValidEnvName(name string) bool {
	return envNameRe.MatchString(name)
}

// ReservedEnv reports variables that would let a package or a list control the
// user's shell or other programs.
func ReservedEnv(name string) bool {
	upper := strings.ToUpper(name)

	for _, prefix := range []string{"LD_", "DYLD_", "OKU_"} {
		if strings.HasPrefix(upper, prefix) {
			return true
		}
	}

	return slices.Contains([]string{
		"PATH", "HOME", "SHELL", "IFS", "ENV", "BASH_ENV", "PROMPT_COMMAND", "PS1", "USER",
	}, upper)
}

// splitBin reads an artifact's RawBin.
func (a *Artifact) splitBin() error {
	var err error

	if a.Bin, a.Wrap, err = splitBin(a.RawBin); err != nil {
		return err
	}

	if a.Completions, err = parseCompletions(a.RawCompletions, binNames(a.Bin, a.Wrap)); err != nil {
		return err
	}

	a.App, err = splitApp(a.RawApp)

	return err
}

// splitApp reads an "app" list. An entry is a path, or a table with path and
// the name or icon of its launcher.
func splitApp(raw []any) ([]AppEntry, error) {
	entries := make([]AppEntry, 0, len(raw))

	for i, value := range raw {
		var e AppEntry

		switch v := value.(type) {
		case string:
			e.Path = v
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(v)) {
				field := v[key]
				_, ok := field.(string)

				switch {
				case key != "path" && key != "name" && key != "icon":
					return nil, fmt.Errorf("app[%d]: unknown key %q, use path, name and icon", i, key)
				case !ok:
					return nil, fmt.Errorf("app[%d]: %s must be a string", i, key)
				}
			}

			e.Path, _ = v["path"].(string)
			e.Name, _ = v["name"].(string)
			e.Icon, _ = v["icon"].(string)
		default:
			return nil, fmt.Errorf("app[%d]: want a path or a table with path", i)
		}

		switch {
		case e.Path == "":
			return nil, fmt.Errorf("app[%d]: path is required", i)
		case e.Bundle() && (e.Name != "" || e.Icon != ""):
			return nil, fmt.Errorf("app[%d]: a bundle names itself, so it takes no name or icon", i)
		}

		entries = append(entries, e)
	}

	return entries, nil
}

// splitBin reads a "bin" list. An entry is a path, or a table with name and
// run and args, which is a program that oku writes, or with name and path,
// which is a file of the package under another name.
func splitBin(raw []any) ([]string, []Wrapper, error) {
	var (
		paths []string
		wraps []Wrapper
	)

	for i, value := range raw {
		switch v := value.(type) {
		case string:
			paths = append(paths, v)
		case map[string]any:
			var w Wrapper

			for _, key := range slices.Sorted(maps.Keys(v)) {
				_, isText := v[key].(string)

				switch key {
				case "name", "run", "path":
					if !isText {
						return nil, nil, fmt.Errorf("bin[%d]: %s wants a string", i, key)
					}
				case "args":
				default:
					return nil, nil, fmt.Errorf(
						"bin[%d]: unknown key %q, use name, run and args, or name and path",
						i,
						key,
					)
				}
			}

			w.Name, _ = v["name"].(string)
			w.Run, _ = v["run"].(string)
			w.Path, _ = v["path"].(string)

			rawArgs, isArray := v["args"].([]any)
			if v["args"] != nil && !isArray {
				return nil, nil, fmt.Errorf("bin[%d]: args wants an array of strings", i)
			}

			for _, arg := range rawArgs {
				text, ok := arg.(string)
				if !ok {
					return nil, nil, fmt.Errorf("bin[%d]: args must be strings", i)
				}

				w.Args = append(w.Args, text)
			}

			if strings.ContainsAny(w.Run+strings.Join(w.Args, ""), "\r\n") {
				return nil, nil, fmt.Errorf("bin[%d]: run and args must not hold a line break", i)
			}

			if !nameRe.MatchString(w.Name) || w.Run == "" && w.Path == "" {
				return nil, nil, fmt.Errorf(
					"bin[%d]: a table needs a name of lowercase letters, digits, '.', '_' or '-', "+
						"and run or path",
					i,
				)
			}

			if w.Path != "" && (w.Run != "" || len(w.Args) > 0) {
				return nil, nil, fmt.Errorf(
					"bin[%d]: path names a file of the package, so it takes no run or args", i,
				)
			}

			wraps = append(wraps, w)
		default:
			return nil, nil, fmt.Errorf(
				"bin[%d]: want a path, or a table with name, run and args, or name and path",
				i,
			)
		}
	}

	return paths, wraps, nil
}

// NamesDir reports whether s holds a variable that expands to a directory of a
// package: {{prefix}}, {{pkg}} or {{dep.<name>.prefix}}.
func NamesDir(s string) bool {
	for _, match := range templateRe.FindAllStringSubmatch(s, -1) {
		name := match[1]
		if name == "prefix" || name == "pkg" || strings.HasPrefix(name, "dep.") && strings.HasSuffix(name, ".prefix") {
			return true
		}
	}

	return false
}

// Expand replaces {{name}} with vars[name] and fails on an unknown name. Where
// vars has a version, the variables derived from it, such as
// {{version_major}}, expand too.
func Expand(s string, vars map[string]string) (string, error) {
	var (
		unknown []string
		failed  error
	)

	out := templateRe.ReplaceAllStringFunc(s, func(match string) string {
		name := templateRe.FindStringSubmatch(match)[1]

		v, ok := vars[name]
		if version, has := vars["version"]; !ok && has && IsVersionVar(name) {
			var err error
			if v, err = versionVar(name, version); err != nil {
				failed = cmp.Or(failed, err)
			}

			ok = true
		}

		if !ok {
			unknown = append(unknown, name)
		}

		return v
	})

	switch {
	case len(unknown) > 0:
		return "", fmt.Errorf("unknown template variable %q", unknown)
	case failed != nil:
		return "", failed
	}

	return out, nil
}

var (
	versionVars = []string{
		"version_major", "version_minor", "version_patch",
		"version_nodots", "version_underscores", "version_dashes",
	}
	versionPartRe = regexp.MustCompile(`^version_part([1-9][0-9]*)$`)
)

// IsVersionVar reports whether name is a variable derived from {{version}}.
func IsVersionVar(name string) bool {
	return slices.Contains(versionVars, name) || versionPartRe.MatchString(name)
}

// versionVar returns the variable name derived from version. The major, minor
// and patch are the numbers before the first "+", and a part is a piece
// between "+", as a version source with join = "+" writes them.
func versionVar(name, version string) (string, error) {
	base, _, _ := strings.Cut(version, "+")
	numbers := strings.Split(base, ".")

	nth := func(pieces []string, i int, what string) (string, error) {
		if i >= len(pieces) || pieces[i] == "" {
			return "", fmt.Errorf("{{%s}}: the version %s has no %s", name, version, what)
		}

		return pieces[i], nil
	}

	switch name {
	case "version_major":
		return nth(numbers, 0, "major number")
	case "version_minor":
		return nth(numbers, 1, "minor number")
	case "version_patch":
		return nth(numbers, 2, "patch number")
	case "version_nodots":
		return strings.ReplaceAll(version, ".", ""), nil
	case "version_underscores":
		return strings.ReplaceAll(version, ".", "_"), nil
	case "version_dashes":
		return strings.ReplaceAll(version, ".", "-"), nil
	}

	i, _ := strconv.Atoi(versionPartRe.FindStringSubmatch(name)[1])

	return nth(strings.Split(version, "+"), i-1, fmt.Sprintf("part %d", i))
}

// jsonPathErrors checks the paths of version.json. A path is keys and list
// indexes joined by dots, with at most one "*", and every path with a "*"
// goes through the same list.
func jsonPathErrors(paths []string, key string) []error {
	var (
		errs []error
		list string
	)

	for _, p := range paths {
		parts := strings.Split(p, ".")
		if slices.Contains(parts, "") {
			errs = append(errs, fmt.Errorf("%s.json: %q has an empty part", key, p))

			continue
		}

		before, _, starred := strings.Cut(p, "*")

		switch {
		case strings.Count(p, "*") > 1:
			errs = append(errs, fmt.Errorf("%s.json: %q goes through more than one list", key, p))
		case starred && list != "" && before != list:
			errs = append(errs, fmt.Errorf("%s.json: the paths with * must go through the same list", key))
		case starred:
			list = before
		}
	}

	return errs
}

var leadingVRe = regexp.MustCompile(`(^|[\s,^~<>=])v(\d)`)

// WantedVersion removes the v of a tag from want, a version or a range that a user
// wrote. Users copy v1.4.0 from a release page, and oku lists it as 1.4.0.
func WantedVersion(want string) string {
	return leadingVRe.ReplaceAllString(want, "$1$2")
}

// CheckVersion fails for a version that cannot be part of a file name. The
// version is part of the package's directory name in the store and goes into
// the comments of manifests oku writes, so it may hold no path separator, no
// control character such as a newline, and at most 128 bytes. It goes into URLs
// too, where ".." names the folder above.
func CheckVersion(v string) error {
	switch {
	case len(v) > 128:
		return fmt.Errorf("the version %.40q... is longer than 128 bytes", v)
	case strings.ContainsAny(v, `/\`):
		return fmt.Errorf("the version %q holds a path separator", v)
	case v != "" && strings.Trim(v, ".") == "":
		return fmt.Errorf("the version %q names a folder", v)
	case strings.ContainsFunc(v, unicode.IsControl):
		return fmt.Errorf("the version %q holds a control character", v)
	}

	return nil
}

// position returns "line N, column M: " for a TOML syntax error, so the user
// finds the mistake, or "" for any other error.
func position(err error) string {
	var syntax *toml.DecodeError
	if !errors.As(err, &syntax) {
		return ""
	}

	row, column := syntax.Position()

	return fmt.Sprintf("line %d, column %d: ", row, column)
}

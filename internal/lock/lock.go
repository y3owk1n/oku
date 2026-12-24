// Package lock reads and writes oku.lock, the resolved state beside an oku.toml.
package lock

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/pelletier/go-toml/v2"

	"github.com/y3owk1n/oku/internal/forge"
	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/ref"
)

// FileName is the lock's file name.
const FileName = "oku.lock"

const header = "# Written by oku. Commit this file, and change it with oku commands only.\n\n"

// Lock is a parsed oku.lock.
type Lock struct {
	Includes []Include `toml:"include"`
	Packages []Package `toml:"package"`
}

// Include pins one included list.
type Include struct {
	Ref    string `toml:"ref"`
	Commit string `toml:"commit,omitempty"`
	SHA256 string `toml:"sha256"`
}

// FindInclude returns the pin of the included list at ref.
func (l *Lock) FindInclude(ref string) (Include, bool) {
	i := slices.IndexFunc(l.Includes, func(inc Include) bool { return inc.Ref == ref })
	if i < 0 {
		return Include{}, false
	}

	return l.Includes[i], true
}

// Package pins one package of the list.
type Package struct {
	Name           string `toml:"name"`
	Ref            string `toml:"ref"`
	Commit         string `toml:"commit,omitempty"`
	ManifestSHA256 string `toml:"manifest_sha256"`
	Version        string `toml:"version"`
	// SigningKey pins the manifest's signing key. oku refuses a manifest that
	// changes or drops it until the user accepts the change.
	SigningKey string `toml:"signing_key,omitempty"`
	// SignerWorkflow pins the GitHub Actions workflow whose Sigstore signature
	// the manifest asks for. oku refuses a manifest that changes or drops it
	// until the user accepts the change.
	SignerWorkflow string `toml:"signer_workflow,omitempty"`
	// Tag is the upstream tag of Version, kept so sync can expand {{tag}} without
	// listing versions again.
	Tag string `toml:"tag,omitempty"`
	// TagCommit is the commit a moving tag pointed at for Version. Sync refuses
	// to download once upstream moved the tag off it.
	TagCommit string `toml:"tag_commit,omitempty"`
	// Inferred marks a package whose repo has no manifest. Manifest then holds the
	// manifest oku wrote for it, so sync installs from the same text.
	Inferred bool   `toml:"inferred,omitempty"`
	Manifest string `toml:"manifest,omitempty"`
	// Asset and Bins are the "--asset" and "--bin" an inferred manifest was
	// made with, so "oku update" infers the next version the same way.
	Asset string   `toml:"asset,omitempty"`
	Bins  []string `toml:"bin,omitempty"`
	// Platforms is keyed by platform.Platform.String(), such as "linux-amd64-musl".
	Platforms map[string]Platform `toml:"platform"`
	// Deps pins the packages this one depends on. Each package pins its own, so
	// two packages may hold different versions of the same dep.
	Deps []Package `toml:"dep,omitempty"`
}

// VersionOn returns the version that p pins for the platform key, such as
// "linux-amd64-musl".
func (p Package) VersionOn(key string) string {
	return cmp.Or(p.Platforms[key].Version, p.Version)
}

// FindDepFor returns the pinned dep that came from ref and pins one of the
// platform keys, or else the first that came from ref. A manifest lists a dep
// twice when each of its platforms takes another version.
func (p Package) FindDepFor(ref string, keys []string) Package {
	for _, dep := range p.Deps {
		if dep.Ref != ref {
			continue
		}

		for _, key := range keys {
			if _, ok := dep.Platforms[key]; ok {
				return dep
			}
		}
	}

	return p.FindDep(ref)
}

// FindDep returns the pinned dep that came from ref.
func (p Package) FindDep(ref string) Package {
	for _, dep := range p.Deps {
		if dep.Ref == ref {
			return dep
		}
	}

	return Package{}
}

// Platform pins what one platform installs.
type Platform struct {
	Strategy string `toml:"strategy"`
	URL      string `toml:"url,omitempty"`
	SHA256   string `toml:"sha256,omitempty"`
	// Verified says what oku checked the download against when it pinned
	// SHA256, one of the Verified constants. A lock from before oku recorded it
	// leaves it empty, and so does a build from git, which its commit pins.
	Verified string `toml:"verified,omitempty"`
	// Impure marks a build whose run steps could use the network.
	Impure bool `toml:"impure,omitempty"`
	// Commands marks an artifact whose manifest ran the download, to generate
	// its completions. A build always runs commands, so it leaves this unset.
	Commands bool `toml:"commands,omitempty"`
	// VendorSHA256 pins what the build's vendor steps downloaded.
	VendorSHA256 string `toml:"vendor_sha256,omitempty"`
	// Version is the version of this platform, for a manifest whose artifacts
	// find their own versions. The package's Version holds it otherwise.
	Version string `toml:"version,omitempty"`
	// Tag is the upstream tag of Version when it differs from Version.
	Tag string `toml:"tag,omitempty"`
	// SignedAt is the unix time in the minisign signature of the download, so
	// a newer version whose signature is older stands out.
	SignedAt int64 `toml:"signed_at,omitempty"`
}

// What oku checked a download against, strongest first.
const (
	// VerifiedSigstore is a Sigstore signature by the manifest's signer
	// workflow, of the download or of its checksum file.
	VerifiedSigstore = "sigstore"
	// VerifiedMinisign is a minisign signature by the manifest's signing key.
	VerifiedMinisign = "minisign"
	// VerifiedCosign is a cosign signature by the manifest's signing key, of
	// the download or of its checksum file.
	VerifiedCosign = "cosign"
	// VerifiedManifest is a digest that the manifest states.
	VerifiedManifest = "manifest"
	// VerifiedChecksumFile is the checksum file at the manifest's sha256_url.
	VerifiedChecksumFile = "checksum-file"
	// VerifiedPublished is a digest that the version source publishes, such as
	// GitHub for a release file or the npm registry for a package.
	VerifiedPublished = "published"
	// VerifiedFirstUse means nothing stated a digest, so oku trusted the first
	// download.
	VerifiedFirstUse = "first-use"
)

// verifiedRank orders the checks. A checksum file and a published digest come
// from the same place as the download, so they rank the same.
var verifiedRank = map[string]int{
	VerifiedSigstore:     3,
	VerifiedMinisign:     3,
	VerifiedCosign:       3,
	VerifiedManifest:     2,
	VerifiedChecksumFile: 1,
	VerifiedPublished:    1,
	VerifiedFirstUse:     0,
}

// Weaker reports whether the check now is weaker than the check was. An empty
// check, or one this oku does not know, compares as neither weaker nor
// stronger.
func Weaker(now, was string) bool {
	rankNow, okNow := verifiedRank[now]
	rankWas, okWas := verifiedRank[was]

	return okNow && okWas && rankNow < rankWas
}

// CheckedSignature reports whether oku checked the download of p for some
// platform against a signature.
func (p Package) CheckedSignature() bool {
	for _, platform := range p.Platforms {
		if verifiedRank[platform.Verified] == verifiedRank[VerifiedSigstore] {
			return true
		}
	}

	return false
}

// Read parses the lock at path. A missing file is an empty lock. File refs that
// Write stored relative to the lock come back absolute.
func Read(path string) (*Lock, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	return ParseFile(data, path)
}

// ParseFile parses data as the lock at path, whose refs to files are relative
// to its directory.
func ParseFile(data []byte, path string) (*Lock, error) {
	l, err := Parse(data, path)
	if err != nil {
		return nil, err
	}

	return l.mapRefs(func(s string) string { return ref.FromDir(filepath.Dir(path), s) }), nil
}

// Conflicted reports whether data holds git merge conflicts, and the names git
// gave the two sides, such as HEAD and the branch merged in.
func Conflicted(data []byte) ([2]string, bool) {
	var (
		names [2]string
		found bool
	)

	for line := range strings.Lines(string(data)) {
		marker, label := line[:min(7, len(line))], strings.TrimSpace(line[min(7, len(line)):])

		switch marker {
		case "<<<<<<<":
			names[0], found = cmp.Or(label, "ours"), true
		case ">>>>>>>":
			names[1] = cmp.Or(label, "theirs")
		}
	}

	return names, found
}

// mapRefs returns a copy of l with f applied to every ref in it.
func (l *Lock) mapRefs(f func(string) string) *Lock {
	out := &Lock{Includes: slices.Clone(l.Includes), Packages: mapPackageRefs(l.Packages, f)}
	for i := range out.Includes {
		out.Includes[i].Ref = f(out.Includes[i].Ref)
	}

	return out
}

func mapPackageRefs(pkgs []Package, f func(string) string) []Package {
	out := slices.Clone(pkgs)
	for i := range out {
		out[i].Ref = f(out[i].Ref)
		out[i].Deps = mapPackageRefs(out[i].Deps, f)
	}

	return out
}

// Parse reads lock data. origin names the data in error messages.
func Parse(data []byte, origin string) (*Lock, error) {
	if _, ok := Conflicted(data); ok {
		return nil, fmt.Errorf("%s has git merge conflicts\nrun `oku sync` to merge them", origin)
	}

	var l Lock
	if err := toml.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("parse %s: %w", origin, err)
	}

	for _, include := range l.Includes {
		if err := checkCommit(include.Commit); err != nil {
			return nil, fmt.Errorf("parse %s: include %s: %w", origin, include.Ref, err)
		}
	}

	if err := checkPins(l.Packages); err != nil {
		return nil, fmt.Errorf("parse %s: %w", origin, err)
	}

	return &l, nil
}

// checkPins fails for a version that could not name a store directory, and for
// a tag or a commit that could move a URL to another repo. A lock comes from a
// repo, and its pins go into paths and URLs.
func checkPins(pkgs []Package) error {
	for _, p := range pkgs {
		if err := cmp.Or(
			manifest.CheckVersion(p.Version), checkTag(p.Tag), checkCommit(p.Commit), checkCommit(p.TagCommit),
		); err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}

		for _, key := range slices.Sorted(maps.Keys(p.Platforms)) {
			at := p.Platforms[key]
			if err := cmp.Or(manifest.CheckVersion(at.Version), checkTag(at.Tag)); err != nil {
				return fmt.Errorf("%s on %s: %w", p.Name, key, err)
			}
		}

		if err := checkPins(p.Deps); err != nil {
			return err
		}
	}

	return nil
}

// checkTag fails for a tag that a URL could read as another folder, with "..",
// its encoded form or a backslash.
func checkTag(tag string) error {
	plain := strings.ReplaceAll(strings.ToLower(tag), "%2e", ".")
	if strings.Contains(plain, "..") || strings.Contains(tag, "\\") || strings.ContainsFunc(tag, unicode.IsControl) {
		return fmt.Errorf("the tag %q is not a git tag", tag)
	}

	return nil
}

func checkCommit(commit string) error {
	if commit != "" && !forge.FullSHA(commit) {
		return fmt.Errorf("the commit %q is not a full commit hash", commit)
	}

	return nil
}

// Find returns the package called name.
func (l *Lock) Find(name string) (Package, bool) {
	i := slices.IndexFunc(l.Packages, func(p Package) bool { return p.Name == name })
	if i < 0 {
		return Package{}, false
	}

	return l.Packages[i], true
}

// Set replaces the package of the same name, or adds pkg.
func (l *Lock) Set(pkg Package) {
	l.Delete(pkg.Name)
	l.Packages = append(l.Packages, pkg)
}

// Delete drops the package called name.
func (l *Lock) Delete(name string) {
	l.Packages = slices.DeleteFunc(l.Packages, func(p Package) bool { return p.Name == name })
}

// Bytes renders the lock as Write saves it to path. It sorts packages by name,
// so the same state always produces the same bytes. It renders a ref to a file
// inside the lock's directory relative to it, so a committed lock works in
// another checkout.
func (l *Lock) Bytes(path string) ([]byte, error) {
	slices.SortFunc(l.Packages, func(a, b Package) int { return strings.Compare(a.Name, b.Name) })

	portable := l.mapRefs(func(s string) string { return ref.InDir(filepath.Dir(path), s) })

	data, err := toml.Marshal(portable)
	if err != nil {
		return nil, fmt.Errorf("render %s: %w", FileName, err)
	}

	return append([]byte(header), data...), nil
}

// Write saves the lock to path.
func (l *Lock) Write(path string) error {
	data, err := l.Bytes(path)
	if err != nil {
		return err
	}

	if err := list.WriteFile(path, data); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}

package install

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/y3owk1n/oku/internal/lock"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/platform"
	"github.com/y3owk1n/oku/internal/ref"
	"github.com/y3owk1n/oku/internal/resolve"
)

// verifiedBy returns the strongest check that states a digest for a download:
// a signature, which is a Verified constant or "", a digest in the manifest, a
// checksum file, or a digest the version source publishes. It returns "" when
// none does.
func verifiedBy(signature, stated, sha256URL, published string) string {
	switch {
	case signature != "":
		return signature
	case stated != "":
		return lock.VerifiedManifest
	case sha256URL != "":
		return lock.VerifiedChecksumFile
	case published != "":
		return lock.VerifiedPublished
	}

	return ""
}

// PinVerified returns the check that oku.lock records for a download. A digest
// that oku.lock pinned keeps the check it was pinned with, so a sync writes
// the same lock. Otherwise it is stated, or a first use when nothing states a
// digest.
func PinVerified(stated string, pinned bool, at lock.Platform) string {
	switch {
	case pinned:
		return at.Verified
	case stated != "":
		return stated
	}

	return lock.VerifiedFirstUse
}

// ArtifactVerified returns what states a digest for artifact a of m, before
// the install fills in the digest that release publishes.
func ArtifactVerified(m *manifest.Manifest, a manifest.Artifact, release resolve.Release) string {
	published := release.Digests[a.URL]
	if published == "" {
		published = release.Integrity[a.URL]
	}

	stated := a.SHA256
	if stated == "" {
		stated = a.Integrity
	}

	signature := ""

	keyed := manifest.CosignKey(m.Package.SigningKey)

	switch {
	case keyed && a.Sigstore():
		signature = lock.VerifiedCosign
	case m.Package.Attestations || a.Sigstore() || a.Provenance != "":
		signature = lock.VerifiedSigstore
	case m.Package.SigningKey != "" && !keyed:
		signature = lock.VerifiedMinisign
	}

	return verifiedBy(signature, stated, a.SHA256URL, published)
}

// SourceVerified returns the check that oku.lock records for the source of the
// build of m on p, as PinVerified does. A build that downloads no archive has
// none, and a signing key covers artifacts only.
func SourceVerified(
	m *manifest.Manifest,
	release resolve.Release,
	p platform.Platform,
	pinned bool,
	at lock.Platform,
) string {
	src := m.Build.Source
	if src.URL == "" {
		return ""
	}

	// The same variables the build expands in its source.
	url, _ := manifest.Expand(src.URL, map[string]string{
		"version": m.Version.Value, "tag": m.Tag, "os": p.OS, "arch": p.Arch, "libc": p.Libc,
	})

	return PinVerified(verifiedBy("", src.SHA256, src.SHA256URL, release.Digests[url]), pinned, at)
}

// publishedSource returns a copy of m whose build source states the digest that
// release publishes for it on p, when m states none. crates.io and GitHub
// publish the digest of each version's source, which the manifest cannot state
// for every version. oku.lock records the check from m itself.
func publishedSource(m *manifest.Manifest, release resolve.Release, p platform.Platform) *manifest.Manifest {
	src := m.Build.Source
	if src.URL == "" || src.SHA256 != "" || src.SHA256URL != "" {
		return m
	}

	// The same variables the build expands in its source.
	url, err := manifest.Expand(src.URL, map[string]string{
		"version": m.Version.Value, "tag": m.Tag, "os": p.OS, "arch": p.Arch, "libc": p.Libc,
	})
	if err != nil || release.Digests[url] == "" {
		return m
	}

	build := *m.Build
	build.Source.SHA256 = release.Digests[url]

	published := *m
	published.Build = &build

	return &published
}

// VerifiedText says in words what oku checked a download against.
func VerifiedText(verified string) string {
	switch verified {
	case lock.VerifiedSigstore:
		return "a Sigstore signature by the manifest's signer workflow"
	case lock.VerifiedMinisign:
		return "a minisign signature by the manifest's signing key"
	case lock.VerifiedCosign:
		return "a cosign signature by the manifest's signing key"
	case lock.VerifiedManifest:
		return "the digest in the manifest"
	case lock.VerifiedChecksumFile:
		return "the checksum file at the manifest's sha256_url"
	case lock.VerifiedPublished:
		return "the digest that its source publishes"
	case lock.VerifiedFirstUse:
		return "nothing, oku trusted the first download"
	}

	return verified
}

// CheckVerified returns an error when oku would check the download for p
// more weakly than it checked the one oku.lock pinned, unless req accepts that.
// oku does not compare a package whose ref changed, since the user chose the
// new source.
func (req Request) CheckVerified(p platform.Platform, now string) error {
	was := req.lockedCheck(p)
	if req.AcceptWeaker || req.Previous.Ref != req.Ref.String() || !lock.Weaker(now, was) {
		return nil
	}

	how := "oku can check the new one only against " + VerifiedText(now)
	if now == lock.VerifiedFirstUse {
		how = "nothing states a digest for the new one, so oku would trust its first download"
	}

	return fmt.Errorf(
		"oku.lock checked the download for %s against %s, and %s\n"+
			"if the developer announced this change, run the command again with --accept-weaker-check",
		p, VerifiedText(was), how,
	)
}

// lockedCheck returns the check that oku.lock recorded for the download of p.
// When another platform pins the same file with a weaker check, that check
// counts, since one file has one digest. An older oku labelled the source of a
// build on the other platforms as checked against the manifest. Only the
// source had published its digest.
func (req Request) lockedCheck(p platform.Platform) string {
	at := req.Previous.Platforms[p.String()]
	if at.SHA256 == "" {
		return at.Verified
	}

	was := at.Verified

	for _, other := range req.Previous.Platforms {
		if other.URL == at.URL && other.SHA256 == at.SHA256 && lock.Weaker(other.Verified, was) {
			was = other.Verified
		}
	}

	return was
}

// ReplacedDownloads compares the digests of was and now for the same version and
// URL. It returns a note for the package, and one for each dep, that names the
// platforms where the digest changed.
func ReplacedDownloads(was, now lock.Package) []string {
	var notes []string

	platforms := slices.DeleteFunc(NewChecksums(was, now), func(key string) bool {
		return was.Platforms[key].URL != now.Platforms[key].URL
	})

	if len(platforms) > 0 {
		notes = append(notes, fmt.Sprintf(
			"%s %s: upstream replaced the download for %s after oku.lock pinned it, and kept the version",
			now.Name, now.VersionOn(platforms[0]), strings.Join(platforms, ", "),
		))
	}

	for _, dep := range now.Deps {
		for _, old := range was.Deps {
			if old.Ref == dep.Ref {
				notes = append(notes, ReplacedDownloads(old, dep)...)
			}
		}
	}

	return notes
}

// signedAfter returns the time of the minisign signature that oku.lock holds
// for p, when the package moves to a newer version of the same ref, or zero. A
// newer release that is signed earlier could be an older file, so the store
// refuses it unless req accepts a weaker check.
func (req Request) signedAfter(p platform.Platform, version string) int64 {
	was := req.Previous.Platforms[p.String()]
	if req.AcceptWeaker || req.Previous.Ref != req.Ref.String() ||
		resolve.Compare(version, cmp.Or(was.Version, req.Previous.Version)) <= 0 {
		return 0
	}

	return was.SignedAt
}

// trust runs req.checkTrust for the first download of version of the package
// called name for p.
func (req Request) trust(name, version string, p platform.Platform) error {
	if req.CheckTrust == nil {
		return nil
	}

	return req.CheckTrust(name, version, p)
}

// pinSigner applies to m the signer that the list pins for the package. A
// manifest that names another signer fails. So does one with an artifact that
// names no signature for a pinned workflow or cosign key to check, since a
// manifest could otherwise keep the signer's name and drop its signatures. A
// minisign key needs no such check, since every artifact's signature is at its
// URL with ".minisig" appended.
func (req Request) pinSigner(m *manifest.Manifest) error {
	if key := req.SigningKey; key != "" {
		if m.Package.SigningKey != "" && m.Package.SigningKey != key {
			return fmt.Errorf("oku.toml pins the signing key %s, and the manifest names %s", key, m.Package.SigningKey)
		}

		m.Package.SigningKey = key
	}

	switch w := req.SignerWorkflow; {
	case w == "":
	case m.Package.SignerWorkflow == "":
		return fmt.Errorf("oku.toml pins the signer workflow %s, and the manifest names no Sigstore signature", w)
	case m.Package.SignerWorkflow != w:
		return fmt.Errorf("oku.toml pins the signer workflow %s, and the manifest names %s", w, m.Package.SignerWorkflow)
	}

	who := ""

	switch {
	case req.SignerWorkflow != "":
		who = "the signer workflow " + req.SignerWorkflow
	case manifest.CosignKey(req.SigningKey):
		who = "the signing key " + req.SigningKey
	default:
		return nil
	}

	for i, a := range m.Artifacts {
		if !a.Sigstore() && (req.SignerWorkflow == "" || !m.Package.Attestations) {
			return fmt.Errorf(
				"oku.toml pins %s, and artifact[%d] of the manifest names no signature for it to check", who, i,
			)
		}
	}

	return nil
}

// OSVEcosystems are OSV's names for the registries of the refs it knows.
var OSVEcosystems = map[ref.Kind]string{
	ref.NPM: "npm", ref.PyPI: "PyPI", ref.Cargo: "crates.io", ref.Go: "Go",
}

// MaliciousError refuses version of r, which OSV lists as malicious in ids. A
// package that oku.lock holds keeps its locked version, as for a declined build.
func MaliciousError(r ref.Ref, version string, ids []string) NotApprovedError {
	why := fmt.Sprintf("OSV lists it as malicious, see https://osv.dev/vulnerability/%s", ids[0])

	return NotApprovedError{
		Version: version,
		Text: fmt.Sprintf("%s %s: OSV lists it as malicious in %s\nadd another version with @<version>",
			r, version, strings.Join(ids, ", ")),
		Why:  why,
		Kept: fmt.Sprintf("%s was not taken, since %s", version, why),
	}
}

// NewChecksums returns the platforms where was and now pin the same version of a
// package with another checksum.
func NewChecksums(was, now lock.Package) []string {
	var keys []string

	for _, key := range slices.Sorted(maps.Keys(now.Platforms)) {
		before, after := was.Platforms[key].SHA256, now.Platforms[key].SHA256
		if before != "" && after != "" && before != after && was.VersionOn(key) == now.VersionOn(key) {
			keys = append(keys, key)
		}
	}

	return keys
}

// errNotApproved reports a build or a completions command that the user did not
// approve, or that oku could not ask about without a terminal.
var errNotApproved = errors.New("not approved")

// NotApprovedError is errNotApproved for one version, and why. kept says why
// the package keeps its locked version, when that is not a declined build.
type NotApprovedError struct {
	Version, Text, Why, Kept string
}

func (n NotApprovedError) Error() string { return n.Text }

func (n NotApprovedError) Is(target error) bool { return target == errNotApproved }

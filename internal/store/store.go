// Package store realizes packages into immutable directories named
// <name>-<version>-<hash>.
package store

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/y3owk1n/oku/internal/durable"
	"github.com/y3owk1n/oku/internal/expose"
	"github.com/y3owk1n/oku/internal/forge"
	"github.com/y3owk1n/oku/internal/infer"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/netpolicy"
	"github.com/y3owk1n/oku/internal/osv"
	"github.com/y3owk1n/oku/internal/platform"
	"github.com/y3owk1n/oku/internal/sandbox"
	"github.com/y3owk1n/oku/internal/shim"
	"github.com/y3owk1n/oku/internal/sigstore"
	"github.com/y3owk1n/oku/internal/status"
	"github.com/y3owk1n/oku/internal/tempdir"
	"github.com/y3owk1n/oku/internal/trash"
)

// metaFile is the description oku writes into every store path.
const metaFile = "oku-meta.toml"

// ErrPinConflict reports a manifest digest that differs from the one oku.lock
// pinned for the same version and URL.
var ErrPinConflict = errors.New("checksum changed")

// Store is the directory of realized packages plus the download cache.
type Store struct {
	dir   string
	cache string
	http  *http.Client
	// net is where the store may connect, for git.
	net netpolicy.Policy
	// auth is the login for downloads from one host.
	auth forge.Auth
	// signedAfter is the unix time that a minisign signature must not be older
	// than, or zero.
	signedAfter int64
	// Private finds where the API serves a download that answered 404, such as
	// a release asset of a private GitHub repo, and the header it needs. It
	// returns "" when it knows no other address.
	Private func(ctx context.Context, url string) (string, string, error)
	// StallAfter is how long a server may send nothing in the middle of a file.
	StallAfter time.Duration
	// Sigstore checks the Sigstore bundles a manifest names.
	Sigstore *sigstore.Verifier
	// OSV asks whether a package that a vendor step installs is malicious. Nil
	// asks nothing.
	OSV *osv.Client
	// Attestations returns the Sigstore bundles of the GitHub artifact
	// attestations of the file whose sha256 is digest, in repo.
	Attestations func(ctx context.Context, repo, digest string) ([][]byte, error)
}

// As returns a store that sends auth with the downloads it is for.
func (s *Store) As(auth forge.Auth) *Store {
	with := *s
	with.auth = auth

	return &with
}

// SignedAfter returns a store that refuses a minisign signature made before the
// unix time at, unless it names the version or the file name holds it. Zero
// checks no time.
func (s *Store) SignedAfter(at int64) *Store {
	with := *s
	with.signedAfter = at

	return &with
}

// Meta describes a realized package.
type Meta struct {
	Name     string `toml:"name"`
	Version  string `toml:"version"`
	Platform string `toml:"platform"`
	URL      string `toml:"url"`
	SHA256   string `toml:"sha256"`
	// Impure marks a build whose run steps could use the network.
	Impure bool `toml:"impure,omitempty"`
	// VendorSHA256 is the digest of what the vendor steps of a build downloaded.
	// For a build, URL and SHA256 are its source archive.
	VendorSHA256 string `toml:"vendor_sha256,omitempty"`
	// Build marks a package that oku built from source.
	Build bool `toml:"build,omitempty"`
	// Launchers are the package's desktop launchers for Linux and Windows.
	Launchers []expose.Launcher `toml:"launcher,omitempty"`
	// Services are the package's long-running programs.
	Services []manifest.Service `toml:"service,omitempty"`
	// DepDLLs are the links to DLLs of deps that oku put beside the programs on
	// Windows. They are for the loader, and a profile leaves them out of its bin.
	DepDLLs []string `toml:"dep_dlls,omitempty"`
}

// Built reports whether oku built the package at path, whose meta is m, from
// source. oku unpacks a download under "pkg" and a build at the top of its
// store path, so a missing "pkg" marks a build from an oku that did not record
// Build yet.
func (m Meta) Built(path string) bool {
	if m.Build {
		return true
	}

	_, err := os.Stat(filepath.Join(path, "pkg"))

	return err != nil
}

// New returns the store under dataDir that caches downloads under cacheDir and
// connects only where net allows. It downloads through transport, which
// Transport makes from net.
func New(dataDir, cacheDir string, net netpolicy.Policy, transport http.RoundTripper) *Store {
	return &Store{
		dir:   filepath.Join(dataDir, "store"),
		cache: cacheDir,
		http:  &http.Client{Transport: transport, CheckRedirect: forge.CheckRedirect},
		net:   net,

		StallAfter: time.Minute,
	}
}

// Transport returns the transport a Store downloads through, which follows net
// and also reads file:// URLs. Stores that share one reuse its connections.
func Transport(net netpolicy.Policy) http.RoundTripper {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.RegisterProtocol("file", fileTransport{})

	return net.Transport(transport)
}

// Realized is a package in the store.
type Realized struct {
	Path string
	// SHA256 is the digest of the artifact download, or of the source archive of
	// a build, whose expanded address is SourceURL.
	SHA256    string
	SourceURL string
	// FirstUse reports that neither the manifest nor the caller gave a digest, so
	// oku accepted the download unverified.
	FirstUse bool
	// Unsandboxed says why a build ran without the sandbox, or is empty.
	Unsandboxed string
	// Impure reports that a run step asked for the network.
	Impure bool
	// VendorSHA256 is the digest of what the vendor steps downloaded, or empty.
	VendorSHA256 string
	// UnnamedScripts are the packages of an npm step whose install scripts did
	// not run, because its scripts does not name them.
	UnnamedScripts []string
	// MalwareUnchecked names the vendor step whose packages oku could not ask
	// OSV about, and why, or is empty.
	MalwareUnchecked string
	// MissingDeps are the store packages a build loads that are not runtime deps.
	MissingDeps []MissingDep
	// SignedAt is the unix time in the minisign signature of the download, or
	// zero.
	SignedAt int64
}

// Has reports whether artifact a of m with that digest is in the store.
func (s *Store) Has(
	m *manifest.Manifest,
	a manifest.Artifact,
	p platform.Platform,
	sha256 string,
	deps []Dep,
) bool {
	return sha256 != "" && complete(s.artifactPath(m, a, p, sha256, deps))
}

// artifactPath returns the store path of artifact a with that digest. A wrapper
// holds the paths of the store and of the deps, so they count for an artifact
// that has one.
func (s *Store) artifactPath(
	m *manifest.Manifest,
	a manifest.Artifact,
	p platform.Platform,
	sha256 string,
	deps []Dep,
) string {
	extra := []string{sha256}

	// A command of an app bundle names its store path.
	if len(bundleCommands(a.App, a.Bin, a.Wrap, p.OS)) > 0 {
		extra = append(extra, "app", s.dir)
	}

	if len(a.Wrap) > 0 {
		extra = append(extra, "wrap", s.dir)
		for _, dep := range deps {
			extra = append(extra, filepath.Base(dep.Prefix))
		}

		// See BuildPath.
		if len(deps) > 0 {
			extra = append(extra, "path")
		}
	} else if p.OS == "windows" && len(deps) > 0 {
		// The tree holds links to the DLLs of the deps, see linkDepDLLs.
		extra = append(extra, "dlls")
		for _, dep := range deps {
			extra = append(extra, filepath.Base(dep.Prefix))
		}
	}

	return s.pathFor(m, p, extra...)
}

// Realize downloads, verifies and unpacks artifact a of manifest m. It returns
// an existing store path untouched, and it leaves the store unchanged on any
// failure.
//
// Realize expects the first digest it finds in a.SHA256, the file at
// a.SHA256URL, and pinned. pinned is the digest oku.lock recorded earlier. With
// none of them, Realize trusts the download. deps are the runtime deps, which a
// wrapper may name.
func (s *Store) Realize(
	ctx context.Context,
	m *manifest.Manifest,
	a manifest.Artifact,
	p platform.Platform,
	pinned string,
	deps []Dep,
) (Realized, error) {
	// The build oku.lock pinned was verified when it entered the store, so it
	// needs no second look at the published checksum.
	if pinned != "" && (a.SHA256 == "" || a.SHA256 == pinned) {
		if final := s.artifactPath(m, a, p, pinned, deps); complete(final) {
			return reuse(Realized{Path: final, SHA256: pinned}, a, p.OS)
		}
	}

	want := a.SHA256
	if want == "" && a.SHA256URL != "" {
		published, err := s.signedSHA256(ctx, m, a)
		if err != nil {
			return Realized{}, fmt.Errorf("%s: %w", m.Package.Name, err)
		}

		want = published
	}

	if want != "" && pinned != "" && want != pinned {
		return Realized{}, fmt.Errorf(
			"%s: %w: upstream publishes sha256 %s, oku.lock pinned %s",
			m.Package.Name, ErrPinConflict, want, pinned,
		)
	}

	if want == "" {
		want = pinned
	}

	if want != "" {
		if final := s.artifactPath(m, a, p, want, deps); complete(final) {
			return reuse(Realized{Path: final, SHA256: want}, a, p.OS)
		}
	}

	download, got, err := s.fetch(ctx, a.URL, want)
	if err != nil {
		return Realized{}, err
	}

	realized := Realized{
		Path: s.artifactPath(m, a, p, got, deps), SHA256: got, FirstUse: want == "",
	}
	if complete(realized.Path) {
		return reuse(realized, a, p.OS)
	}

	vouched, signedAt, err := s.vouched(ctx, m, a, download, got)
	if err != nil {
		return Realized{}, err
	}

	if vouched {
		realized.FirstUse = false
	}

	realized.SignedAt = signedAt

	a.SHA256 = got
	final := realized.Path

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return Realized{}, fmt.Errorf("create store: %w", err)
	}

	tmp, err := os.MkdirTemp(s.dir, ".tmp-")
	if err != nil {
		return Realized{}, fmt.Errorf("create store: %w", err)
	}
	defer os.RemoveAll(tmp)

	done := status.Start(ctx, "unpacking %s", path.Base(a.URL))
	err = unpack(download, tmp, a)

	done()

	if err != nil {
		return Realized{}, fmt.Errorf("unpack %s: %w", a.URL, err)
	}

	if err := linkOutputs(tmp, final, a, p.OS); err != nil {
		return Realized{}, err
	}

	if err := writeWrappers(filepath.Join(tmp, "bin"), tmp, final, m, a, p, deps); err != nil {
		return Realized{}, err
	}

	var wrapped []string

	for _, w := range a.Wrap {
		if w.Path != "" {
			wrapped = append(wrapped, w.Path)
		}
	}

	depDLLs, err := linkDepDLLs(tmp, programDirs(filepath.Join(tmp, "pkg"), a.Bin, wrapped), deps)
	if err != nil {
		return Realized{}, fmt.Errorf("link the DLLs of the deps: %w", err)
	}

	if a.Completions.Generate != "" {
		if realized.Unsandboxed, err = s.generateArtifactCompletions(ctx, m, a, p, deps, tmp); err != nil {
			return Realized{}, fmt.Errorf("%s: %w", m.Package.Name, err)
		}
	}

	// A command of an app bundle runs the bundle at final, which does not exist
	// yet. It replaces the link in bin after the completions, which run the
	// program through that link.
	for name, command := range bundleCommands(a.App, a.Bin, a.Wrap, p.OS) {
		bundle := filepath.Join(final, "pkg", filepath.FromSlash(command[0]))
		if err := writeAppCommand(filepath.Join(tmp, "bin", name), bundle, command[1]); err != nil {
			return Realized{}, fmt.Errorf("bin %q: %w", name, err)
		}
	}

	pkg := filepath.Join(tmp, "pkg")

	apps, err := launchers(a.App, pkg, func(rel string) (string, error) {
		if isFile(filepath.Join(pkg, filepath.FromSlash(rel))) {
			return "pkg/" + rel, nil
		}

		if name, ok := binProgram(filepath.Join(tmp, "bin"), path.Base(rel)); ok {
			return "bin/" + name, nil
		}

		return "", fmt.Errorf("it runs %s, which the package does not hold", rel)
	}, func(rel string) (string, error) { return "pkg/" + rel, nil })
	if err != nil {
		return Realized{}, err
	}

	meta, err := toml.Marshal(Meta{
		Name:      m.Package.Name,
		Version:   m.Version.Value,
		Platform:  p.String(),
		URL:       a.URL,
		SHA256:    a.SHA256,
		Launchers: apps,
		Services:  m.ServicesFor(p),
		DepDLLs:   depDLLs,
	})
	if err != nil {
		return Realized{}, fmt.Errorf("write %s: %w", metaFile, err)
	}

	tree, err := writeTree(tmp)
	if err != nil {
		return Realized{}, err
	}

	// The meta file marks the path complete, so it and the names in the folder
	// reach the disk before the rename publishes them.
	if err := writeOwn(tmp, metaFile, meta, 0o644); err != nil {
		return Realized{}, fmt.Errorf("write %s: %w", metaFile, err)
	}

	durable.SyncDir(tmp)

	// What a delete that stopped halfway left is no package.
	if exists(final) && !complete(final) {
		if err := s.Remove(final); err != nil {
			return Realized{}, err
		}
	}

	// Another install of the same package may have put it there first.
	if err := os.Rename(tmp, final); err != nil {
		if !complete(final) {
			return Realized{}, fmt.Errorf("move package into store: %w", err)
		}

		return realized, nil
	}

	durable.SyncDir(s.dir)

	// A store path that shares nothing still works, and gc shares it later.
	s.shareNew(final, tree)

	if err := freeze(final); err != nil {
		return Realized{}, fmt.Errorf("make %s read-only: %w", filepath.Base(final), err)
	}

	return realized, nil
}

// generateArtifactCompletions runs the artifact's completions command in the
// unpacked package under tmp, with the package's own bin first on PATH, and
// writes the files under tmp/share/completions. The wraps in tmp/bin run files
// at the package's store path, which does not exist yet. So oku writes wraps
// that run the files in tmp, and puts them first on PATH.
func (s *Store) generateArtifactCompletions(
	ctx context.Context,
	m *manifest.Manifest,
	a manifest.Artifact,
	p platform.Platform,
	deps []Dep,
	tmp string,
) (string, error) {
	work, err := tempdir.Dir("completions")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)

	for _, dir := range []string{filepath.Join(work, "home"), filepath.Join(work, "tmp")} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			return "", err
		}
	}

	wraps := filepath.Join(work, "bin")
	if err := writeWrappers(wraps, tmp, tmp, m, a, p, deps); err != nil {
		return "", err
	}

	if p.OS == "windows" {
		if err := placeShims(wraps, a.Wrap); err != nil {
			return "", err
		}
	}

	systemDirs, env := hostEnv(filepath.Join(work, "home"), filepath.Join(work, "tmp"))
	env = append(env, "PATH="+joinPaths(append([]string{wraps, filepath.Join(tmp, "bin")}, systemDirs...)))

	home, _ := os.UserHomeDir()
	box := sandbox.Spec{Home: home, Readable: []string{s.dir}, Writable: []string{tmp, work}}

	done := status.Start(ctx, "generating completions")
	defer done()

	return generateCompletions(ctx, a.Completions, filepath.Join(tmp, "pkg"), tmp, env, box, nil)
}

// placeShims puts a shim beside the spec of each wrap in bin. On Windows the
// profile makes the shim that runs a wrap, and the store holds none. A shim is a
// copy of oku.exe, never a link, since Windows refuses to delete a link to a
// program that is running.
func placeShims(bin string, wraps []manifest.Wrapper) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}

	for _, w := range wraps {
		if w.Path != "" {
			continue
		}

		if err := copyFile(self, filepath.Join(bin, w.Name)+".exe"); err != nil {
			return fmt.Errorf("bin %q: %w", w.Name, err)
		}
	}

	return nil
}

// vouched checks download, whose sha256 is digest, against the integrity value
// of a, the minisign key of m and the Sigstore signatures m names. It reports
// whether one of them vouched for the download, which then is not a first use,
// and the unix time in its minisign signature, or zero.
func (s *Store) vouched(
	ctx context.Context,
	m *manifest.Manifest,
	a manifest.Artifact,
	download, digest string,
) (bool, int64, error) {
	if a.Integrity != "" {
		if err := verifyIntegrity(download, a.Integrity); err != nil {
			os.Remove(download)

			return false, 0, fmt.Errorf("%s: %s: %w", m.Package.Name, a.URL, err)
		}
	}

	var signedAt int64

	// A cosign key signs the Sigstore signatures instead.
	minisigned := m.Package.SigningKey != "" && !manifest.CosignKey(m.Package.SigningKey)
	if minisigned {
		var err error
		if signedAt, err = s.verifySignature(ctx, m.Package.SigningKey, a.URL, m.Version.Value, download); err != nil {
			return false, 0, fmt.Errorf("%s: %w", m.Package.Name, err)
		}
	}

	signed := a.SigstoreBundle != "" || a.SigstoreSignature != "" || a.Provenance != "" || m.Package.Attestations
	if signed {
		if err := s.verifySigstore(ctx, m, a, digest); err != nil {
			os.Remove(download)

			return false, 0, fmt.Errorf("%s: %w", m.Package.Name, err)
		}
	}

	return a.Integrity != "" || minisigned || signed, signedAt, nil
}

// Pin returns the sha256 that oku.lock holds for artifact a of m, whether oku
// trusted a download for it, and the time of its minisign signature. It takes
// the first digest it finds in a.SHA256 and the file at a.SHA256URL. With
// neither it downloads a and checks it the way Realize does, and it unpacks
// nothing, so a may be for another platform. The result has no Path.
func (s *Store) Pin(
	ctx context.Context,
	m *manifest.Manifest,
	a manifest.Artifact,
) (Realized, error) {
	if a.SHA256 != "" {
		return Realized{SHA256: a.SHA256}, nil
	}

	if a.SHA256URL != "" {
		published, err := s.signedSHA256(ctx, m, a)

		return Realized{SHA256: published}, err
	}

	download, got, err := s.fetch(ctx, a.URL, "")
	if err != nil {
		return Realized{}, err
	}

	vouched, signedAt, err := s.vouched(ctx, m, a, download, got)

	return Realized{SHA256: got, FirstUse: !vouched, SignedAt: signedAt}, err
}

// pathFor names the store path of m. extra is the artifact digest, or "build"
// followed by the store paths of the deps the build links against.
func (s *Store) pathFor(m *manifest.Manifest, p platform.Platform, extra ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(
		append([]string{m.SHA256, m.Version.Value, p.String(), "artifact"}, extra...), "\n",
	)))

	return filepath.Join(s.dir, fmt.Sprintf(
		"%s-%s-%s", m.Package.Name, m.Version.Value, hex.EncodeToString(sum[:])[:16],
	))
}

// complete reports whether the store path at path holds a whole package. oku
// writes its meta file last, and deletes it first.
func complete(path string) bool {
	return exists(filepath.Join(path, metaFile))
}

func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// unpack fills <tmp>/pkg from the download. A download that is not an archive
// is the binary itself, compressed or not, and takes the name of the artifact's
// single bin entry. With a single wrapper instead, it keeps the name it has in
// the URL, so the wrapper can run it as {{pkg}}/<name>.
func unpack(download, tmp string, a manifest.Artifact) error {
	pkg := filepath.Join(tmp, "pkg")
	if err := os.Mkdir(pkg, 0o755); err != nil {
		return err
	}

	err := extract(download, pkg, a.Strip)
	if !errors.Is(err, errNotArchive) {
		return err
	}

	if len(a.Bin)+len(a.Wrap) != 1 || len(a.Man) > 0 || len(a.Completions.Paths) > 0 {
		return errors.New(
			"the download is a single file, so the artifact must list exactly one bin and nothing else",
		)
	}

	name := singleFileName(a.URL)
	if len(a.Bin) == 1 {
		name = a.Bin[0]
	}

	if !filepath.IsLocal(filepath.FromSlash(name)) {
		return fmt.Errorf("bin %q: the path is outside the package", name)
	}

	in, err := os.Open(download)
	if err != nil {
		return err
	}
	defer in.Close()

	binary, err := decompress(in)
	if err != nil {
		return err
	}

	buffered := bufio.NewReader(binary)

	head, err := buffered.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("decompress: %w", err)
	}

	if err := checkSingleFile(head, name, len(a.Wrap) == 1); err != nil {
		return err
	}

	var written atomic.Int64

	return writeNew(&unpackedReader{r: buffered, total: &written}, filepath.Join(pkg, filepath.FromSlash(name)))
}

// singleFileName names a download that is the program itself after the last
// part of its URL, without the suffix of a compression.
func singleFileName(url string) string {
	name := path.Base(url)

	for _, suffix := range []string{".gz", ".xz", ".bz2", ".zst"} {
		name = strings.TrimSuffix(name, suffix)
	}

	return name
}

var manSectionRe = regexp.MustCompile(`\.([1-9])[a-z]*(\.gz)?$`)

// reuse returns a package that is in the store already. A package that an older
// oku unpacked has no spec beside the links in its bin, so this writes the ones
// that are missing. It downloads nothing.
func reuse(r Realized, a manifest.Artifact, goos string) (Realized, error) {
	if err := nameRealFiles(filepath.Join(r.Path, "bin"), r.Path, a, goos); err != nil {
		return Realized{}, err
	}

	return r, nil
}

// nameRealFiles writes the spec that names each program's file in the download,
// beside the link to that file in bin. A Windows user who may not create
// symlinks gets a copy in bin instead of a link, and Windows then looks for the
// program's DLLs beside the copy. The shim reads this spec and starts the file
// in the download, where the DLLs are. dir is the bin that holds the links,
// either in the unpack or in the store. prefix is where the package ends up. A
// spec that is there already stays, such as the one a wrapper wrote.
func nameRealFiles(dir, prefix string, a manifest.Artifact, goos string) error {
	if goos != "windows" {
		return nil
	}

	for _, bin := range binEntries(a) {
		entry, name := bin[0], bin[1]
		if !strings.EqualFold(path.Ext(entry), ".exe") {
			continue
		}

		link := filepath.Join(dir, name)
		if shim.Has(link) {
			continue
		}

		spec := shim.Spec{Target: filepath.Join(prefix, "pkg", filepath.FromSlash(entry))}
		if err := shim.Write(link, spec); err != nil {
			return fmt.Errorf("bin %q: %w", entry, err)
		}
	}

	return nil
}

// binEntries pairs each program of the artifact with the name it takes in bin.
func binEntries(a manifest.Artifact) [][2]string {
	bins := make([][2]string, 0, len(a.Bin)+len(a.Wrap))
	for _, entry := range a.Bin {
		bins = append(bins, [2]string{entry, path.Base(entry)})
	}

	// A table with a path exposes the file under the table's name.
	for _, w := range a.Wrap {
		if w.Path != "" {
			bins = append(bins, [2]string{w.Path, w.Name})
		}
	}

	return bins
}

// linkOutputs links the artifact's outputs from <tmp>/pkg into <tmp>/bin and
// <tmp>/share. Links are relative so they still resolve after the move into the
// store, which is at final. goos is the platform the package installs for.
func linkOutputs(tmp, final string, a manifest.Artifact, goos string) error {
	for _, bin := range binEntries(a) {
		entry, name := bin[0], bin[1]
		if err := link(tmp, entry, path.Join("bin", name)); err != nil {
			return fmt.Errorf("bin %q: %w", entry, err)
		}

		if err := os.Chmod(
			filepath.Join(tmp, "pkg", filepath.FromSlash(entry)),
			0o755,
		); err != nil {
			return fmt.Errorf("bin %q: %w", entry, err)
		}
	}

	if err := nameRealFiles(filepath.Join(tmp, "bin"), final, a, goos); err != nil {
		return err
	}

	mans, err := expandGlobs(filepath.Join(tmp, "pkg"), "man", a.Man)
	if err != nil {
		return err
	}

	for _, entry := range mans {
		section := manSectionRe.FindStringSubmatch(entry)
		if section == nil {
			return fmt.Errorf("man %q: the file name has no section such as .1", entry)
		}

		dest := path.Join("share", "man", "man"+section[1], path.Base(entry))
		if err := link(tmp, entry, dest); err != nil {
			return fmt.Errorf("man %q: %w", entry, err)
		}
	}

	completions, err := completionPaths(a.Completions, filepath.Join(tmp, "pkg"))
	if err != nil {
		return err
	}

	for _, shell := range slices.Sorted(maps.Keys(completions)) {
		entry := completions[shell]
		if err := link(tmp, entry, completionDest(shell, entry)); err != nil {
			return fmt.Errorf("completions.%s %q: %w", shell, entry, err)
		}
	}

	// A build that depends on this package looks in these three directories.
	for _, out := range []struct {
		dir     string
		entries []string
	}{{"lib", a.Lib}, {"include", a.Include}, {"share", a.Share}} {
		for _, entry := range out.entries {
			if err := linkAny(tmp, entry, path.Join(out.dir, path.Base(entry))); err != nil {
				return fmt.Errorf("%s %q: %w", out.dir, entry, err)
			}
		}
	}

	fonts, err := expandGlobs(filepath.Join(tmp, "pkg"), "font", a.Font)
	if err != nil {
		return err
	}

	for _, entry := range fonts {
		if err := link(tmp, entry, path.Join("fonts", path.Base(entry))); err != nil {
			return fmt.Errorf("font %q: %w", entry, err)
		}
	}

	for _, entry := range a.App {
		if !entry.Bundle() {
			continue
		}

		if err := linkDir(tmp, entry.Path, path.Join("apps", path.Base(entry.Path))); err != nil {
			return fmt.Errorf("app %q: %w", entry.Path, err)
		}
	}

	return nil
}

// expandGlobs replaces each entry that holds "*", "?" or "**" with the files
// under root it matches, sorted, and keeps a literal entry as it is. "*" and "?"
// match within one path segment, and "**" matches any number of segments, so a
// font family that ships dozens of files needs one line. Field names the
// manifest key for the error.
func expandGlobs(root, field string, entries []string) ([]string, error) {
	var out []string

	for _, entry := range entries {
		if !strings.ContainsAny(entry, "*?") {
			out = append(out, entry)

			continue
		}

		pattern := strings.Split(entry, "/")
		for _, segment := range pattern {
			if _, err := path.Match(segment, ""); err != nil {
				return nil, fmt.Errorf("%s %q is not a valid pattern", field, entry)
			}
		}

		var matched []string

		err := filepath.WalkDir(root, func(file string, info fs.DirEntry, err error) error {
			if err != nil || !info.Type().IsRegular() {
				return err
			}

			rel, err := filepath.Rel(root, file)
			if err != nil {
				return err
			}

			rel = filepath.ToSlash(rel)
			if matchSegments(pattern, strings.Split(rel, "/")) {
				matched = append(matched, rel)
			}

			return nil
		})
		if err != nil {
			return nil, err
		}

		if len(matched) == 0 {
			return nil, fmt.Errorf("%s %q matches no file in the package", field, entry)
		}

		slices.Sort(matched)

		out = append(out, matched...)
	}

	return out, nil
}

// matchSegments matches a validated pattern against a path, segment by segment.
// "**" may stand for zero or more segments.
func matchSegments(pattern, segments []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			for skip := 0; skip <= len(segments); skip++ {
				if matchSegments(pattern[1:], segments[skip:]) {
					return true
				}
			}

			return false
		}

		if len(segments) == 0 {
			return false
		}

		if ok, _ := path.Match(pattern[0], segments[0]); !ok {
			return false
		}

		pattern, segments = pattern[1:], segments[1:]
	}

	return len(segments) == 0
}

// linkAny links a file or a whole directory, such as include/webp.
func linkAny(tmp, entry, dest string) error {
	if !filepath.IsLocal(filepath.FromSlash(entry)) {
		return errors.New("the path is outside the package")
	}

	info, err := os.Stat(filepath.Join(tmp, "pkg", filepath.FromSlash(entry)))
	if err != nil {
		return errors.New("no such file or directory in the package")
	}

	if info.IsDir() {
		return linkDir(tmp, entry, dest)
	}

	return link(tmp, entry, dest)
}

// linkDir is link for a directory, which is what a macOS app bundle is.
func linkDir(tmp, entry, dest string) error {
	if !filepath.IsLocal(filepath.FromSlash(entry)) {
		return errors.New("the path is outside the package")
	}

	source := filepath.Join(tmp, "pkg", filepath.FromSlash(entry))

	info, err := os.Stat(source)
	if err != nil || !info.IsDir() {
		return errors.New("no such directory in the package")
	}

	destPath := filepath.Join(tmp, filepath.FromSlash(dest))
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}

	rel, err := filepath.Rel(filepath.Dir(destPath), source)
	if err != nil {
		return err
	}

	err = os.Symlink(rel, destPath)
	if err == nil || errors.Is(err, os.ErrExist) || runtime.GOOS != "windows" {
		return err
	}

	// Windows refuses a symlink without developer mode, so the directory is copied.
	return filepath.WalkDir(source, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		inside, err := filepath.Rel(source, file)
		if err != nil {
			return err
		}

		return copyFile(file, filepath.Join(destPath, inside))
	})
}

// link makes <tmp>/<dest> point at <tmp>/pkg/<entry>. It copies the file where
// the OS refuses symlinks, which Windows does without developer mode.
func link(tmp, entry, dest string) error {
	if !filepath.IsLocal(filepath.FromSlash(entry)) {
		return errors.New("the path is outside the package")
	}

	source := filepath.Join(tmp, "pkg", filepath.FromSlash(entry))

	info, err := os.Stat(source)
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("no such file in the package")
	}

	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return errors.New("not a regular file")
	}

	destPath := filepath.Join(tmp, filepath.FromSlash(dest))
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}

	rel, err := filepath.Rel(filepath.Dir(destPath), source)
	if err != nil {
		return err
	}

	if err := os.Symlink(rel, destPath); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("two outputs are both named %s", path.Base(dest))
		}

		return copyFile(source, destPath)
	}

	return nil
}

func copyFile(source, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}

	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	return writeNew(in, dest)
}

// writeNew writes in to the new file dest.
func writeNew(in io.Reader, dest string) error {
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o755)
	if err != nil {
		return err
	}

	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}

	return err
}

// Unreferenced returns the store paths that are not in keep, with the bytes
// that deleting them frees. A file that a kept store path shares frees nothing,
// and a file that several of them share counts once. The caller holds the lock
// of the busy package, so a temporary directory is left over from an install
// that was killed.
func (s *Store) Unreferenced(keep map[string]bool) (map[string]int64, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read store: %w", err)
	}

	var unused []string

	kept := map[string]bool{}

	for _, entry := range entries {
		path := filepath.Join(s.dir, entry.Name())
		if !entry.IsDir() || entry.Name() == LinksDir {
			continue
		}

		// A rebuild that a crash interrupted moved the old build to <path>.old. The
		// next install of the package moves it back.
		if !keep[path] && !keep[strings.TrimSuffix(path, ".old")] {
			unused = append(unused, path)

			continue
		}

		files, err := s.SharedFiles(path)
		if err != nil {
			return nil, err
		}

		for _, f := range files {
			kept[f.Key] = true
		}
	}

	found := map[string]int64{}

	for _, path := range unused {
		files, err := s.SharedFiles(path)
		if err != nil {
			return nil, err
		}

		var size int64

		err = filepath.WalkDir(path, func(file string, item fs.DirEntry, err error) error {
			if err != nil || item.IsDir() {
				return err
			}

			rel, err := filepath.Rel(path, file)
			if err != nil {
				return err
			}

			if f, ok := files[filepath.ToSlash(rel)]; ok {
				if kept[f.Key] {
					return nil
				}

				kept[f.Key] = true
			}

			info, err := item.Info()
			if err != nil {
				return err
			}

			size += info.Size()

			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("measure %s: %w", path, err)
		}

		found[path] = size
	}

	return found, nil
}

// Tree unpacks the tar.gz of a repo's files that download returns into the
// store path name, and returns that path. It drops strip directories from each
// entry. A path that the store holds already is used as it is, with no
// download, because name is unique to the repo and the commit.
func (s *Store) Tree(name string, download func() ([]byte, int, error)) (string, error) {
	final := filepath.Join(s.dir, name)
	if exists(final) {
		return final, nil
	}

	archive, strip, err := download()
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return "", fmt.Errorf("create store: %w", err)
	}

	tmp, err := os.MkdirTemp(s.dir, ".tmp-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)

	src := filepath.Join(tmp, "archive.tar.gz")
	if err := os.WriteFile(src, archive, 0o600); err != nil {
		return "", err
	}

	files := filepath.Join(tmp, "files")
	if err := os.Mkdir(files, 0o755); err != nil {
		return "", err
	}

	if err := extract(src, files, strip); err != nil {
		return "", fmt.Errorf("unpack the files of %s: %w", name, err)
	}

	if err := os.Rename(files, final); err != nil {
		return "", err
	}

	return final, nil
}

// Dir is the directory that holds the store paths.
func (s *Store) Dir() string {
	return s.dir
}

// Holding returns the store path that file is in, or false for a file outside
// the store.
func (s *Store) Holding(file string) (string, bool) {
	rel, err := filepath.Rel(s.dir, file)
	if err != nil || !filepath.IsLocal(rel) {
		return "", false
	}

	top, _, _ := strings.Cut(filepath.ToSlash(rel), "/")

	return filepath.Join(s.dir, top), true
}

// Remove deletes one store path. It refuses a path outside the store.
func (s *Store) Remove(path string) error {
	if filepath.Dir(path) != s.dir {
		return fmt.Errorf("%s is not a store path", path)
	}

	// Where a running program keeps the path from moving aside, as on Windows,
	// the meta file goes first, so a delete that stops halfway leaves a path
	// that complete refuses. A read-only path keeps it, and moves aside.
	_ = os.Remove(filepath.Join(path, metaFile))

	// A program of the path may still run, from a generation that is gone.
	if err := trash.RemoveAside(path, filepath.Join(filepath.Dir(s.dir), "trash")); err != nil {
		return err
	}

	err := os.Remove(filepath.Join(s.dir, LinksDir, recordsDir, filepath.Base(path)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return err
}

// Inspect downloads url into the cache, unpacks it into a temporary directory
// and returns its regular files. A download that is not an archive is one
// executable file.
func (s *Store) Inspect(ctx context.Context, url string) ([]infer.File, error) {
	download, _, err := s.fetch(ctx, url, "")
	if err != nil {
		return nil, err
	}

	tmp, err := tempdir.Dir("inspect")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	err = extract(download, tmp, 0)
	if errors.Is(err, errNotArchive) {
		name := singleFileName(url)
		if err := checkHead(download, name); err != nil {
			return nil, err
		}

		return []infer.File{{
			Path: path.Base(url), Executable: true, GUI: windowsGUI(download), Setup: windowsSetup(download),
		}}, nil
	}

	if err != nil {
		return nil, err
	}

	var files []infer.File

	err = filepath.WalkDir(tmp, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(tmp, p)
		if err != nil {
			return err
		}

		file := infer.File{
			Path:       filepath.ToSlash(rel),
			Executable: info.Mode()&0o111 != 0 || strings.HasSuffix(p, ".exe"),
		}

		switch {
		case (strings.HasSuffix(p, ".desktop") || strings.HasSuffix(filepath.ToSlash(rel), ".app/Contents/Info.plist")) &&
			info.Size() < 1<<16:
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}

			file.Text = string(data)
		case strings.HasSuffix(strings.ToLower(p), ".exe"):
			file.GUI, file.Setup = windowsGUI(p), windowsSetup(p)
		}

		files = append(files, file)

		return nil
	})

	return files, err
}

// windowsGUI reports whether the file at p is a Windows program for the GUI
// subsystem, which opens no console. Its PE header says so.
func windowsGUI(p string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()

	head := make([]byte, 4096)
	n, _ := io.ReadFull(f, head)
	head = head[:n]

	if len(head) < 0x40 || string(head[:2]) != "MZ" {
		return false
	}

	// The optional header follows the 4-byte signature and the 20-byte file
	// header, and its subsystem field is at offset 68 in PE32 and PE32+.
	at := int(binary.LittleEndian.Uint32(head[0x3c:]))
	if at < 0 || at+24+70 > len(head) || string(head[at:at+4]) != "PE\x00\x00" {
		return false
	}

	const subsystemGUI = 2

	return binary.LittleEndian.Uint16(head[at+24+68:]) == subsystemGUI
}

// setupMarks are texts that the stub of an Inno Setup or NSIS setup program
// holds near its start.
var setupMarks = [][]byte{[]byte("Inno Setup Setup Data"), []byte("Nullsoft.NSIS.exehead")}

// windowsSetup reports whether the file at p is an Inno Setup or NSIS setup
// program, which installs the package when it runs and is not the package.
func windowsSetup(p string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()

	head := make([]byte, 2<<20)
	n, _ := io.ReadFull(f, head)
	head = head[:n]

	if !bytes.HasPrefix(head, []byte("MZ")) {
		return false
	}

	return slices.ContainsFunc(setupMarks, func(mark []byte) bool { return bytes.Contains(head, mark) })
}

// Hashes downloads url into the cache and returns the two digests a manifest
// can state for it: its sha256, and its sha512 as an integrity value.
func (s *Store) Hashes(ctx context.Context, url string) (string, string, error) {
	download, sum, err := s.fetch(ctx, url, "")
	if err != nil {
		return "", "", err
	}

	integrity, err := fileIntegrity(download)

	return sum, integrity, err
}

// Digest downloads url into the cache and returns its sha256.
func (s *Store) Digest(ctx context.Context, url string) (string, error) {
	_, sum, err := s.fetch(ctx, url, "")

	return sum, err
}

// ReadMeta reads the description of the package at storePath.
func ReadMeta(storePath string) (Meta, error) {
	var meta Meta

	data, err := os.ReadFile(filepath.Join(storePath, metaFile))
	if err != nil {
		return meta, err
	}

	return meta, toml.Unmarshal(data, &meta)
}

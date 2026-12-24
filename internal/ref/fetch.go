package ref

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/klauspost/compress/gzip"

	"github.com/y3owk1n/oku/internal/busy"
	"github.com/y3owk1n/oku/internal/forge"
	"github.com/y3owk1n/oku/internal/gitcmd"
	"github.com/y3owk1n/oku/internal/limit"
	"github.com/y3owk1n/oku/internal/netpolicy"
	"github.com/y3owk1n/oku/internal/status"
)

// maxManifest is the most bytes Fetch reads from a server.
const maxManifest = 1 << 20

// Fetcher reads manifests.
type Fetcher struct {
	HTTP *http.Client
	// Hosts opens the forge of a GitHub ref.
	Hosts forge.Hosts
	// GitCache holds the clones that Git refs read from.
	GitCache string
	// Found is the folder of records that say which path held a forge ref's file
	// at a full commit SHA, when it was not the first path oku tried.
	Found string
	// CheckPins refuses a pinned commit that is not on the default branch of its
	// repo. oku only pins commits of that branch itself.
	CheckPins bool
}

// Fetched is a file plus where it came from.
type Fetched struct {
	Data []byte
	// Commit is empty for File and HTTP refs.
	Commit string
	// Path is the file Fetch read. It is a local path, a URL, or a path inside the
	// repository.
	Path string
}

// ErrNotFound reports that the file a ref or path names does not exist.
var ErrNotFound = errors.New("not found")

// NewFetcher returns a Fetcher that clones under cacheDir, keeps the answers of
// forge APIs there, and connects only where net allows. Its requests go
// through transport, which must follow net.
func NewFetcher(cacheDir string, net netpolicy.Policy, transport http.RoundTripper) *Fetcher {
	return &Fetcher{
		HTTP: &http.Client{Transport: transport, CheckRedirect: forge.CheckRedirect},
		Hosts: forge.Hosts{
			HTTP:    forge.Revalidating(filepath.Join(cacheDir, "api"), transport),
			Answers: filepath.Join(cacheDir, "api"),
			Net:     net,
		},
		GitCache: filepath.Join(cacheDir, "git"),
		// gc ages these records with the answers.
		Found: filepath.Join(cacheDir, "api"),
	}
}

// file reads one manifest file from a forge.
func file(ctx context.Context, host forge.Forge, repo, commit, path string) ([]byte, error) {
	data, err := host.File(ctx, repo, commit, path)
	if errors.Is(err, forge.ErrNotFound) {
		return nil, ErrNotFound
	}

	if err == nil && len(data) > maxManifest {
		return nil, fmt.Errorf("response is larger than %d bytes", maxManifest)
	}

	return data, err
}

// Fetch reads the file r points at as a t. A non-empty commit pins GitHub and
// Git refs to it. An empty commit means the default branch's newest commit.
func (f *Fetcher) Fetch(ctx context.Context, r Ref, commit string, t Target) (Fetched, error) {
	if r.Kind != File {
		defer status.Start(ctx, "reading %s", r)()
	}

	switch r.Kind {
	case File:
		data, err := os.ReadFile(r.Location)
		if errors.Is(err, fs.ErrNotExist) {
			return Fetched{}, fmt.Errorf("read %s: %w", r.Location, ErrNotFound)
		}

		if err != nil {
			return Fetched{}, fmt.Errorf("read %s: %w", r.Location, err)
		}

		return Fetched{Data: data, Path: r.Location}, nil
	case HTTP:
		data, err := f.get(ctx, r.Location)
		if err != nil {
			return Fetched{}, fmt.Errorf("fetch %s: %w", r.Location, err)
		}

		return Fetched{Data: data, Path: r.Location}, nil
	case Forge:
		return f.fetchForge(ctx, r, commit, t)
	case NPM, PyPI, Go, Cargo, Cask, Scoop, Aqua, Winget:
		return Fetched{}, fmt.Errorf(
			"%s: a package of a registry holds no %s: %w",
			r,
			t.Default,
			ErrNotFound,
		)
	default:
		return f.fetchGit(ctx, r, commit, t)
	}
}

func (f *Fetcher) fetchForge(
	ctx context.Context,
	r Ref,
	commit string,
	t Target,
) (Fetched, error) {
	host, repo, err := f.Hosts.Open(r.Scheme, r.Location)
	if err != nil {
		return Fetched{}, err
	}

	if commit == "" {
		// A repo that is not there has no release either, so oku says so and
		// does not go on to infer a manifest.
		commit, err = host.Head(ctx, repo)

		switch {
		case errors.Is(err, forge.ErrNotFound):
			return Fetched{}, fmt.Errorf(
				"%s: there is no repo at %s\n"+
					"check the name, and for a private repo set the token of its host, such as GITHUB_TOKEN",
				r, host.Home(repo),
			)
		case err != nil:
			return Fetched{}, fmt.Errorf("resolve %s: %w", r, err)
		}

		f.pinned(r, commit)
	} else if err := f.checkPin(ctx, r, commit); err != nil {
		return Fetched{}, err
	}

	paths := t.paths(r.Fragment)
	record := f.found(r, commit, paths)

	// The commit names the same files every time, so the path that held the file
	// before holds it again, and the paths before it are still missing.
	if at, err := os.ReadFile(record); err == nil && slices.Contains(paths, string(at)) {
		paths = []string{string(at)}

		// gc goes by the time on the record, as it does for an answer.
		now := time.Now()
		_ = os.Chtimes(record, now, now)
	}

	for i, path := range paths {
		data, err := file(ctx, host, repo, commit, path)
		if errors.Is(err, ErrNotFound) {
			continue
		}

		if err != nil {
			return Fetched{}, fmt.Errorf("fetch %s: %w", r, err)
		}

		// A record only saves requests, so a failed write is not an error. A torn
		// record names none of the paths, so the next lookup tries them all.
		if i > 0 && record != "" && os.MkdirAll(f.Found, 0o755) == nil {
			_ = os.WriteFile(record, []byte(path), 0o644)
		}

		return Fetched{Data: data, Commit: commit, Path: path}, nil
	}

	return Fetched{Commit: commit}, fmt.Errorf(
		"%s: no %s at commit %s: %w",
		r, strings.Join(t.paths(r.Fragment), " or "), commit, ErrNotFound,
	)
}

// found returns the file that records which of paths holds the file of r at
// commit, or "" when commit can name other files later.
func (f *Fetcher) found(r Ref, commit string, paths []string) string {
	if f.Found == "" || len(paths) < 2 || !forge.FullSHA(commit) {
		return ""
	}

	sum := sha256.Sum256([]byte(strings.Join(append([]string{r.Scheme, r.Location, commit}, paths...), "\n")))

	return filepath.Join(f.Found, "path-"+hex.EncodeToString(sum[:]))
}

// paths lists where a Forge ref's file may be, in lookup order.
func (t Target) paths(name string) []string {
	switch {
	case name == "":
		return []string{t.Default}
	case isPath(name):
		return []string{name}
	}

	return []string{name + ".toml", t.Dir + "/" + name + ".toml"}
}

// notFound turns a forge's missing file or repo into ErrNotFound.
func notFound(err error) error {
	if errors.Is(err, forge.ErrNotFound) {
		return ErrNotFound
	}

	return err
}

func (f *Fetcher) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "oku")

	resp, err := f.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, ErrNotFound
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("server returned %s", resp.Status)
	}

	return limit.Read(resp.Body, maxManifest)
}

// clones holds a lock for each clone in the cache, by the location of its ref.
var clones sync.Map

// lockClone waits until no other fetch, in this or another oku process, uses
// the clone of r, and returns the function that releases it. Two refs into one
// repository share a clone, and each checks out its commit.
func (f *Fetcher) lockClone(ctx context.Context, r Ref) (func(), error) {
	mu, _ := clones.LoadOrStore(r.Location, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()

	// The lock is beside the clone, so it stays when checkout removes the clone.
	stop := func() {}
	release, err := busy.LockFile(ctx, f.cloneDir(r)+".busy", func(int) {
		stop = status.Start(ctx, "waiting for another oku process to fetch %s", r.Location)
	})
	stop()

	if err != nil {
		mu.(*sync.Mutex).Unlock()

		return nil, err
	}

	return func() {
		release()
		mu.(*sync.Mutex).Unlock()
	}, nil
}

// cloneDir is where the cache keeps the clone of r.
func (f *Fetcher) cloneDir(r Ref) string {
	sum := sha256.Sum256([]byte(r.Location))

	return filepath.Join(f.GitCache, hex.EncodeToString(sum[:])[:16])
}

// fetchGit reads the file from a shallow clone kept in the cache. It needs
// the git binary, because git hosts share no HTTP API.
func (f *Fetcher) fetchGit(
	ctx context.Context,
	r Ref,
	commit string,
	t Target,
) (Fetched, error) {
	release, err := f.lockClone(ctx, r)
	if err != nil {
		return Fetched{}, err
	}
	defer release()

	if commit != "" {
		if err := f.checkPin(ctx, r, commit); err != nil {
			return Fetched{}, err
		}
	}

	dir, head, err := f.checkout(ctx, r, commit)
	if err != nil {
		return Fetched{}, err
	}

	if commit == "" {
		f.pinned(r, head)
	}

	// A fragment is a path. fetchGit looks up a bare name, such as "ripgrep", the
	// way fetchForge does.
	paths := []string{r.Fragment}
	if !strings.ContainsAny(r.Fragment, "/.") {
		paths = t.paths(r.Fragment)
	}

	// os.Root refuses to follow a symlink in the repository that points outside it.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Fetched{}, err
	}
	defer root.Close()

	for _, path := range paths {
		data, err := root.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}

		if err != nil {
			return Fetched{}, fmt.Errorf("%s: read %s: %w", r, path, err)
		}

		return Fetched{Data: data, Commit: head, Path: path}, nil
	}

	return Fetched{}, fmt.Errorf("%s: no %s: %w", r, strings.Join(paths, " or "), ErrNotFound)
}

func git(ctx context.Context, dir string, args ...string) error {
	_, err := gitOutput(ctx, dir, args...)

	return err
}

func gitOutput(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := gitcmd.Command(ctx, append([]string{"-C", dir}, args...)...)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}

	return strings.TrimSpace(string(out)), nil
}

// FetchBeside reads the file next to an earlier result, at the same commit. name replaces the last element of got.Path.
func (f *Fetcher) FetchBeside(
	ctx context.Context,
	r Ref,
	got Fetched,
	name string,
) (Fetched, error) {
	at := got.Path[:strings.LastIndexAny(got.Path, `/\\`)+1] + name

	switch r.Kind {
	case File, HTTP:
		r.Location = at
	case Forge:
		host, repo, err := f.Hosts.Open(r.Scheme, r.Location)
		if err != nil {
			return Fetched{}, err
		}

		data, err := file(ctx, host, repo, got.Commit, at)
		if err != nil {
			return Fetched{}, fmt.Errorf("fetch %s: %w", at, err)
		}

		return Fetched{Data: data, Commit: got.Commit, Path: at}, nil
	default:
		r.Fragment = at
	}

	return f.Fetch(ctx, r, got.Commit, Target{Default: at})
}

// Archive returns the files of the repo of r at commit as a tar.gz, and how
// many directories are above them in it.
func (f *Fetcher) Archive(ctx context.Context, r Ref, commit string) ([]byte, int, error) {
	defer status.Start(ctx, "downloading the files of %s", r.Location)()

	switch r.Kind {
	case Forge:
		host, repo, err := f.Hosts.Open(r.Scheme, r.Location)
		if err != nil {
			return nil, 0, err
		}

		data, err := host.Archive(ctx, repo, commit)
		if err != nil {
			return nil, 0, fmt.Errorf("download the files of %s: %w", r, notFound(err))
		}

		// A forge puts the files under one directory named after the repo.
		return data, 1, nil
	case Git:
		release, err := f.lockClone(ctx, r)
		if err != nil {
			return nil, 0, err
		}
		defer release()

		dir, _, err := f.checkout(ctx, r, commit)
		if err != nil {
			return nil, 0, err
		}

		cmd := gitcmd.SourceCommand(ctx, r.Location, "-C", dir, "archive", "--format=tar.gz", "HEAD")

		data, err := cmd.Output()
		if err != nil {
			var stderr string
			if exit, ok := errors.AsType[*exec.ExitError](err); ok {
				stderr = ": " + strings.TrimSpace(string(exit.Stderr))
			}

			return nil, 0, fmt.Errorf("%s: git archive: %w%s", r, err, stderr)
		}

		return data, 0, nil
	default:
		return nil, 0, fmt.Errorf("%s: only a repo has files oku can download", r)
	}
}

// checkout fetches one commit of a git ref into the cache and returns the
// directory and the commit. The caller holds the clone with lockClone.
func (f *Fetcher) checkout(ctx context.Context, r Ref, commit string) (string, string, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return "", "", fmt.Errorf("%s: git+ refs need git on PATH", r)
	}

	if err := f.Hosts.Net.CheckURL(ctx, r.Location); err != nil {
		return "", "", fmt.Errorf("fetch %s: %w", r, err)
	}

	dir := f.cloneDir(r)

	head, err := fetchInto(ctx, dir, r, commit)

	// One oku process at a time holds the clone, so a lock file in it is from a
	// killed git. The clone is only a cache, so oku fetches it again.
	if err != nil && strings.Contains(err.Error(), "Another git process seems to be running") {
		if err := os.RemoveAll(dir); err != nil {
			return "", "", err
		}

		head, err = fetchInto(ctx, dir, r, commit)
	}

	if err != nil {
		return "", "", err
	}

	return dir, head, nil
}

// fetchInto fetches commit of r into the clone at dir and returns the commit.
func fetchInto(ctx context.Context, dir string, r Ref, commit string) (string, error) {
	if _, err := os.Stat(filepath.Join(dir, ".git")); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}

		if err := git(ctx, dir, "init", "--quiet"); err != nil {
			return "", err
		}
	}

	target := commit
	if target == "" {
		target = "HEAD"
	}

	// A clone that already holds the commit needs nothing from the host. A
	// short SHA could name another commit once the repo grows, so oku fetches
	// for it.
	if forge.FullSHA(commit) {
		if git(ctx, dir, "cat-file", "-e", commit+"^{commit}") == nil &&
			git(ctx, dir, "checkout", "--quiet", "--force", commit) == nil {
			return commit, nil
		}
	}

	if err := git(
		ctx,
		dir,
		"fetch",
		"--quiet",
		"--depth",
		"1",
		"--",
		r.Location,
		target,
	); err != nil {
		// A host answers a repo that does not exist with a login prompt, which git
		// cannot show here.
		if msg := err.Error(); strings.Contains(msg, "could not read Username") ||
			strings.Contains(msg, "Repository not found") ||
			strings.Contains(msg, "does not appear to be a git repository") {
			return "", fmt.Errorf("fetch %s: no such repo, or git cannot read it without a login: %w", r, err)
		}

		return "", fmt.Errorf("fetch %s: %w", r, err)
	}

	if err := git(ctx, dir, "checkout", "--quiet", "--force", "FETCH_HEAD"); err != nil {
		return "", fmt.Errorf("fetch %s: %w", r, err)
	}

	head, err := gitOutput(ctx, dir, "rev-parse", "HEAD")
	if err != nil {
		return "", fmt.Errorf("fetch %s: %w", r, err)
	}

	return head, nil
}

// ListManifests returns the manifest files of the collection at r, keyed by
// package name. A collection keeps them as "<name>.toml" at its root or under
// "packages/". A URL cannot be listed.
func (f *Fetcher) ListManifests(ctx context.Context, r Ref) (map[string][]byte, error) {
	if r.Kind != File {
		defer status.Start(ctx, "reading the packages of %s", r)()
	}

	switch r.Kind {
	case File:
		return readCollection(r.Location, false)
	case Git:
		dir, _, err := f.checkout(ctx, r, "")
		if err != nil {
			return nil, err
		}

		return readCollection(dir, true)
	case Forge:
		return f.listForge(ctx, r)
	default:
		return nil, fmt.Errorf("%s: a URL cannot be listed, so it cannot be searched", r)
	}
}

// readCollection reads the manifests of the collection in dir. For a clone,
// confine is true: a file of the repo can be a link to any file of this
// machine, and an os.Root stops the read at the repo. A folder of the user's
// own may link where it likes.
func readCollection(dir string, confine bool) (map[string][]byte, error) {
	found := map[string][]byte{}

	read := os.ReadFile
	if confine {
		root, err := os.OpenRoot(dir)
		if err != nil {
			return nil, err
		}
		defer root.Close()

		read = func(path string) ([]byte, error) {
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return nil, err
			}

			data, err := root.ReadFile(rel)
			if err != nil {
				return nil, fmt.Errorf("%s is a link out of the repository, or unreadable: %w", filepath.ToSlash(rel), err)
			}

			return data, nil
		}
	}

	for _, sub := range []string{Manifest.Dir, ""} {
		paths, err := filepath.Glob(filepath.Join(dir, sub, "*.toml"))
		if err != nil {
			return nil, err
		}

		for _, path := range paths {
			data, err := read(path)
			if err != nil {
				return nil, err
			}

			found[strings.TrimSuffix(filepath.Base(path), ".toml")] = data
		}
	}

	return found, nil
}

// listForge reads a collection from its archive, so it costs one request
// however many manifests the collection holds.
func (f *Fetcher) listForge(ctx context.Context, r Ref) (map[string][]byte, error) {
	host, repo, err := f.Hosts.Open(r.Scheme, r.Location)
	if err != nil {
		return nil, err
	}

	commit, err := host.Head(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", r, notFound(err))
	}

	archive, err := host.Archive(ctx, repo, commit)
	if errors.Is(err, forge.ErrTooLarge) {
		// A repo that holds more than its manifests may be too large to download in
		// one answer. Reading it file by file is slow, but it works.
		return f.listForgeFiles(ctx, r, host, repo, commit)
	}

	if err != nil {
		return nil, fmt.Errorf("download the files of %s: %w", r, notFound(err))
	}

	found, err := manifestsIn(archive)
	if err != nil {
		return nil, fmt.Errorf("read the files of %s: %w", r, err)
	}

	return found, nil
}

// maxCollection is the most an archive unpacks to. A collection of manifests is
// far smaller, and an archive that claims more is not worth reading.
const maxCollection = 256 << 20

// manifestsIn returns the manifests of a collection's tar.gz, keyed by package
// name. It passes over a file too large to be a manifest, the way search passes
// over a TOML file that holds no manifest.
func manifestsIn(archive []byte) (map[string][]byte, error) {
	zipped, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	defer func() { _ = zipped.Close() }()

	found := map[string][]byte{}
	entries := tar.NewReader(io.LimitReader(zipped, maxCollection))

	for {
		head, err := entries.Next()
		if errors.Is(err, io.EOF) {
			return found, nil
		}

		if err != nil {
			return nil, err
		}

		if head.Typeflag != tar.TypeReg || head.Size > maxManifest {
			continue
		}

		// A forge wraps the files of a repo in one directory named after it. That
		// directory is not part of the paths a collection uses.
		_, at, _ := strings.Cut(path.Clean(head.Name), "/")

		dir, name := path.Split(at)
		if !strings.HasSuffix(name, ".toml") || dir != "" && dir != Manifest.Dir+"/" {
			continue
		}

		data, err := io.ReadAll(entries)
		if err != nil {
			return nil, err
		}

		name = strings.TrimSuffix(name, ".toml")
		if _, taken := found[name]; !taken || dir == "" {
			found[name] = data
		}
	}
}

// listForgeFiles reads a collection one manifest at a time, which costs one
// request for the file list and one for each manifest.
func (f *Fetcher) listForgeFiles(
	ctx context.Context,
	r Ref,
	host forge.Forge,
	repo, commit string,
) (map[string][]byte, error) {
	paths, err := host.Files(ctx, repo, commit)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", r, notFound(err))
	}

	found := map[string][]byte{}

	for _, at := range paths {
		dir, name := path.Split(at)
		if !strings.HasSuffix(name, ".toml") || dir != "" && dir != Manifest.Dir+"/" {
			continue
		}

		data, err := file(ctx, host, repo, commit, at)
		if err != nil {
			return nil, fmt.Errorf("fetch %s: %w", at, err)
		}

		name = strings.TrimSuffix(name, ".toml")
		if _, taken := found[name]; !taken || dir == "" {
			found[name] = data
		}
	}

	return found, nil
}

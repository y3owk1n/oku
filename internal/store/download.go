package store

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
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
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/y3owk1n/oku/internal/forge"
	"github.com/y3owk1n/oku/internal/limit"
	"github.com/y3owk1n/oku/internal/status"
)

// recentDownload is how long fetch trusts that a url still serves the bytes it
// served last time, when the caller has no digest to ask for.
const recentDownload = 24 * time.Hour

// fetch downloads url into the cache and returns the file's path and digest. It
// names the file after its digest and reuses an earlier download that still
// verifies. With a wantSHA it deletes a download whose digest differs. With an
// empty wantSHA it accepts the download, and the caller pins the digest.
func (s *Store) fetch(ctx context.Context, url, wantSHA string) (string, string, error) {
	return s.download(ctx, url, wantSHA, true)
}

// downloads holds the downloads that are running. Two packages of one sync may
// need the same file, such as go as a package and as the runtime of a go:
// package.
var downloads singleflight.Group

// downloaded is the file a download wrote and its digest.
type downloaded struct{ path, sha string }

// download does the work of fetch. With reuseRecent false it ignores the digest
// that an earlier download of url gave, which a url whose bytes change needs.
// Calls with the same arguments at once share one download.
func (s *Store) download(
	ctx context.Context,
	url, wantSHA string,
	reuseRecent bool,
) (string, string, error) {
	// A login can make a private file readable, so the login is part of the key.
	key := strings.Join([]string{s.cache, url, wantSHA, strconv.FormatBool(reuseRecent), s.auth.For(url)}, "\n")

	got, err, _ := downloads.Do(key, func() (any, error) {
		path, sha, err := s.downloadOnce(ctx, url, wantSHA, reuseRecent)

		return downloaded{path, sha}, err
	})
	file := got.(downloaded)

	return file.path, file.sha, err
}

// downloadOnce finds url in the cache or downloads it there.
func (s *Store) downloadOnce(
	ctx context.Context,
	url, wantSHA string,
	reuseRecent bool,
) (string, string, error) {
	dir := filepath.Join(s.cache, "downloads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", fmt.Errorf("create download cache: %w", err)
	}

	// A run that stops before it writes the lock records no digest, so fetch
	// uses the digest that a recent download of the same url gave.
	recent := filepath.Join(dir, "by-url", fmt.Sprintf("%x", sha256.Sum256([]byte(url))))

	cached := wantSHA
	if info, err := os.Stat(recent); reuseRecent && cached == "" && err == nil &&
		time.Since(info.ModTime()) < recentDownload {
		data, _ := os.ReadFile(recent)
		cached = strings.TrimSpace(string(data))
	}

	if cached != "" {
		dest := filepath.Join(dir, cached)
		if got, err := fileSHA256(dest); err == nil && got == cached {
			// The age of the file says when an install last used it, which is what
			// gc goes by.
			_ = touch(dest)

			return dest, cached, nil
		}
	}

	defer status.Start(ctx, "downloading %s", url)()

	tmp, err := os.CreateTemp(dir, ".partial-*")
	if err != nil {
		return "", "", fmt.Errorf("download %s: %w", url, err)
	}
	defer os.Remove(tmp.Name())

	got, err := s.saveTo(ctx, url, tmp)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		return "", "", fmt.Errorf("download %s: %w", url, err)
	}

	if wantSHA != "" && got != wantSHA {
		return "", "", fmt.Errorf(
			"checksum mismatch for %s: expected %s, download is %s",
			url, wantSHA, got,
		)
	}

	// Two urls may serve the same file, and another package may be unpacking it.
	// On Windows an open of a file fails while a rename onto it runs, and the
	// rename fails while the file is open. The file's name is its digest, so a
	// file there that verifies holds the same bytes, and oku uses it.
	dest := filepath.Join(dir, got)
	if have, err := fileSHA256(dest); err == nil && have == got {
		_ = touch(dest)
	} else if err := os.Rename(tmp.Name(), dest); err != nil {
		if have, shaErr := fileSHA256(dest); shaErr != nil || have != got {
			return "", "", fmt.Errorf("download %s: %w", url, err)
		}
	}

	// The index only avoids a later download, so fetch ignores a failed write.
	if os.MkdirAll(filepath.Dir(recent), 0o755) == nil {
		_ = os.WriteFile(recent, []byte(got+"\n"), 0o644)
	}

	return dest, got, nil
}

// DownloadRetention is how long a download that no install has used stays in the
// cache once a store path holds its unpacked content. The lock pins the digest of
// every download, so oku can fetch one again, and two days cover redoing
// yesterday's install without the network.
const DownloadRetention = 2 * 24 * time.Hour

// StaleDownloads returns the files of the download cache that no install needs,
// with their sizes: each download that no install has used for keepFor, each
// download whose digest is not in keep, the entries of the index by url, and
// partial downloads. It skips a file less than a day old, which may belong to a
// run that has not written its lock yet.
func (s *Store) StaleDownloads(keep map[string]bool, keepFor time.Duration) (map[string]int64, error) {
	dir := filepath.Join(s.cache, "downloads")
	stale := map[string]int64{}

	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil
		case err != nil:
			return err
		case entry.IsDir():
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		age := time.Since(info.ModTime())
		if age < recentDownload {
			return nil
		}

		inIndex := filepath.Dir(path) != dir
		if inIndex || !keep[entry.Name()] || age >= keepFor {
			stale[path] = info.Size()
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read download cache: %w", err)
	}

	return stale, nil
}

// Reachable reports an error when url serves no download, the error that a
// download of it would give. It reads none of the body.
func (s *Store) Reachable(ctx context.Context, url string) error {
	resp, err := s.get(ctx, url)
	if err != nil {
		return err
	}

	return resp.Body.Close()
}

func (s *Store) get(ctx context.Context, url string) (*http.Response, error) {
	resp, err := s.request(ctx, url, nil)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}

	return resp, nil
}

// request asks for url with the extra headers in ask. It returns an answer that
// has the file, or the part of it that a Range in ask names.
func (s *Store) request(ctx context.Context, url string, ask http.Header) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	maps.Copy(req.Header, ask)
	req.Header.Set("User-Agent", "oku")

	// Go drops this header when a redirect leaves the host.
	if header := s.auth.For(url); header != "" {
		req.Header.Set("Authorization", header)
	}

	resp, err := s.http.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusNotFound && s.Private != nil {
		if private, err := s.privateGet(ctx, url, ask); private != nil || err != nil {
			resp.Body.Close()

			return private, err
		}
	}

	if !hasFile(resp, ask) {
		resp.Body.Close()

		return nil, statusError{resp.StatusCode, resp.Status}
	}

	return resp, nil
}

// hasFile reports whether resp has the file, or the part of it that ask names.
func hasFile(resp *http.Response, ask http.Header) bool {
	return resp.StatusCode == http.StatusOK ||
		resp.StatusCode == http.StatusPartialContent && ask.Get("Range") != ""
}

// privateGet downloads url from the address Private gives, or returns nil when
// Private knows none. The API answers with a redirect to a signed address.
func (s *Store) privateGet(ctx context.Context, url string, ask http.Header) (*http.Response, error) {
	api, header, err := s.Private(ctx, url)
	if err != nil {
		return nil, err
	}

	if api == "" {
		return nil, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api, nil)
	if err != nil {
		return nil, err
	}

	maps.Copy(req.Header, ask)
	req.Header.Set("User-Agent", "oku")
	req.Header.Set("Accept", "application/octet-stream")
	req.Header.Set("Authorization", header)

	// The address the API redirects to is signed, so the token never follows,
	// whichever host it names.
	client := *s.http
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		next.Header.Del("Authorization")

		return forge.CheckRedirect(next, via)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if !hasFile(resp, ask) {
		resp.Body.Close()

		return nil, fmt.Errorf("through the API: %w", statusError{resp.StatusCode, resp.Status})
	}

	return resp, nil
}

// verifyIntegrity checks the file at path against want, which is "sha512-" and
// the digest in base64.
func verifyIntegrity(path, want string) error {
	got, err := fileIntegrity(path)
	if err != nil {
		return err
	}

	if got != want {
		return fmt.Errorf("integrity mismatch: expected %s, download is %s", want, got)
	}

	return nil
}

// fileIntegrity returns the sha512 of the file at path the way npm writes it.
func fileIntegrity(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hash := sha512.New()
	if _, err := io.Copy(hash, f); err != nil {
		return "", err
	}

	return "sha512-" + base64.StdEncoding.EncodeToString(hash.Sum(nil)), nil
}

var hexDigestRe = regexp.MustCompile(`\b[0-9a-fA-F]{64}\b`)

// PublishedSHA256 reads the digest of fileName from a checksum file at url. The
// file holds one digest, "digest  name" lines such as sha256sum writes, or a JSON
// document that maps file names to digests.
func (s *Store) PublishedSHA256(ctx context.Context, url, fileName string) (string, error) {
	data, err := s.checksums(ctx, url)
	if err != nil {
		return "", err
	}

	return digestIn(data, url, fileName)
}

type checksumsKey struct{}

// checksumFile is one checksum file that a command read.
type checksumFile struct {
	once sync.Once
	data []byte
	err  error
}

// WithChecksums returns a context in which the store reads each checksum file
// once. Inference checks one shared file against each asset of a release, and
// the install after it reads that file again.
func WithChecksums(ctx context.Context) context.Context {
	return context.WithValue(ctx, checksumsKey{}, &sync.Map{})
}

// checksums downloads the checksum file at url. In a context from
// WithChecksums it downloads each file once.
func (s *Store) checksums(ctx context.Context, url string) ([]byte, error) {
	read, _ := ctx.Value(checksumsKey{}).(*sync.Map)
	if read == nil {
		return s.readChecksums(ctx, url)
	}

	// A login can make a private file readable, so the login is part of the key.
	got, _ := read.LoadOrStore(url+"\n"+s.auth.For(url), &checksumFile{})
	file := got.(*checksumFile)
	file.once.Do(func() { file.data, file.err = s.readChecksums(ctx, url) })

	return file.data, file.err
}

// readChecksums downloads the checksum file at url.
func (s *Store) readChecksums(ctx context.Context, url string) ([]byte, error) {
	defer status.Start(ctx, "reading the checksums at %s", url)()

	resp, err := s.get(ctx, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := limit.Read(resp.Body, 1<<20)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}

	return data, nil
}

// digestIn returns the sha256 of fileName from data, the checksum file at url.
func digestIn(data []byte, url, fileName string) (string, error) {
	if digest := jsonSHA256(data, fileName); digest != "" {
		return digest, nil
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if namesFile(line, fileName) {
			if digest := hexDigestRe.FindString(line); digest != "" {
				return strings.ToLower(digest), nil
			}
		}
	}

	if digests := hexDigestRe.FindAllString(string(data), -1); len(digests) == 1 {
		return strings.ToLower(digests[0]), nil
	}

	return "", fmt.Errorf("%s holds no sha256 for %s", url, fileName)
}

// namesFile reports whether a line of a checksum file names fileName as one of
// its fields, as in "<digest>  dist/name", "<digest> *name" or
// "SHA256 (name) = <digest>". A line for other-name does not name name.
func namesFile(line, fileName string) bool {
	for _, field := range strings.Fields(line) {
		field = strings.TrimRight(strings.TrimLeft(field, "*("), "):")
		if path.Base(field) == fileName {
			return true
		}
	}

	return false
}

// jsonSHA256 reads the digest of fileName from a JSON checksum manifest, or
// returns "". The document is an object whose keys are file names and whose
// values are digests, or an array of objects with "name" and "sha256" fields.
// A key or a name may hold a path, and its base name is what counts.
func jsonSHA256(data []byte, fileName string) string {
	var digest string

	switch trimmed := strings.TrimSpace(string(data)); {
	case strings.HasPrefix(trimmed, "{"):
		var byName map[string]string
		if json.Unmarshal(data, &byName) != nil {
			return ""
		}

		for name, sum := range byName {
			if path.Base(name) == fileName {
				digest = sum
			}
		}
	case strings.HasPrefix(trimmed, "["):
		var entries []struct {
			Name   string `json:"name"`
			SHA256 string `json:"sha256"`
		}
		if json.Unmarshal(data, &entries) != nil {
			return ""
		}

		for _, entry := range entries {
			if path.Base(entry.Name) == fileName {
				digest = entry.SHA256
			}
		}
	}

	return strings.ToLower(hexDigestRe.FindString(digest))
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

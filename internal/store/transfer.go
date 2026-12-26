package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/y3owk1n/oku/internal/netpolicy"
	"github.com/y3owk1n/oku/internal/status"
)

const (
	// answerStalls is how many times Store.StallAfter a server may take to begin
	// its answer. Some servers make an archive when oku asks for it.
	answerStalls = 5
	// maxDownload is how many bytes one download may have.
	maxDownload = maxUnpacked
	// transferTries is how many times in a row oku tries again after a download
	// broke off. A try that adds progressSize bytes does not count.
	transferTries = 5
	progressSize  = 1 << 20
)

var errDownloadTooLarge = fmt.Errorf("the file is larger than %d GiB", maxDownload>>30)

// statusError is an answer other than the file.
type statusError struct {
	code   int
	status string
}

func (e statusError) Error() string { return "server returned " + e.status }

// transfer is the state of one download, which may take several requests.
type transfer struct {
	url  string
	out  *os.File
	hash hash.Hash
	size int64
	// version is the ETag or the date of the file that the server sent. Without
	// one, oku cannot tell whether the rest belongs to the same file.
	version string
}

// saveTo downloads url into the empty file out and returns its sha256. When the
// connection breaks or the server stops sending, it asks for the rest of the file.
// It asks for the whole file when the server cannot continue. It does not try
// again when the first request brings no bytes.
func (s *Store) saveTo(ctx context.Context, url string, out *os.File) (string, error) {
	t := &transfer{url: url, out: out, hash: sha256.New()}

	// best is the most bytes any try reached.
	var best int64

	for try := 0; ; try++ {
		err := s.receive(ctx, t)
		if err == nil {
			return hex.EncodeToString(t.hash.Sum(nil)), nil
		}

		if ctx.Err() != nil || t.size == 0 && try == 0 || !passing(err) {
			return "", err
		}

		if t.size >= best+progressSize && try > 0 {
			try = 0
		}

		best = max(best, t.size)

		if try == transferTries {
			return "", fmt.Errorf("%w, after %d more tries", err, transferTries)
		}

		if err := waitToRetry(ctx, url, err, time.Second<<try); err != nil {
			return "", err
		}
	}
}

// waitToRetry says why the download of url broke and waits.
func waitToRetry(ctx context.Context, url string, why error, wait time.Duration) error {
	defer status.Start(ctx, "trying again to download %s (%v)", url, why)()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
		return nil
	}
}

// passing reports whether another try may succeed after err.
func passing(err error) bool {
	if answer, ok := errors.AsType[statusError](err); ok {
		return answer.code >= 500 || answer.code == http.StatusTooManyRequests ||
			answer.code == http.StatusRequestedRangeNotSatisfiable
	}

	_, refused := errors.AsType[*netpolicy.Refused](err)

	return !refused && !errors.Is(err, errDownloadTooLarge) && !errors.Is(err, errWrite)
}

// errWrite marks a failure of this machine's disk.
var errWrite = errors.New("write the download")

// stalledError reports a server that sent nothing for that time.
type stalledError time.Duration

func (e stalledError) Error() string {
	return fmt.Sprintf("the server sent nothing for %s", time.Duration(e))
}

// receive makes one request for the rest of t and saves what arrives.
func (s *Store) receive(ctx context.Context, t *transfer) (err error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	// A canceled request returns errors of its own.
	defer func() {
		if stalled, ok := errors.AsType[stalledError](context.Cause(ctx)); ok && err != nil {
			err = stalled
		}
	}()

	answer := answerStalls * s.StallAfter

	timer := time.AfterFunc(answer, func() { cancel(stalledError(answer)) })
	defer timer.Stop()

	ask := http.Header{}
	if t.size > 0 && t.version != "" {
		ask.Set("Range", fmt.Sprintf("bytes=%d-", t.size))
		ask.Set("If-Range", t.version)
	}

	resp, err := s.request(ctx, t.url, ask)
	if answer, ok := errors.AsType[statusError](err); ok && answer.code == http.StatusRequestedRangeNotSatisfiable {
		// The file is not as long as the part that oku has. The next try asks for
		// the whole file.
		t.version = ""
	}

	if err != nil {
		return err
	}
	defer resp.Body.Close()

	timer.Stop()

	// total is the size of the whole file, or -1. A server may send less than the
	// rest that oku asked for.
	total := resp.ContentLength

	var from, to int64

	n, _ := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &from, &to, &total)
	if resp.StatusCode != http.StatusPartialContent || n != 3 || from != t.size {
		if err := t.restart(resp); err != nil {
			return err
		}

		total = resp.ContentLength
	}

	if total > maxDownload {
		return errDownloadTooLarge
	}

	in := status.Reader(ctx, resp.Body, t.size, total)
	timer = time.AfterFunc(s.StallAfter, func() { cancel(stalledError(s.StallAfter)) })
	defer timer.Stop()

	buf := make([]byte, 64<<10)

	for {
		timer.Reset(s.StallAfter)
		n, err := in.Read(buf)
		timer.Stop()

		if t.size += int64(n); t.size > maxDownload {
			return errDownloadTooLarge
		}

		if _, werr := t.out.Write(buf[:n]); werr != nil {
			return fmt.Errorf("%w: %w", errWrite, werr)
		}

		t.hash.Write(buf[:n])

		// An error that wraps io.EOF is a broken connection.
		if err == io.EOF && total >= 0 && t.size < total {
			return io.ErrUnexpectedEOF
		}

		if err == io.EOF {
			return nil
		}

		if err != nil {
			return err
		}
	}
}

// restart empties t for resp, which is the file from its first byte.
func (t *transfer) restart(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		// The server sent another part than oku asked for. The next try asks for
		// the whole file.
		t.version = ""

		return errors.New("the server sent the wrong part of the file")
	}

	if err := t.out.Truncate(0); err != nil {
		return fmt.Errorf("%w: %w", errWrite, err)
	}

	if _, err := t.out.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("%w: %w", errWrite, err)
	}

	t.hash.Reset()
	t.size, t.version = 0, ""

	// A weak ETag does not promise the same bytes. Go unpacked an answer that is
	// Uncompressed, so its offsets are not those of the server.
	etag := resp.Header.Get("ETag")

	switch {
	case resp.Uncompressed:
	case etag != "" && !strings.HasPrefix(etag, "W/"):
		t.version = etag
	case etag == "":
		t.version = resp.Header.Get("Last-Modified")
	}

	return nil
}

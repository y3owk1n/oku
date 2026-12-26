package cli_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// brokenServer serves data and breaks off the first answers after half of it.
// Every request adds its Range to ranges.
func brokenServer(
	t *testing.T, data []byte, breaks int, version string, end func(http.ResponseWriter, *http.Request),
) (*httptest.Server, func() []string) {
	t.Helper()

	var (
		served atomic.Int64
		ranges = make(chan string, 20)
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ranges <- r.Header.Get("Range")

		if version != "" {
			w.Header().Set("ETag", version)
		}

		if int(served.Add(1)) > breaks {
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))

			return
		}

		w.Header().Set("Content-Length", fmt.Sprint(len(data)))
		_, _ = w.Write(data[:len(data)/2])
		w.(http.Flusher).Flush()
		end(w, r)
	}))
	t.Cleanup(server.Close)

	return server, func() []string {
		var all []string
		for len(ranges) > 0 {
			all = append(all, <-ranges)
		}

		return all
	}
}

func drop(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }

func TestB641ADownloadThatBreaksOffContinues(t *testing.T) {
	stall := func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }

	for name, tc := range map[string]struct {
		version string
		end     func(http.ResponseWriter, *http.Request)
		resumes bool
	}{
		"dropped":           {`"one"`, drop, true},
		"stalled":           {`"one"`, stall, true},
		"dropped, no ETag":  {"", drop, false},
		"dropped, weak tag": {`W/"one"`, drop, false},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMachine(t)
			m.opts.StallAfter = 300 * time.Millisecond

			archive, sum := m.archive(t, "tool", map[string]string{"tool": script})
			data, err := os.ReadFile(archive)
			must(t, err)

			server, ranges := brokenServer(t, data, 1, tc.version, tc.end)
			ref := m.rawManifest(t, "tool", fmt.Sprintf(
				"[[artifact]]\nurl = \"%s/tool.tar.gz\"\nsha256 = %q\nbin = [\"tool\"]\n", server.URL, sum))

			if out, err := m.run(t, "", "add", ref); err != nil {
				t.Fatalf("add: %v\n%s", err, out)
			}

			want := []string{"", ""}
			if tc.resumes {
				want[1] = fmt.Sprintf("bytes=%d-", len(data)/2)
			}

			if got := ranges(); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("the requests had the ranges %q, want %q", got, want)
			}
		})
	}
}

func TestB641ADownloadOfAFileThatChangedStartsOver(t *testing.T) {
	m := newMachine(t)

	archive, sum := m.archive(t, "tool", map[string]string{"tool": script})
	data, err := os.ReadFile(archive)
	must(t, err)

	var served atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if served.Add(1) == 1 {
			w.Header().Set("ETag", `"old"`)
			w.Header().Set("Content-Length", fmt.Sprint(len(data)))
			_, _ = w.Write(bytes.Repeat([]byte("x"), len(data)/2))
			w.(http.Flusher).Flush()
			drop(w, r)
		}

		w.Header().Set("ETag", `"new"`)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(server.Close)

	ref := m.rawManifest(t, "tool", fmt.Sprintf(
		"[[artifact]]\nurl = \"%s/tool.tar.gz\"\nsha256 = %q\nbin = [\"tool\"]\n", server.URL, sum))

	if out, err := m.run(t, "", "add", ref); err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}
}

func TestB641AServerMaySendLessThanTheRestOfAFile(t *testing.T) {
	m := newMachine(t)

	archive, _ := m.archive(t, "tool", map[string]string{"tool": script})
	data, err := os.ReadFile(archive)
	must(t, err)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"one"`)

		var from int
		if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-", &from); err != nil {
			w.Header().Set("Content-Length", fmt.Sprint(len(data)))
			_, _ = w.Write(data[:len(data)/4])
			w.(http.Flusher).Flush()
			drop(w, r)
		}

		to := min(len(data), from+len(data)/3)
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, to-1, len(data)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(data[from:to])
	}))
	t.Cleanup(server.Close)

	// Without a digest, only the size can show that a part is missing.
	ref := m.rawManifest(t, "tool", "[[artifact]]\nurl = \""+server.URL+"/tool.tar.gz\"\nbin = [\"tool\"]\n")

	if out, err := m.run(t, "", "add", ref); err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}
}

func TestB642ADownloadLargerThan32GiBIsRefused(t *testing.T) {
	m := newMachine(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(int64(32<<30)+1))
		_, _ = w.Write([]byte("start"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)

	ref := m.rawManifest(t, "tool", "[[artifact]]\nurl = \""+server.URL+"/tool\"\nbin = [\"tool\"]\n")

	if out, err := m.run(t, "", "add", ref); err == nil || !strings.Contains(err.Error(), "larger than 32 GiB") {
		t.Fatalf("want the download refused, got %v:\n%s", err, out)
	}
}

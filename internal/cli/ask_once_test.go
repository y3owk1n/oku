package cli_test

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestB359OneCommandListsTheReleasesOfASourceOnce(t *testing.T) {
	m := newMachine(t)
	server := newReleaseServer(t, "v1.1.0", "v1.0.0")
	m.opts.GitHubAPI = server.URL + "/api"

	_, err := m.run(t, "", "add", m.discoveredManifest(t, "1.0.0", "1.1.0")+"@1.0.0")
	must(t, err)

	// outdated looks up the newest version that 1.0.0 allows and the latest
	// release, from the one list of releases.
	server.hits = 0

	out, err := m.run(t, "", "outdated")
	if err != nil || !strings.Contains(out, "1.1.0") {
		t.Fatalf("outdated: %v\n%s", err, out)
	}

	if server.hits != 1 {
		t.Fatalf("outdated asked for the releases %d times, want 1", server.hits)
	}
}

func TestB359OutdatedRunsGitOncePerSource(t *testing.T) {
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Skip("needs git")
	}

	m := newMachine(t)
	repo := filepath.Join(m.fixtures, "upstream")
	must(t, os.MkdirAll(repo, 0o755))

	for _, args := range [][]string{
		{"init", "--quiet", "--initial-branch", "main"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "--quiet", "--allow-empty", "-m", "first"},
		{"tag", "v1.0.0"},
	} {
		if out, err := exec.Command(realGit, append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	archive, _ := m.archive(t, "tool", map[string]string{"tool": script})

	for name, version := range map[string]string{
		"branch": "from = \"git-branch\"\nbranch = \"main\"\n",
		"tags":   "from = \"git-tags\"\nstrip_prefix = \"v\"\n",
	} {
		path := filepath.Join(m.fixtures, name+".toml")
		must(t, os.WriteFile(path, []byte(fmt.Sprintf(
			"[package]\nname = %q\n[version]\n%srepo = \"file://%s\"\n"+
				"[[artifact]]\nurl = \"file://%s\"\nbin = [{ path = \"tool\", name = %q }]\n",
			name, version, repo, archive, name,
		)), 0o644))

		_, err := m.run(t, "", "add", path)
		must(t, err)
	}

	// This git writes its arguments to a file and runs the real one.
	bin, calls := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	must(t, os.WriteFile(filepath.Join(bin, "git"), []byte(
		"#!/bin/sh\necho \"$*\" >> '"+calls+"'\nexec '"+realGit+"' \"$@\"\n",
	), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	// outdated looks up the latest version and the newest one that is old enough.
	if out, err := m.run(t, "", "outdated"); err != nil {
		t.Fatalf("outdated: %v\n%s", err, out)
	}

	ran, err := os.ReadFile(calls)
	must(t, err)

	for _, command := range []string{"clone ", "ls-remote "} {
		if got := strings.Count(string(ran), command); got != 1 {
			t.Errorf("outdated ran git %s%d times, want 1:\n%s", command, got, ran)
		}
	}
}

func TestB359OneCommandReadsARegistryDocumentOnce(t *testing.T) {
	m := newMachine(t)
	npmServer(t, &m, "", "1.0.0")

	upstream, err := url.Parse(m.opts.NPMRegistry)
	must(t, err)

	var hits atomic.Int32

	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		httputil.NewSingleHostReverseProxy(upstream).ServeHTTP(w, r)
	}))
	t.Cleanup(registry.Close)

	m.opts.NPMRegistry = registry.URL

	// Inference and the version lookup both read the package's document.
	out, err := m.run(t, "", "add", "npm:@scope/tool", "--dry-run")
	if err != nil {
		t.Fatalf("add --dry-run: %v\n%s", err, out)
	}

	if got := hits.Load(); got != 1 {
		t.Fatalf("add --dry-run read the registry %d times, want 1\n%s", got, out)
	}
}

func TestB359InferenceReadsTheReleaseItPicksOnce(t *testing.T) {
	m := newMachine(t)
	archive, _ := m.archive(t, strings.TrimSuffix(hostAssetName(), ".tar.gz"), map[string]string{
		"tool-1.4.0/tool": "#!/bin/sh\necho inferred\n",
	})
	inferServer(t, &m, map[string]string{hostAssetName(): archive})

	upstream, err := url.Parse(m.opts.GitHubAPI)
	must(t, err)

	var (
		mu    sync.Mutex
		asked []string
	)

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()

		r.URL.Path = upstream.Path + r.URL.Path
		httputil.NewSingleHostReverseProxy(&url.URL{Scheme: upstream.Scheme, Host: upstream.Host}).ServeHTTP(w, r)
	}))
	t.Cleanup(api.Close)

	m.opts.GitHubAPI = api.URL

	// With a release age, oku infers from the newest release and then picks from
	// the versions. The pick is that same release.
	out, err := m.run(t, "", "add", "github:owner/tool", "--min-release-age", "1d")
	if err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}

	for _, path := range asked {
		if strings.Contains(path, "/releases/tags/") {
			t.Fatalf("add inferred again from %s, the release it had read:\n%s", path, strings.Join(asked, "\n"))
		}
	}
}

func TestB359OneCommandReusesItsConnectionsToAHost(t *testing.T) {
	m := newMachine(t)
	archive, _ := m.archive(t, strings.TrimSuffix(hostAssetName(), ".tar.gz"), map[string]string{
		"tool-1.4.0/tool": "#!/bin/sh\necho inferred\n",
	})
	inferServer(t, &m, map[string]string{hostAssetName(): archive})

	upstream, err := url.Parse(m.opts.GitHubAPI)
	must(t, err)

	var conns, requests atomic.Int32

	api := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		r.URL.Path = upstream.Path + r.URL.Path
		httputil.NewSingleHostReverseProxy(&url.URL{Scheme: upstream.Scheme, Host: upstream.Host}).ServeHTTP(w, r)
	}))
	api.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			conns.Add(1)
		}
	}
	api.Start()
	t.Cleanup(api.Close)

	m.opts.GitHubAPI = api.URL

	out, err := m.run(t, "", "add", "github:owner/tool")
	if err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}

	// add asks the API one request after another, so one connection carries them.
	if requests.Load() < 2 || conns.Load() != 1 {
		t.Fatalf("add made %d requests over %d connections, want one", requests.Load(), conns.Load())
	}
}

func TestB563AnUpdateAsksForTheReleasesOfAnInferredPackageAtOnce(t *testing.T) {
	m := newMachine(t)
	archive, _ := m.archive(t, strings.TrimSuffix(hostAssetName(), ".tar.gz"), map[string]string{
		"tool-1.4.0/tool": "#!/bin/sh\necho inferred\n",
	})
	inferServer(t, &m, map[string]string{hostAssetName(): archive})

	upstream, err := url.Parse(m.opts.GitHubAPI)
	must(t, err)

	var (
		watch    atomic.Bool
		listed   = make(chan struct{})
		once     sync.Once
		together atomic.Bool
	)

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if watch.Load() {
			switch {
			case strings.HasSuffix(r.URL.Path, "/releases"):
				once.Do(func() { close(listed) })
			case strings.HasSuffix(r.URL.Path, "/releases/latest"):
				// The newest release waits up to a second for the list. Only an
				// update that asks for both at once sends the list in that time.
				select {
				case <-listed:
					together.Store(true)
				case <-time.After(time.Second):
				}
			}
		}

		r.URL.Path = upstream.Path + r.URL.Path
		httputil.NewSingleHostReverseProxy(&url.URL{Scheme: upstream.Scheme, Host: upstream.Host}).ServeHTTP(w, r)
	}))
	t.Cleanup(api.Close)

	m.opts.GitHubAPI = api.URL

	_, err = m.run(t, "", "add", "github:owner/tool", "--min-release-age", "1d")
	must(t, err)

	watch.Store(true)

	if out, err := m.run(t, "", "update", "--min-release-age", "1d"); err != nil {
		t.Fatalf("update: %v\n%s", err, out)
	}

	if !together.Load() {
		t.Fatal("update asked for the release list only after the newest release")
	}
}

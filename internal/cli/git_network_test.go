package cli_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestB620AGitTransportHidesNoHost(t *testing.T) {
	var hits atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		http.NotFound(w, nil)
	}))
	t.Cleanup(server.Close)

	for name, version := range map[string]string{
		"a version source": "[version]\nfrom = \"git-tags\"\nrepo = \"@\"\n" + acmeFile,
		"a build source":   fixed + "[build]\nsource = { git = \"@\", tag = \"v1\" }\n[[build.step]]\ninstall = { bin = [\"tool\"] }\n",
	} {
		t.Run(name, func(t *testing.T) {
			hidden := "http::" + server.URL + "/x"
			m := filesProject(t, map[string]string{
				"oku.toml": namesTool, "packages/tool.toml": toolHead + strings.ReplaceAll(version, "@", hidden),
			}, "github:acme")

			if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), hidden+" for tool") {
				t.Fatalf("want a question that names the address, got %v\n%s", err, out)
			}

			if out, err := m.run(t, "", "sync", "--yes"); err == nil || !strings.Contains(err.Error(), "names a git transport") {
				t.Fatalf("want the address refused, got %v\n%s", err, out)
			}

			if n := hits.Load(); n != 0 {
				t.Fatalf("git connected %d times", n)
			}
		})
	}
}

func TestB621GitLFSAsksOnlyTheServerOfTheRepo(t *testing.T) {
	m := newMachine(t)
	must(t, os.MkdirAll(m.fixtures, 0o755))

	// The filter stands in for git-lfs, and notes how oku runs it.
	log := filepath.Join(m.fixtures, "..", "lfs.log")
	config := filepath.Join(os.Getenv("HOME"), ".gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	// The system may have the real git-lfs as this filter.
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	must(t, os.WriteFile(config, []byte("[filter \"lfs\"]\n\tsmudge = \"echo \\\"skip=$GIT_LFS_SKIP_SMUDGE url=$(git config lfs.url)\\\" >> "+log+"; cat\"\n"), 0o644))

	repo := filepath.Join(m.fixtures, "repo")
	must(t, os.MkdirAll(repo, 0o755))

	for name, text := range map[string]string{
		".gitattributes": "tool filter=lfs\n",
		"tool":           "#!/bin/sh\n",
		"base.toml":      "[files]\n\"{{home}}/x\" = { text = \"x\" }\n",
	} {
		must(t, os.WriteFile(filepath.Join(repo, name), []byte(text), 0o755))
	}

	for _, args := range [][]string{
		{"init", "--quiet"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "one"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	used := func() string {
		data, err := os.ReadFile(log)
		must(t, err)
		must(t, os.Remove(log))

		return strings.TrimSpace(string(data))
	}

	must(t, os.MkdirAll(m.config, 0o755))
	must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"), []byte("include = [\"git+file://"+repo+"#base.toml\"]\n"), 0o644))

	if out, err := m.run(t, "", "sync"); err != nil {
		t.Fatalf("sync: %v\n%s", err, out)
	}

	// The first is the checkout that reads the list, and the second the files
	// that the list places.
	if got := used(); got != "skip=1 url=\nskip= url=file://"+repo {
		t.Errorf("want git-lfs to ask the repo itself, and only for the files, got %q", got)
	}

	build := filepath.Join(m.fixtures, "tool.toml")
	must(t, os.WriteFile(build, []byte(toolHead+fixed+"[build]\nsource = { git = \"file://"+repo+"\" }\n"+
		"[[build.step]]\ninstall = { bin = [\"tool\"] }\n"), 0o644))

	if out, err := m.run(t, "", "add", build); err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}

	if got := used(); got != "skip= url=file://"+repo {
		t.Errorf("want git-lfs to ask the repo itself, got %q", got)
	}
}

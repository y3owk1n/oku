package cli_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const (
	branchCommit = "1111111111111111111111111111111111111111"
	olderCommit  = "2222222222222222222222222222222222222222"
	forkCommit   = "3333333333333333333333333333333333333333"
)

// forkServer is GitHub with the repo acme/tool. It serves the files of any
// commit, as GitHub does for the commit of a fork, and compared counts how often
// oku asked where a commit is.
func forkServer(t *testing.T, m *machine, list, manifest string) *atomic.Int32 {
	t.Helper()

	var compared atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/repos/acme/tool/commits/HEAD":
			fmt.Fprint(w, branchCommit)
		case strings.HasPrefix(r.URL.Path, "/api/repos/acme/tool/compare/HEAD..."):
			compared.Add(1)

			status := map[string]string{branchCommit: "identical", olderCommit: "behind", forkCommit: "ahead"}
			fmt.Fprintf(w, `{"status": %q}`, status[strings.TrimPrefix(r.URL.Path, "/api/repos/acme/tool/compare/HEAD...")])
		case strings.HasPrefix(r.URL.Path, "/raw/acme/tool/") && strings.HasSuffix(r.URL.Path, "/base.toml"):
			fmt.Fprint(w, list)
		case strings.HasPrefix(r.URL.Path, "/raw/acme/tool/") && strings.HasSuffix(r.URL.Path, "/oku.pkg.toml"):
			fmt.Fprint(w, manifest)
		case strings.HasPrefix(r.URL.Path, "/raw/acme/tool/") && strings.HasSuffix(r.URL.Path, "/lib.toml"):
			fmt.Fprint(w, strings.ReplaceAll(manifest, "\"tool\"\n[version]", "\"lib\"\n[version]"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	m.opts.GitHubAPI, m.opts.GitHubRaw = server.URL+"/api", server.URL+"/raw"

	return &compared
}

// pinnedProject is a cloned project whose list holds entry and whose lock holds
// pin. The user trusts github:acme.
func pinnedProject(t *testing.T, m *machine, entry, pin string) {
	t.Helper()

	project := filepath.Join(m.fixtures, "project")
	must(t, os.MkdirAll(project, 0o755))
	must(t, os.MkdirAll(m.config, 0o755))
	must(t, os.WriteFile(filepath.Join(m.config, "config.toml"), []byte("[trust]\nsources = [\"github:acme\"]\n"), 0o644))
	must(t, os.WriteFile(filepath.Join(project, "oku.toml"), []byte(entry), 0o644))
	must(t, os.WriteFile(filepath.Join(project, "oku.lock"), []byte(pin), 0o644))
	m.opts.WorkDir = project
}

func toolText(t *testing.T, m machine) string {
	t.Helper()

	data, err := os.ReadFile(m.manifest(t, "tool", map[string]string{"tool": script}, "bin = [\"tool\"]"))
	must(t, err)

	return string(data)
}

func lockedAt(commit, manifest string) string {
	return fmt.Sprintf("[[package]]\nname = \"tool\"\nref = \"github:acme/tool\"\nversion = \"1.2.3\"\ncommit = %q\nmanifest_sha256 = %q\n",
		commit, digestOf([]byte(manifest)))
}

const notOnBranch = "which is not on its default branch"

func TestB614AProjectsLockPinsOnlyCommitsOfTheDefaultBranch(t *testing.T) {
	for commit, refused := range map[string]bool{branchCommit: false, olderCommit: false, forkCommit: true} {
		t.Run(commit[:4], func(t *testing.T) {
			m := newMachine(t)
			text := toolText(t, m)
			compared := forkServer(t, &m, "", text)
			pinnedProject(t, &m, "[packages]\ntool = \"github:acme/tool\"\n", lockedAt(commit, text))

			// --yes trusts sources, and the pin is still wrong.
			out, err := m.run(t, "", "sync", "--yes")
			if refused {
				if err == nil || !strings.Contains(err.Error(), notOnBranch) || !strings.Contains(err.Error(), "oku update") {
					t.Fatalf("want the pin refused, got %v\n%s", err, out)
				}

				return
			}

			if err != nil {
				t.Fatalf("sync of a commit of the default branch: %v\n%s", err, out)
			}

			if out, err := m.run(t, "", "sync"); err != nil || compared.Load() != 1 {
				t.Fatalf("oku asked %d times for one commit: %v\n%s", compared.Load(), err, out)
			}
		})
	}
}

func TestB614ADepOfALockedPackage(t *testing.T) {
	m := newMachine(t)
	text := toolText(t, m) + "[runtime]\ndeps = [\"github:acme/tool#lib\"]\n"
	forkServer(t, &m, "", text)

	dep := strings.ReplaceAll(lockedAt(forkCommit, "x"), "[[package]]\nname = \"tool\"", "[[package.dep]]\nname = \"lib\"")
	dep = strings.ReplaceAll(dep, "github:acme/tool", "github:acme/tool#lib")
	pinnedProject(t, &m, "[packages]\ntool = \"github:acme/tool\"\n", lockedAt(olderCommit, text)+dep)

	if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), forkCommit+" of acme/tool, "+notOnBranch) {
		t.Fatalf("want the pin of the dep refused, got %v\n%s", err, out)
	}
}

func TestB614AnIncludedListAndTheGlobalLock(t *testing.T) {
	m := newMachine(t)
	list := "[packages]\ntool = \"github:acme/tool\"\n"
	compared := forkServer(t, &m, list, toolText(t, m))

	entry := "include = [\"github:acme/tool#base.toml\"]\n"
	pin := fmt.Sprintf("[[include]]\nref = \"github:acme/tool#base.toml\"\ncommit = %q\nsha256 = %q\n", forkCommit, digestOf([]byte(list)))
	pinnedProject(t, &m, entry, pin)

	if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), notOnBranch) {
		t.Fatalf("want the include refused, got %v\n%s", err, out)
	}

	if out, err := m.run(t, "", "update", "--yes"); err != nil {
		t.Fatalf("update pins the include again: %v\n%s", err, out)
	}

	// oku read the new commit from the branch, so it asks nothing about it.
	asked := compared.Load()
	if out, err := m.run(t, "", "sync"); err != nil || compared.Load() != asked {
		t.Fatalf("sync asks about a commit that update pinned: %v\n%s", err, out)
	}

	// The global lock is the user's own.
	must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"), []byte(entry), 0o644))
	must(t, os.WriteFile(filepath.Join(m.config, "oku.lock"), []byte(pin), 0o644))
	m.opts.WorkDir = m.fixtures

	if out, err := m.run(t, "", "sync"); err != nil {
		t.Fatalf("sync of the global list: %v\n%s", err, out)
	}
}

func TestB614AGitRepoThatOkuReadsWithGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}

	m := newMachine(t)
	text := toolText(t, m)
	repo := filepath.Join(m.fixtures, "repo")
	must(t, os.MkdirAll(repo, 0o755))

	git := func(args ...string) string {
		t.Helper()

		cmd := exec.Command("git", append([]string{
			"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false",
		}, args...)...)

		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}

		return strings.TrimSpace(string(out))
	}

	git("init", "--quiet", "--initial-branch=main")
	git("config", "uploadpack.allowAnySHA1InWant", "true")
	must(t, os.WriteFile(filepath.Join(repo, "oku.toml"), []byte(text), 0o644))
	git("add", "oku.toml")
	git("commit", "--quiet", "-m", "one")
	older := git("rev-parse", "HEAD")
	git("commit", "--quiet", "--allow-empty", "-m", "two")
	git("checkout", "--quiet", "-b", "pull")
	git("commit", "--quiet", "--allow-empty", "-m", "from a fork")
	fork := git("rev-parse", "HEAD")
	git("checkout", "--quiet", "main")

	at := "git+file://" + repo

	for commit, refused := range map[string]bool{older: false, fork: true} {
		pinnedProject(t, &m, fmt.Sprintf("[packages]\ntool = %q\n", at),
			strings.ReplaceAll(lockedAt(commit, text), "github:acme/tool", at))

		out, err := m.run(t, "", "sync", "--yes")
		if refused != (err != nil && strings.Contains(err.Error(), notOnBranch)) {
			t.Fatalf("pin %s, refused should be %v, got %v\n%s", commit, refused, err, out)
		}
	}
}

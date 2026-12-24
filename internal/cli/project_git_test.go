package cli_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/y3owk1n/oku/internal/lock"
)

// gitRepo makes a repo at dir whose one file, tool, prints says.
func gitRepo(t *testing.T, dir, says string) {
	t.Helper()

	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "tool"), []byte("#!/bin/sh\necho "+says+"\n"), 0o755))

	for _, args := range [][]string{
		{"init", "--quiet"},
		{"add", "tool"},
		{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "x"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

func TestB610GitIgnoresTheConfigOfTheFolderOkuRunsIn(t *testing.T) {
	m := newMachine(t)
	mark := filepath.Join(m.fixtures, "mark")

	// Git reads the config of a folder that looks like a bare repo.
	project := filepath.Join(m.fixtures, "project")
	must(t, os.MkdirAll(filepath.Join(project, "objects"), 0o755))
	must(t, os.MkdirAll(filepath.Join(project, "refs"), 0o755))
	must(t, os.WriteFile(filepath.Join(project, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644))
	must(t, os.WriteFile(filepath.Join(project, "config"),
		[]byte("[core]\n\tbare = true\n\tsshCommand = \"touch "+mark+"; false\"\n"), 0o644))

	tool := filepath.Join(project, "tool.toml")
	must(t, os.WriteFile(tool, []byte("[package]\nname = \"tool\"\n[version]\nfrom = \"git-tags\"\n"+
		"repo = \"ssh://git@127.0.0.1:1/a/b\"\n[[artifact]]\nurl = \"https://example.com/{{tag}}\"\nbin = [\"tool\"]\n"), 0o644))

	t.Chdir(project)

	if out, err := m.run(t, "", "add", "--dry-run", tool); err == nil {
		t.Fatalf("add read tags from a port that nothing listens on:\n%s", out)
	}

	if _, err := os.Stat(mark); err == nil {
		t.Fatal("git ran the sshCommand of the folder oku ran in")
	}
}

func TestB610ARelativeRepoStartsAtTheFolderOfTheManifest(t *testing.T) {
	m := newMachine(t)
	project := filepath.Join(m.fixtures, "project")
	gitRepo(t, filepath.Join(project, "repo"), "inside")
	gitRepo(t, filepath.Join(m.fixtures, "repo"), "outside")

	must(t, os.MkdirAll(filepath.Join(project, "packages"), 0o755))
	must(t, os.WriteFile(filepath.Join(project, "packages", "tool.toml"), []byte(
		"[package]\nname = \"tool\"\n[version]\nvalue = \"1.0.0\"\n[build]\nsource = { git = \"../repo\" }\n"+
			"[[build.step]]\ninstall = { bin = [\"tool\"] }\n"), 0o644))
	must(t, os.WriteFile(filepath.Join(project, "oku.toml"),
		[]byte("[packages]\ntool = \"./packages/tool.toml\"\n"), 0o644))

	m.opts.FileDownloads = false
	m.opts.WorkDir = project
	t.Chdir(project)

	if out, err := m.run(t, "", "sync", "--yes"); err != nil {
		t.Fatalf("sync: %v\n%s", err, out)
	}

	built, err := filepath.Glob(filepath.Join(m.data, "store", "tool-1.0.0-*", "bin", "tool"))
	must(t, err)

	if len(built) != 1 {
		t.Fatalf("want one tool in the store, got %v", built)
	}

	if out, err := exec.Command(built[0]).Output(); err != nil || strings.TrimSpace(string(out)) != "inside" {
		t.Fatalf("the build took the repo that prints %q, want the one inside the project: %v", out, err)
	}
}

func TestB611OutdatedLooksUpOnlyWhatTheListNames(t *testing.T) {
	m := newMachine(t)
	m.opts.GitHubAPI = newReleaseServer(t, "v1.4.0", "v1.5.0").URL + "/api"

	asked := false
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked = true
		_, _ = w.Write([]byte("7.7.7"))
	}))
	t.Cleanup(local.Close)

	_, err := m.run(t, "", "add", m.dataDep(t)+"@1.4.0", "--yes")
	must(t, err)

	// The lock names a package that the list does not.
	path := filepath.Join(m.config, "oku.lock")
	locked, err := lock.Read(path)
	must(t, err)

	locked.Packages = append(locked.Packages, lock.Package{
		Name: "extra", Ref: "github:owner/extra", Version: "1.0.0", Inferred: true,
		Manifest: "[package]\nname = \"extra\"\n[version]\nfrom = \"page\"\nrepo = \"" + local.URL + "\"\nregex = '([0-9.]+)'\n" +
			"[[artifact]]\nurl = \"https://example.com/{{version}}\"\nbin = [\"extra\"]\n",
	})
	must(t, locked.Write(path))

	out, err := m.run(t, "", "outdated")
	if err != nil {
		t.Fatalf("outdated: %v\n%s", err, out)
	}

	if asked {
		t.Fatal("outdated asked the host of a package that only the lock names")
	}

	if !strings.Contains(out, "data") || !strings.Contains(out, "1.5.0") ||
		!strings.Contains(out, "oku.lock holds extra") {
		t.Fatalf("want data with 1.5.0 and a note about extra:\n%s", out)
	}

	// With the list naming it, the manifest from GitHub may not read this machine.
	m.opts.FileDownloads = false
	list := filepath.Join(m.config, "oku.toml")
	data, err := os.ReadFile(list)
	must(t, err)
	must(t, os.WriteFile(list, append(data, []byte("extra = \"github:owner/extra\"\n")...), 0o644))

	if out, err := m.run(t, "", "outdated"); err == nil || !strings.Contains(err.Error(), "URL of this machine") || asked {
		t.Fatalf("outdated read a URL of this machine for a manifest from GitHub: %v, asked %t\n%s", err, asked, out)
	}
}

func TestB538AManifestFromElsewhereNamesNoGitRepoOfThisMachine(t *testing.T) {
	m := newMachine(t)
	m.opts.FileDownloads = false

	for name, text := range map[string]string{
		"tags": "[version]\nfrom = \"git-tags\"\nrepo = \"http://127.0.0.1:1/a\"\n" +
			"[[artifact]]\nurl = \"https://example.com/{{tag}}\"\nbin = [\"tool\"]\n",
		"scp": "[version]\nfrom = \"git-tags\"\nrepo = \"git@localhost:a/b\"\n" +
			"[[artifact]]\nurl = \"https://example.com/{{tag}}\"\nbin = [\"tool\"]\n",
		"local tags": "[version]\nfrom = \"git-tags\"\nrepo = \"" + m.fixtures + "\"\n" +
			"[[artifact]]\nurl = \"https://example.com/{{tag}}\"\nbin = [\"tool\"]\n",
		"source": "[version]\nvalue = \"1.0.0\"\n[build]\nsource = { git = \"http://127.0.0.1:1/a\" }\n" +
			"[[build.step]]\ninstall = { bin = [\"tool\"] }\n",
	} {
		t.Run(name, func(t *testing.T) {
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case strings.HasSuffix(r.URL.Path, "/commits/HEAD"):
					_, _ = w.Write([]byte("5555555555555555555555555555555555555555"))
				case strings.HasSuffix(r.URL.Path, "/oku.pkg.toml"):
					_, _ = w.Write([]byte("[package]\nname = \"tool\"\n" + text))
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(api.Close)

			m.opts.GitHubAPI, m.opts.GitHubRaw = api.URL+"/api", api.URL+"/raw"

			out, err := m.run(t, "", "add", "github:owner/tool", "--yes")
			if err == nil || !strings.Contains(err.Error(), "only a manifest on this machine may name") {
				t.Fatalf("want the repo refused before git runs, got %v\n%s", err, out)
			}
		})
	}
}

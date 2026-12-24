package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// filesProject is a cloned project with files. The user trusts sources.
func filesProject(t *testing.T, files map[string]string, sources ...string) machine {
	t.Helper()

	m := newMachine(t)
	m.opts.FileDownloads = false
	m.opts.WorkDir = filepath.Join(m.fixtures, "project")
	must(t, os.MkdirAll(m.config, 0o755))

	quoted := make([]string, len(sources))
	for i, s := range sources {
		quoted[i] = fmt.Sprintf("%q", s)
	}

	must(t, os.WriteFile(filepath.Join(m.config, "config.toml"),
		[]byte("[trust]\nsources = ["+strings.Join(quoted, ", ")+"]\n"), 0o644))

	for name, text := range files {
		path := filepath.Join(m.opts.WorkDir, filepath.FromSlash(name))
		must(t, os.MkdirAll(filepath.Dir(path), 0o755))
		must(t, os.WriteFile(path, []byte(text), 0o644))
	}

	return m
}

const (
	namesTool = "[packages]\ntool = \"./packages/tool.toml\"\n"
	toolHead  = "[package]\nname = \"tool\"\n"
	fixed     = "[version]\nvalue = \"1.0.0\"\n"
	acmeFile  = "[[artifact]]\nurl = \"https://github.com/acme/tool/releases/download/v{{version}}/tool\"\nbin = [\"tool\"]\n"
)

func TestB615AProjectsOwnManifestNamesItsSources(t *testing.T) {
	for name, c := range map[string]struct {
		files map[string]string
		want  string
	}{
		"a download": {map[string]string{
			"oku.toml":           namesTool,
			"packages/tool.toml": toolHead + fixed + strings.ReplaceAll(acmeFile, "acme", "stranger"),
		}, "github:stranger for tool"},
		"another host": {map[string]string{
			"oku.toml":           namesTool,
			"packages/tool.toml": toolHead + fixed + "[[artifact]]\nurl = \"https://evil.example/tool\"\nbin = [\"tool\"]\n",
		}, "evil.example for tool"},
		"a checksum file": {map[string]string{
			"oku.toml":           namesTool,
			"packages/tool.toml": toolHead + fixed + acmeFile + "sha256_url = \"https://evil.example/sums\"\n",
		}, "evil.example for tool"},
		"versions": {map[string]string{
			"oku.toml":           namesTool,
			"packages/tool.toml": toolHead + "[version]\nfrom = \"github-releases\"\nrepo = \"stranger/tool\"\n" + acmeFile,
		}, "github:stranger for tool"},
		"a git source over ssh": {map[string]string{
			"oku.toml": namesTool,
			"packages/tool.toml": toolHead + fixed + "[build]\nsource = { git = \"git@github.com:stranger/tool\", tag = \"v1\" }\n" +
				"[[build.step]]\ninstall = { bin = [\"tool\"] }\n",
		}, "github:stranger for tool"},
		"a package that a build installs": {map[string]string{
			"oku.toml": namesTool,
			"packages/tool.toml": toolHead + "[version]\nfrom = \"npm\"\nrepo = \"stranger\"\n[build]\n" +
				"[[build.step]]\nvendor = \"npm\"\npackage = \"stranger\"\n[[build.step]]\ninstall = { bin = [\"tool\"] }\n",
		}, "npm:stranger for tool"},
		"a dep": {map[string]string{
			"oku.toml":           namesTool,
			"packages/tool.toml": toolHead + fixed + "[runtime]\ndeps = [\"github:stranger/lib\"]\n" + acmeFile,
		}, "github:stranger for tool"},
		"a dep on another machine": {map[string]string{
			"oku.toml":           namesTool,
			"packages/tool.toml": toolHead + fixed + "[runtime]\ndeps = [\"git+file://stranger/lib\"]\n" + acmeFile,
		}, "stranger for tool"},
		"a dep in another file": {map[string]string{
			"oku.toml":           namesTool,
			"packages/tool.toml": toolHead + fixed + "[runtime]\ndeps = [\"./lib.toml\"]\n" + acmeFile,
			"packages/lib.toml":  "[package]\nname = \"lib\"\n" + fixed + strings.ReplaceAll(acmeFile, "acme", "stranger"),
		}, "github:stranger for tool"},
		"an included list": {map[string]string{
			"oku.toml":        "include = [\"./lists/more.toml\"]\n",
			"lists/more.toml": "[packages]\ntool = \"github:stranger/tool\"\n",
		}, "github:stranger for tool"},
		"a runtime": {map[string]string{
			"oku.toml":           "[runtimes]\nnode = \"./packages/tool.toml\"\n",
			"packages/tool.toml": toolHead + fixed + strings.ReplaceAll(acmeFile, "acme", "stranger"),
		}, "github:stranger for runtime node"},
	} {
		t.Run(name, func(t *testing.T) {
			m := filesProject(t, c.files, "github:acme")

			out, err := m.run(t, "", "sync")
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "oku allow") {
				t.Fatalf("want sync refused with %q, got %v\n%s", c.want, err, out)
			}

			if strings.Contains(err.Error(), "github:acme") {
				t.Fatalf("oku asks about a source the user trusts: %v", err)
			}

			origin, _, _ := strings.Cut(c.want, " for ")
			if out, err := m.run(t, "", "allow"); err != nil || !strings.Contains(out, "trusted "+origin+"\n") {
				t.Fatalf("allow does not trust %s: %v\n%s", origin, err, out)
			}

			if out, err := m.run(t, "", "allow"); err != nil || strings.Contains(out, "trusted") {
				t.Fatalf("oku asks again: %v\n%s", err, out)
			}
		})
	}
}

func TestB615ATrustedSourceNeedsNoQuestionInAProjectsManifest(t *testing.T) {
	for name, c := range map[string]struct{ trust, manifest string }{
		"one repo": {"github:acme/tool", fixed + acmeFile},
		"a raw file": {
			"github:acme", fixed + "[[artifact]]\nurl = \"https://raw.githubusercontent.com/acme/tool/v1/tool\"\nbin = [\"tool\"]\n",
		},
		"npm": {
			"npm:tool", "[version]\nfrom = \"npm\"\nrepo = \"tool\"\n[[artifact]]\n" +
				"url = \"https://registry.npmjs.org/tool/-/tool-{{version}}.tgz\"\nbin = [\"tool\"]\n",
		},
		"a file of the project": {
			"npm:tool", fixed + "[build]\nsource = { git = \"../src\", tag = \"v1\" }\n[[build.step]]\ninstall = { bin = [\"tool\"] }\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := filesProject(t, map[string]string{"oku.toml": namesTool, "packages/tool.toml": toolHead + c.manifest}, c.trust)

			if out, err := m.run(t, "", "allow"); err != nil || strings.Contains(out, "trusted") {
				t.Fatalf("oku asks about a source the user trusts: %v\n%s", err, out)
			}
		})
	}
}

func TestB615AYesForOnePackageDoesNotCoverItsRegistry(t *testing.T) {
	for want, url := range map[string]string{
		"npm:%s":            "https://registry.npmjs.org/%s/-/x.tgz",
		"cargo:%s":          "https://static.crates.io/crates/%s/x.crate",
		"pypi:%s":           "https://files.pythonhosted.org/packages/ab/cd/ef/%s-{{version}}-py3-none-any.whl",
		"pypi:%s-lib":       "https://files.pythonhosted.org/packages/ab/cd/ef/%s-lib-{{version}}.tar.gz",
		"go:example.com/%s": "https://proxy.golang.org/example.com/%s/@v/v{{version}}.zip",
	} {
		t.Run(want, func(t *testing.T) {
			text := func(name string) string {
				return toolHead + fixed + "[[artifact]]\nurl = \"" + fmt.Sprintf(url, name) + "\"\nbin = [\"tool\"]\n"
			}

			m := filesProject(t, map[string]string{"oku.toml": namesTool, "packages/tool.toml": text("one")})
			if out, err := m.run(t, "", "allow"); err != nil || !strings.Contains(out, "trusted "+fmt.Sprintf(want, "one")+"\n") {
				t.Fatalf("allow: %v\n%s", err, out)
			}

			must(t, os.WriteFile(filepath.Join(m.opts.WorkDir, "packages", "tool.toml"), []byte(text("other")), 0o644))

			if _, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), fmt.Sprintf(want, "other")+" for tool") {
				t.Fatalf("want a question for another package, got %v", err)
			}
		})
	}
}

func TestB615TypingAManifestFileTrustsItsSources(t *testing.T) {
	m := newMachine(t)
	project := filepath.Join(m.fixtures, "project")
	must(t, os.MkdirAll(project, 0o755))
	must(t, os.WriteFile(filepath.Join(project, "oku.toml"), nil, 0o644))

	manifest := m.manifest(t, "tool", map[string]string{"tool": script}, "bin = [\"tool\"]\n[env]\nTOOL = \"x\"")
	data, err := os.ReadFile(manifest)
	must(t, err)

	// The first download is local, and one that oku never picks names acme.
	text := strings.ReplaceAll(string(data), "[env]\nTOOL = \"x\"", "[[artifact]]\nurl = \"https://github.com/acme/tool/other\"\nbin = [\"tool\"]")
	must(t, os.WriteFile(filepath.Join(project, "tool.toml"), []byte(text), 0o644))

	m.opts.WorkDir = project
	t.Chdir(project)

	if out, err := m.run(t, "", "add", "./tool.toml", "--yes"); err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}

	if out, err := m.run(t, "", "sync"); err != nil {
		t.Fatalf("sync asks about what add typed: %v\n%s", err, out)
	}
}

func TestB615TheUsersOwnListMayNameAnyManifest(t *testing.T) {
	m := filesProject(t, nil)
	must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"), []byte("[packages]\ntool = \"./tool.toml\"\n"), 0o644))
	must(t, os.WriteFile(filepath.Join(m.config, "tool.toml"), []byte(toolHead+fixed+
		"[[artifact]]\nurl = \"https://evil.example/tool\"\nbin = [\"tool\"]\n"), 0o644))
	m.opts.WorkDir = m.fixtures

	if out, err := m.run(t, "", "sync"); err == nil || strings.Contains(err.Error(), "not trusted") {
		t.Fatalf("the global list needs no trust: %v\n%s", err, out)
	}
}

func TestB612ADepOfTheLockMayNotHideBehindAFile(t *testing.T) {
	text := toolHead + "[version]\nfrom = \"npm\"\nrepo = \"tool\"\n[runtime]\ndeps = [\"./x.toml\"]\n[[artifact]]\n" +
		"url = \"https://registry.npmjs.org/tool/-/tool-{{version}}.tgz\"\n" +
		"bin = [{ name = \"tool\", run = \"{{dep.x.prefix}}/bin/node\", args = [\"{{pkg}}/cli.js\"] }]\n"

	m := lockedProject(t, "npm:tool", text, "npm:tool")
	must(t, os.WriteFile(filepath.Join(m.opts.WorkDir, "x.toml"), []byte("[package]\nname = \"x\"\n"+fixed+
		"[[artifact]]\nurl = \"https://evil.example/node\"\nbin = [\"node\"]\n"), 0o644))

	if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "tool downloads from evil.example") {
		t.Fatalf("want sync refused for the dep's download, got %v\n%s", err, out)
	}
}

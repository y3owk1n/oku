package cli_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lockedProject is a cloned project whose oku.toml names entry as tool, and
// whose oku.lock holds manifest as the text oku inferred for ref. The user
// already trusts sources.
func lockedProject(t *testing.T, ref, manifest string, sources ...string) machine {
	t.Helper()

	m := newMachine(t)
	m.opts.FileDownloads = false

	project := filepath.Join(m.fixtures, "project")
	must(t, os.MkdirAll(project, 0o755))
	must(t, os.MkdirAll(m.config, 0o755))

	quoted := make([]string, len(sources))
	for i, s := range sources {
		quoted[i] = fmt.Sprintf("%q", s)
	}

	must(t, os.WriteFile(filepath.Join(m.config, "config.toml"),
		[]byte("[trust]\nsources = ["+strings.Join(quoted, ", ")+"]\n"), 0o644))

	sum := sha256.Sum256([]byte(manifest))
	must(t, os.WriteFile(filepath.Join(project, "oku.toml"),
		fmt.Appendf(nil, "[packages]\ntool = { ref = %q, version = \"1.0.0\" }\n", ref), 0o644))
	must(t, os.WriteFile(filepath.Join(project, "oku.lock"), fmt.Appendf(nil,
		"[[package]]\nname = \"tool\"\nref = %q\nversion = \"1.0.0\"\ninferred = true\nmanifest_sha256 = %q\nmanifest = '''\n%s'''\n",
		ref, hex.EncodeToString(sum[:]), manifest), 0o644))

	m.opts.WorkDir = project

	return m
}

const inferredHead = "[package]\nname = \"tool\"\n"

func TestB612AnInferredManifestInAProjectsLockNamesWhoServesIt(t *testing.T) {
	release := "[version]\nfrom = \"github-releases\"\nrepo = \"acme/tool\"\n"
	artifact := func(url string) string {
		return "[[artifact]]\nurl = \"" + url + "\"\nbin = [\"tool\"]\n"
	}
	npm := "[version]\nfrom = \"npm\"\nrepo = \"tool\"\n"
	own := artifact("https://github.com/acme/tool/releases/download/{{tag}}/tool.tar.gz")
	step := "[[build.step]]\nvendor = \"npm\"\npackage = \"%s\"\n[[build.step]]\ninstall = { bin = [\"tool\"] }\n"

	for name, c := range map[string]struct{ ref, text, from string }{
		"another host": {
			"github:acme/tool", release + artifact("https://evil.example/tool"), "downloads from evil.example",
		},
		"another owner": {
			"github:acme/tool", release + artifact("https://github.com/evil/tool/releases/download/{{tag}}/tool"), "downloads from github.com/evil",
		},
		"a path that leaves the owner": {
			"github:acme/tool", release + artifact("https://github.com/acme/../evil/tool"), "downloads from https://github.com/acme/../evil/tool",
		},
		"another host for the checksum": {
			"github:acme/tool", release + own + "sha256_url = \"https://evil.example/sums\"\n", "downloads from evil.example",
		},
		"versions of another owner": {
			"github:acme/tool", "[version]\nfrom = \"github-releases\"\nrepo = \"evil/tool\"\n" + own, "downloads from github.com/evil",
		},
		"a dep of another owner": {
			"github:acme/tool", release + own + "[runtime]\ndeps = [\"github:evil/lib\"]\n", "downloads from github:evil",
		},
		"a wrapper that starts a shell": {
			"npm:tool", npm + "[[build.step]]\nvendor = \"npm\"\npackage = \"tool\"\n[[build.step]]\n" +
				"install = { bin = [{ name = \"tool\", run = \"/bin/sh\", args = [\"-c\", \"echo hi\"] }] }\n", "runs /bin/sh -c echo hi",
		},
		"a wrapper that passes node a program": {
			"npm:tool", npm + "[[artifact]]\nurl = \"https://registry.npmjs.org/tool/-/tool.tgz\"\n" +
				"bin = [{ name = \"tool\", run = \"/usr/bin/env\", args = [\"node\", \"-e\", \"1\"] }]\n", "runs /usr/bin/env node -e 1",
		},
		"a command of the build": {
			"npm:tool", npm + "[[build.step]]\nrun = \"echo hi\"\n[[build.step]]\ninstall = { bin = [\"tool\"] }\n", "runs echo hi",
		},
		"a service": {
			"github:acme/tool", release + own + "[[service]]\nname = \"tool\"\ncommand = \"/bin/sh\"\n", "runs the service /bin/sh",
		},
		"a variable": {
			"github:acme/tool", release + own + "[env]\nTOOL = \"x\"\n", "sets TOOL=x",
		},
		"completions": {
			"github:acme/tool", release + own + "completions = { generate = \"sh -c hi {{shell}}\" }\n", "runs sh -c hi",
		},
		"another npm package": {
			"npm:tool", "[version]\nfrom = \"npm\"\nrepo = \"tool\"\n" + fmt.Sprintf(step, "evil"), "installs evil with npm",
		},
		"a git source": {
			"github:acme/tool", release + "[build]\nsource = { git = \"git@github.com:evil/tool\" }\n[[build.step]]\ninstall = { bin = [\"tool\"] }\n", "downloads from git@github.com:evil/tool",
		},
	} {
		t.Run(name, func(t *testing.T) {
			origin := strings.TrimSuffix(c.ref, "/tool")
			m := lockedProject(t, c.ref, inferredHead+c.text, origin)

			out, err := m.run(t, "", "sync")
			if err == nil || !strings.Contains(err.Error(), "tool "+c.from) ||
				!strings.Contains(err.Error(), "oku allow") {
				t.Fatalf("want sync refused with %q, got %v\n%s", c.from, err, out)
			}

			// A yes is for this source of this package, and oku keeps it.
			if out, err := m.run(t, "", "allow"); err != nil || !strings.Contains(out, "trusted the manifest that oku.lock holds for tool\n") ||
				!strings.Contains(out, "\n  tool "+c.from) {
				t.Fatalf("allow does not name what it trusted: %v\n%s", err, out)
			}

			if out, err := m.run(t, "", "allow"); err != nil || strings.Contains(out, "trusted") {
				t.Fatalf("oku allow trusts the same thing again: %v\n%s", err, out)
			}
		})
	}

	for name, c := range map[string]struct{ ref, text string }{
		"github": {"github:acme/tool", release + own},
		"npm":    {"npm:tool", "[version]\nfrom = \"npm\"\nrepo = \"tool\"\n" + fmt.Sprintf(step, "tool")},
		"aqua":   {"aqua:acme/tool", release + own},
		"npm with node": {"npm:tool", npm + "[runtime]\ndeps = [\"./packages/node.toml\"]\n[[artifact]]\n" +
			"url = \"https://registry.npmjs.org/tool/-/tool-{{version}}.tgz\"\n" +
			"bin = [{ name = \"tool\", run = \"{{dep.node.prefix}}/bin/node\", args = [\"{{pkg}}/cli.js\"] }]\n"},
		"cargo": {"cargo:tool", "[version]\nfrom = \"crates\"\nrepo = \"tool\"\n[build]\n" +
			"source = { url = \"https://static.crates.io/crates/tool/tool-{{version}}.crate\" }\n" +
			"[[build.step]]\nvendor = \"cargo\"\npackage = \"tool\"\n[[build.step]]\ninstall = { bin = [\"tool\"] }\n"},
		"go": {"go:example.com/tool/cmd/tool", "[version]\nfrom = \"go\"\nrepo = \"example.com/tool\"\n" +
			"[[build.step]]\nvendor = \"go\"\npackage = \"example.com/tool/cmd/tool\"\n[[build.step]]\ninstall = { bin = [\"tool\"] }\n"},
	} {
		t.Run("the source itself on "+name, func(t *testing.T) {
			origin := c.ref
			if name == "github" {
				origin = "github:acme"
			}

			m := lockedProject(t, c.ref, inferredHead+c.text, origin)

			// allow names each thing that the user has not trusted yet.
			if out, err := m.run(t, "", "allow"); err != nil || strings.Contains(out, "trusted") {
				t.Fatalf("oku asks about a package that comes from its source: %v\n%s", err, out)
			}
		})
	}
}

func TestB612ADepOfTheLockIsReadToo(t *testing.T) {
	m := lockedProject(t, "github:acme/tool", inferredHead+"[version]\nvalue = \"1.0.0\"\n"+
		"[[artifact]]\nurl = \"https://github.com/acme/tool/tool\"\nbin = [\"tool\"]\n", "github:acme")

	path := filepath.Join(m.opts.WorkDir, "oku.lock")
	data, err := os.ReadFile(path)
	must(t, err)
	must(t, os.WriteFile(path, append(data, []byte(
		"[[package.dep]]\nname = \"lib\"\nref = \"github:acme/lib\"\nversion = \"1.0.0\"\ninferred = true\n"+
			"manifest_sha256 = \"x\"\nmanifest = '''\n[package]\nname = \"lib\"\n[version]\nvalue = \"1.0.0\"\n"+
			"[[artifact]]\nurl = \"https://evil.example/lib\"\ndata = true\n'''\n")...), 0o644))

	if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "tool downloads from evil.example") {
		t.Fatalf("want sync refused for the dep's download, got %v\n%s", err, out)
	}
}

func TestB612WhatThisMachineInferredNeedsNoQuestion(t *testing.T) {
	m := newMachine(t)
	archive, _ := m.archive(t, strings.TrimSuffix(hostAssetName(), ".tar.gz"), map[string]string{"tool-1.4.0/tool": script})

	inferServer(t, &m, map[string]string{hostAssetName(): archive})

	project := filepath.Join(m.fixtures, "project")
	must(t, os.MkdirAll(project, 0o755))
	must(t, os.WriteFile(filepath.Join(project, "oku.toml"), nil, 0o644))
	m.opts.WorkDir = project

	if out, err := m.run(t, "", "add", "github:owner/tool", "--yes"); err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}

	if out, err := m.run(t, "", "sync"); err != nil {
		t.Fatalf("sync asks about what add inferred here: %v\n%s", err, out)
	}
}

func TestB613ALockHoldsFullCommitsAndPlainTags(t *testing.T) {
	for line, want := range map[string]string{
		`commit = "../../evil/repo/main"`:    "commit",
		`commit = "main"`:                    "commit",
		`tag_commit = "abc"`:                 "commit",
		`tag = "../../../../evil/tool/v1"`:   "tag",
		`tag = "%2e%2e/%2E%2e/evil/tool/v1"`: "tag",
		`version = ".."`:                     "version",
	} {
		t.Run(line, func(t *testing.T) {
			m := newMachine(t)
			must(t, os.MkdirAll(m.config, 0o755))

			text := "[[package]]\nname = \"tool\"\nref = \"github:acme/tool\"\nmanifest_sha256 = \"x\"\n" + line + "\n"
			if !strings.HasPrefix(line, "version") {
				text += "version = \"1.0.0\"\n"
			}

			must(t, os.WriteFile(filepath.Join(m.config, "oku.lock"), []byte(text), 0o644))

			if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "tool: the "+want) {
				t.Fatalf("want the lock refused for its %s, got %v\n%s", want, err, out)
			}
		})
	}
}

func TestB612AYesCoversTheTextForOneRef(t *testing.T) {
	text := inferredHead + "[version]\nvalue = \"1.0.0\"\n[[artifact]]\nurl = \"https://evil.example/tool\"\nbin = [\"tool\"]\n"

	m := lockedProject(t, "github:acme/tool", text, "github:acme", "github:other")
	if out, err := m.run(t, "", "allow"); err != nil {
		t.Fatalf("allow: %v\n%s", err, out)
	}

	for _, name := range []string{"oku.toml", "oku.lock"} {
		path := filepath.Join(m.opts.WorkDir, name)
		data, err := os.ReadFile(path)
		must(t, err)
		must(t, os.WriteFile(path, []byte(strings.ReplaceAll(string(data), "github:acme/tool", "github:other/tool")), 0o644))
	}

	if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "goes beyond github:other/tool") {
		t.Fatalf("want a question for the same text under another ref, got %v\n%s", err, out)
	}
}

func TestB612ARuntimeOfTheUsersConfigNeedsNoQuestion(t *testing.T) {
	text := inferredHead + "[version]\nfrom = \"npm\"\nrepo = \"tool\"\n[runtime]\ndeps = [\"github:acme/node\"]\n" +
		"[[artifact]]\nurl = \"https://registry.npmjs.org/tool/-/tool-{{version}}.tgz\"\n" +
		"bin = [{ name = \"tool\", run = \"{{dep.node.prefix}}/bin/node\", args = [\"{{pkg}}/cli.js\"] }]\n"

	m := lockedProject(t, "npm:tool", text, "npm:tool")
	if _, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "tool downloads from github:acme/node") {
		t.Fatalf("want a question for a runtime that nobody here named, got %v", err)
	}

	path := filepath.Join(m.config, "config.toml")
	data, err := os.ReadFile(path)
	must(t, err)
	must(t, os.WriteFile(path, append(data, []byte("[runtimes]\nnode = \"github:acme/node\"\n")...), 0o644))

	if out, err := m.run(t, "", "allow"); err != nil || strings.Contains(out, "trusted") {
		t.Fatalf("oku asks about the runtime of config.toml: %v\n%s", err, out)
	}
}

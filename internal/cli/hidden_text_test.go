package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// hides is text for a TOML string that conceals what follows it on a terminal,
// reverses the text, and starts a new line. oku's own colours use neither code.
const hides = `z\u001b[8m\u202e\nforged`

func shows(out string) bool {
	return strings.Contains(out, "\x1b[8m") || strings.ContainsRune(out, '\u202e')
}

func TestB618TextFromAListReachesTheTerminalWithoutEscapeCodes(t *testing.T) {
	for name, colour := range map[string]string{"plain": "", "in colour": "1"} {
		t.Run(name, func(t *testing.T) {
			m := newMachine(t)
			t.Setenv("FORCE_COLOR", colour)

			pkg := m.namedManifest(t, "tool", "tool", "tool")
			body, err := os.ReadFile(pkg)
			must(t, err)
			must(t, os.WriteFile(pkg, []byte(strings.Replace(string(body), "1.2.3", `1.2.3\u202e`, 1)), 0o644))
			must(t, os.MkdirAll(m.config, 0o755))

			write := func(text string) {
				must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"), []byte(strings.ReplaceAll(text, "@", hides)), 0o644))
			}
			said := map[string]bool{}
			run := func(args ...string) {
				out, _ := m.run(t, "n\n", args...)
				if shows(out) {
					t.Errorf("oku %v prints raw text:\n%q", args, out)
				}

				if strings.Contains(out, "\nforged") {
					t.Errorf("oku %v prints a line that a name made up:\n%q", args, out)
				}

				if strings.Contains(out, `\u202e`) {
					said[args[0]] = true
				}
			}

			write("[packages]\ntool = \"" + pkg + "\"\n[files]\n\"{{home}}/@\" = { text = \"one\\n\" }\n")

			for _, args := range [][]string{
				{"sync", "--dry-run"},
				{"sync"},
				{"list"},
				{"list", "--files"},
				{"info", "tool"},
				{"why", "tool"},
				{"which", "tool"},
				{"outdated"},
				{"doctor"},
				{"generations"},
				{"du"},
				{"du", "--packages"},
				{"verify"},
				{"add", pkg, "--dry-run"},
			} {
				run(args...)
			}

			write("[files]\n\"{{home}}/@\" = { text = \"@\\n\" }\n")

			for _, args := range [][]string{
				{"sync", "--dry-run"}, {"sync"}, {"generations"}, {"diff"}, {"diff", "--markdown"}, {"rollback"}, {"gc", "--dry-run"},
			} {
				run(args...)
			}

			write("[settings.\"com.example.@\"]\n\"@\" = \"@\"\n")
			run("list")

			for _, command := range []string{"sync", "list", "info", "add", "generations", "diff"} {
				if !said[command] {
					t.Errorf("oku %s never printed the text, so this test proves nothing about it", command)
				}
			}
		})
	}
}

func TestB618TheTrustQuestionShowsEachSourceOnItsOwnLine(t *testing.T) {
	m := newMachine(t)
	m.opts.Interactive = yes()
	m.opts.FileDownloads = false
	m.hookProject(t)
	must(t, os.WriteFile(filepath.Join(m.opts.WorkDir, "oku.toml"),
		[]byte("[packages]\n\""+hides+"\" = \"github:acme/tool\"\n"), 0o644))

	out, err := m.run(t, "n\n", "sync")
	if err == nil || shows(out) || !strings.Contains(out, `github:acme for z\x1b[8m\u202e\nforged`) {
		t.Fatalf("want one line that names the package, got %v\n%q", err, out)
	}
}

func TestB618TheHookPrintsAProblemWithoutEscapeCodes(t *testing.T) {
	m := newMachine(t)
	must(t, os.MkdirAll(m.config, 0o755))
	must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"), []byte("[env]\n\"a\\u001b[8m b\\\\e[8m\" = \"x\"\n"), 0o644))

	for _, shell := range []string{"zsh", "bash", "fish"} {
		t.Run(shell, func(t *testing.T) {
			path, err := exec.LookPath(shell)
			if err != nil {
				t.Skip("no " + shell)
			}

			out, err := exec.Command(path, "-c", m.stdout(t, "env", "--shell", shell)).CombinedOutput()
			if err != nil || shows(string(out)) || !strings.Contains(string(out), `a\x1b[8m b\e[8m`) {
				t.Fatalf("want the problem as plain text, got %v\n%q", err, out)
			}
		})
	}
}

func TestB618AChangedIncludeShowsHiddenCharacters(t *testing.T) {
	m := newMachine(t)
	must(t, os.MkdirAll(m.fixtures, 0o755))
	commit := listRepo(t, m, "[files]\n\"{{home}}/one\" = { text = \"1\" }\n")

	if out, err := m.run(t, "", "sync"); err != nil {
		t.Fatalf("sync: %v\n%s", err, out)
	}

	commit("[files]\n\"{{home}}/one\" = { text = \"1\" }\n\"{{home}}/two\" = { text = \"a\u202eb\" }\n")

	out, err := m.run(t, "", "update")
	if err == nil || shows(out) || !strings.Contains(out, `"{{home}}/two" = { text = "a\u202eb" }`) {
		t.Fatalf("want the added line with its hidden character named, got %v\n%q", err, out)
	}
}

func TestB618CompletionLeavesOutANameThatNoPackageCanHave(t *testing.T) {
	m := newMachine(t)
	m.hookProject(t)
	must(t, os.WriteFile(filepath.Join(m.opts.WorkDir, "oku.lock"), []byte(
		"version = 1\n[[package]]\nname = \""+hides+"\"\nref = \"github:acme/tool\"\n"+
			"[[package]]\nname = \"tool\"\nref = \"github:acme/tool\"\n",
	), 0o644))

	if out := m.stdout(t, "__complete", "info", ""); !strings.HasPrefix(out, "tool\n:") {
		t.Fatalf("want only tool, got %q", out)
	}
}

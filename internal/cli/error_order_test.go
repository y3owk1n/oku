package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Go reads a map in random order, so each file has two mistakes in one table.
func TestB607AFileWithTwoMistakesGivesTheSameErrorOnEveryRun(t *testing.T) {
	const pkg = "[package]\nname = \"tool\"\n[version]\nvalue = \"1.0.0\"\n"

	const artifact = "[[artifact]]\nurl = \"https://example.com/tool.tar.gz\"\n"

	const bin = "bin = [\"tool\"]\n"

	for name, text := range map[string]string{
		"env":         pkg + artifact + bin + "[env]\nLD_PRELOAD = \"a\"\nPATH = \"b\"\n",
		"host entry":  pkg + artifact + bin + "[host]\ncc = { brew = \"gcc\", port = \"gcc\" }\n",
		"app":         pkg + artifact + "app = [{ path = \"a\", title = \"b\", image = \"c\" }]\n",
		"bin":         pkg + artifact + "bin = [{ name = \"a\", path = \"b\", mode = \"c\", owner = \"d\" }]\n",
		"completions": pkg + artifact + bin + "completions = { bash = 1, zsh = 2 }\n",
		"dep":         pkg + artifact + bin + "[runtime]\ndeps = [{ ref = \"a\", tag = \"b\", hash = \"c\" }]\n",
		"when":        pkg + artifact + bin + "[build]\nwhen = { first = \"a\", second = \"b\" }\n",
	} {
		t.Run("manifest "+name, func(t *testing.T) {
			m := newMachine(t)
			path := filepath.Join(m.fixtures, "tool.toml")
			must(t, os.WriteFile(path, []byte(text), 0o644))
			sameError(t, m, "manifest", "lint", path)
		})
	}

	for name, text := range map[string]string{
		"env":          "[env]\n\"A-A\" = \"a\"\n\"B-B\" = \"b\"\n",
		"env value":    "[env]\nA = { first = \"a\", second = \"b\" }\n",
		"env file":     "[[env.file]]\npath = \".env\"\nfirst = 1\nsecond = 2\n",
		"runtimes":     "[runtimes]\nnode = 1\npython = 2\n",
		"lock":         "[lock]\nfirst = 1\nsecond = 2\n",
		"secrets":      "[secrets]\na = 1\nb = 2\n",
		"host":         "[host]\na = 1\nb = 2\n",
		"packages":     "[packages]\na = 1\nb = 2\n",
		"when":         "[packages]\na = { ref = \"github:a/a\", when = { first = \"a\", second = \"b\" } }\n",
		"defaults":     "[defaults]\n\"com.a\" = 1\n\"com.b\" = 2\n",
		"vars":         "[vars]\na = 1\nb = 2\n",
		"file vars":    "[files.\"~/.a\"]\nrender = \"a\"\nvars = { a = 1, b = 2 }\n",
		"file keys":    "[files.\"~/.a\"]\ntext = \"a\"\nfirst = 1\nsecond = 2\n",
		"include keys": "include = [{ ref = \"./a.toml\", first = 1, second = 2 }]\n",
	} {
		t.Run("list "+name, func(t *testing.T) {
			m := newMachine(t)
			must(t, os.MkdirAll(m.config, 0o755))
			must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"), []byte(text), 0o644))
			sameError(t, m, "sync", "--dry-run")
		})
	}

	for name, text := range map[string]string{
		"forge hosts": "[forge.hosts]\n\"a.example.com\" = \"x\"\n\"b.example.com\" = \"y\"\n",
		"network":     "[network]\nallow = [\"a b\"]\nprivate = [\"c d\"]\n",
	} {
		t.Run("config "+name, func(t *testing.T) {
			m := newMachine(t)
			must(t, os.MkdirAll(m.config, 0o755))
			must(t, os.WriteFile(filepath.Join(m.config, "config.toml"), []byte(text), 0o644))
			sameError(t, m, "list")
		})
	}
}

func TestB607AnArtifactThatNamesTwoMissingFilesGivesTheSameErrorOnEveryRun(t *testing.T) {
	for _, outputs := range []string{
		"lib = [\"a.a\"]\ninclude = [\"b.h\"]\nshare = [\"c\"]\n",
		"bin = [\"tool\"]\ncompletions = { bash = \"a\", fish = \"b\", zsh = \"c\" }\n",
	} {
		m := newMachine(t)
		archive, sum := m.archive(t, "tool", map[string]string{"tool": script})
		path := filepath.Join(m.fixtures, "tool.toml")
		must(t, os.WriteFile(path, fmt.Appendf(nil, `[package]
name = "tool"
[version]
value = "1.0.0"
[[artifact]]
url = %q
sha256 = %q
%s`, "file://"+archive, sum, outputs), 0o644))
		sameError(t, m, "add", path)
	}
}

func sameError(t *testing.T, m machine, args ...string) {
	t.Helper()

	// Only the first run says that it downloads something.
	_, _ = m.run(t, "", args...)

	var first string

	for i := range 30 {
		out, err := m.run(t, "", args...)
		if err == nil {
			t.Fatalf("no error for the mistakes:\n%s", out)
		}

		out += err.Error()
		if i == 0 {
			first = out
		}

		if out != first {
			t.Fatalf("run %d gives another error:\n%s\nthe first run gave:\n%s", i+1, out, first)
		}
	}
}

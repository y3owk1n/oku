package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestB632AValueOfTheWrongTypeIsAnError covers the values that oku left out
// without a word, so a pin or an argument was lost.
func TestB632AValueOfTheWrongTypeIsAnError(t *testing.T) {
	m := newMachine(t)

	const head = "[package]\nname = \"tool\"\ndescription = \"a tool\"\n[version]\nvalue = \"1.0.0\"\n"

	artifact := func(bin string) string {
		return head + "[[artifact]]\nurl = \"https://example.com/tool\"\nsha256 = \"" +
			strings.Repeat("a", 64) + "\"\nbin = [" + bin + "]\n"
	}

	for _, tt := range []struct{ name, text, want string }{
		{"a runtime dep", head + "[runtime]\ndeps = [{ ref = \"github:a/b\", version = 22 }]\n", "version wants a string"},
		{"a build dep", head + "[build]\ndeps = [{ ref = \"github:a/b\", version = 3.1 }]\n", "version wants a string"},
		{"the args of a program", artifact(`{ name = "tool", run = "node", args = "x.js" }`), "args wants an array of strings"},
		{"run beside path", artifact(`{ name = "tool", path = "tool", run = 1 }`), "run wants a string"},
	} {
		path := filepath.Join(t.TempDir(), "oku.pkg.toml")
		if err := os.WriteFile(path, []byte(tt.text), 0o644); err != nil {
			t.Fatal(err)
		}

		if out, err := m.run(t, "", "manifest", "lint", path); err == nil || !strings.Contains(out+err.Error(), tt.want) {
			t.Errorf("%s: lint printed %q, %v, want %q", tt.name, out, err, tt.want)
		}
	}

	m.writeFilesList(t, "[runtimes]\nnode = { ref = \"./node.toml\", version = 22 }\n")

	if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "runtimes.node: version wants a string") {
		t.Errorf("sync printed %q, %v, want the runtime's version refused", out, err)
	}
}

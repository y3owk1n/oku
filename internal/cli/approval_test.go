package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const buildsTool = "[[build.step]]\nrun = \"printf '#!/bin/sh\\necho built\\n' > tool && chmod +x tool\"\n" +
	"[[build.step]]\ninstall = { bin = [\"tool\"] }\n"

func TestB616AYesToVariablesDoesNotCoverTheBuild(t *testing.T) {
	m := newMachine(t)
	m.opts.Interactive = yes()
	path := m.buildManifest(t, true, "", buildsTool+"[env]\nTOOL = \"x\"\n")

	out, err := m.run(t, "y\n", "add", path)
	if err != nil || !strings.Contains(out, "TOOL = x") {
		t.Fatalf("want a question about the variable: %v\n%s", err, out)
	}

	out, err = m.run(t, "n\n", "add", path, "--from-source")
	if err == nil || !strings.Contains(out, "echo built") {
		t.Fatalf("want a question about the build, got %v\n%s", err, out)
	}

	if out, err = m.run(t, "y\n", "add", path, "--from-source"); err != nil {
		t.Fatalf("add --from-source: %v\n%s", err, out)
	}

	// The build question showed the variable too, so neither asks again.
	for _, args := range [][]string{{"add", path, "--from-source"}, {"add", path}} {
		if out, err := m.run(t, "", args...); err != nil || strings.Contains(out, "echo built") {
			t.Fatalf("oku asks again for %v: %v\n%s", args, err, out)
		}
	}
}

func TestB616AnApprovalOfAnOlderOku(t *testing.T) {
	for name, c := range map[string]struct {
		env  string
		asks bool
	}{
		"of a manifest that only builds":   {"", false},
		"of one that also sets a variable": {"[env]\nTOOL = \"x\"\n", true},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMachine(t)
			m.opts.Interactive = yes()
			path := m.buildManifest(t, false, "", buildsTool+c.env)
			data, err := os.ReadFile(path)
			must(t, err)

			trust := filepath.Join(m.data, "trust")
			must(t, os.MkdirAll(trust, 0o755))
			must(t, os.WriteFile(filepath.Join(trust, "approvals.toml"), []byte(
				"[[approval]]\nname = \"tool\"\nmanifest_sha256 = \""+digestOf(data)+"\"\napproved_at = 2026-01-01T00:00:00Z\n",
			), 0o644))

			out, err := m.run(t, "n\n", "add", path)
			if asked := err != nil && strings.Contains(out, "echo built"); asked != c.asks {
				t.Fatalf("asked is %v, want %v: %v\n%s", asked, c.asks, err, out)
			}
		})
	}
}

func TestB617TheApprovalShowsTheEnvAndTheShellOfAStep(t *testing.T) {
	m := newMachine(t)
	m.opts.Interactive = yes()
	path := m.buildManifest(t, false, "", "[[build.step]]\nrun = \"echo hi\"\nshell = \"bash\"\n"+
		"env = { BASH_ENV = \"./x.sh\", OTHER = \"a\\u202eb\\u200bc\" }\n[[build.step]]\ninstall = { bin = [\"tool\"] }\n")

	out, err := m.run(t, "n\n", "add", path)
	if err == nil {
		t.Fatalf("a no should stop the build:\n%s", out)
	}

	for _, want := range []string{"in bash", "BASH_ENV = ./x.sh", `OTHER = a\u202eb\u200bc`} {
		if !strings.Contains(out, want) {
			t.Errorf("the question does not show %q:\n%s", want, out)
		}
	}
}

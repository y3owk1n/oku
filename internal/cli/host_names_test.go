package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/y3owk1n/oku/internal/host"
)

func TestB609AHostPackageIsANameAndNothingElse(t *testing.T) {
	m := newMachine(t)
	must(t, os.MkdirAll(m.config, 0o755))

	var asked []string

	m.opts.Host = &host.System{Manager: "dnf", Installed: func(pkg string) (bool, error) {
		asked = append(asked, pkg)

		return false, nil
	}}

	list := func(name string) {
		t.Helper()

		must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"),
			fmt.Appendf(nil, "[host]\nlib = { dnf = %q }\n", name), 0o644))
	}

	for _, name := range []string{"--version", "-a", "gcc; id", "gcc && id", "$(id)", "`id`", "gcc id", "gcc\nid", "a'b", "%(id)"} {
		list(name)

		if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "host.lib.dnf") {
			t.Fatalf("sync took the package name %q: %v\n%s", name, err, out)
		}
	}

	archive, sum := m.archive(t, "tool", map[string]string{"tool": script})
	tool := filepath.Join(m.fixtures, "tool.toml")
	must(t, os.WriteFile(tool, fmt.Appendf(nil, "[package]\nname = \"tool\"\n[version]\nvalue = \"1.0.0\"\n"+
		"[host]\nlib = { dnf = \"--version\" }\n[[artifact]]\nurl = \"file://%s\"\nsha256 = %q\nbin = [\"tool\"]\n",
		archive, sum), 0o644))

	if out, err := m.run(t, "", "add", tool); err == nil || !strings.Contains(err.Error(), "host.lib.dnf") {
		t.Fatalf("add took a manifest with the package name --version: %v\n%s", err, out)
	}

	if len(asked) > 0 {
		t.Fatalf("oku asked the package manager about %q", asked)
	}

	for name, shown := range map[string]string{
		"gcc-c++":             "gcc-c++",
		"libfoo:arm64":        "libfoo:arm64",
		"/usr/bin/cc":         "/usr/bin/cc",
		"pkgconfig(gl)":       "'pkgconfig(gl)'",
		"libGL.so.1()(64bit)": "'libGL.so.1()(64bit)'",
		"perl(Foo::Bar)":      "'perl(Foo::Bar)'",
		"glibc>=2.30":         "'glibc>=2.30'",
	} {
		list(name)

		out, err := m.run(t, "", "sync")
		if err != nil || !strings.Contains(out, "get it with `sudo dnf install "+shown+"`") {
			t.Fatalf("sync with the package %s does not say how to get it: %v\n%s", name, err, out)
		}
	}
}

func TestB609CheckRefusesTextThatAnOlderOkuSaved(t *testing.T) {
	asked := false
	system := host.System{Manager: "dnf", Installed: func(string) (bool, error) {
		asked = true

		return true, nil
	}}

	_, err := system.Check([]host.Requirement{{Name: "lib", Packages: map[string]string{"dnf": "--version"}}})
	if err == nil || !strings.Contains(err.Error(), "host.lib.dnf") || asked {
		t.Fatalf("want an error that names the entry and no question to the package manager, got %v, asked %t", err, asked)
	}
}

package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/y3owk1n/oku/internal/lock"
)

func TestB608AVersionMayStartWithTheVOfItsTag(t *testing.T) {
	for want, picks := range map[string]string{
		"v1.4.0": "1.4.0", "v1.4": "1.4.9", "v1": "1.5.0", "^v1.4": "1.5.0", "~v1.4": "1.4.9", ">=v1.4, <v1.5": "1.4.9",
	} {
		t.Run(want, func(t *testing.T) {
			m := newMachine(t)
			m.opts.GitHubAPI = newReleaseServer(t, "v1.4.0", "v1.4.9", "v1.5.0", "v2.0.0").URL + "/api"

			_, err := m.run(t, "", "add", m.dataDep(t)+"@"+want, "--yes")
			must(t, err)

			if got := m.lockedVersion(t, "data"); got != picks {
				t.Fatalf("add @%s took %s, want %s", want, got, picks)
			}

			written, err := os.ReadFile(filepath.Join(m.config, "oku.toml"))
			must(t, err)

			if clean := strings.ReplaceAll(want, "v", ""); !strings.Contains(string(written), `version = "`+clean+`"`) {
				t.Fatalf("oku.toml does not have the version %s:\n%s", clean, written)
			}
		})
	}
}

func TestB608TheListTheDepsAndAFixedVersionTakeAVToo(t *testing.T) {
	m := newMachine(t)
	m.opts.GitHubAPI = newReleaseServer(t, "v1.4.0", "v1.5.0").URL + "/api"
	data := m.dataDep(t)

	must(t, os.MkdirAll(m.config, 0o755))
	must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"),
		[]byte("[packages]\ndata = { ref = \""+data+"\", version = \"v1.4.0\" }\n"), 0o644))

	_, err := m.run(t, "", "sync", "--yes")
	must(t, err)

	if got := m.lockedVersion(t, "data"); got != "1.4.0" {
		t.Fatalf("sync took %s, want the 1.4.0 of the list", got)
	}

	// The manifest of tool fixes the version v2.0, and needs data below v1.5.
	archive, sum := m.archive(t, "tool", map[string]string{"tool": script})
	tool := filepath.Join(m.fixtures, "tool.toml")
	must(t, os.WriteFile(tool, []byte("[package]\nname = \"tool\"\n[version]\nvalue = \"v2.0\"\n"+
		"[runtime]\ndeps = [{ ref = \""+data+"\", version = \"<v1.5\" }]\n"+
		"[[artifact]]\nurl = \"file://"+archive+"\"\nsha256 = \""+sum+"\"\nbin = [\"tool\"]\n"), 0o644))

	for _, pin := range []string{"v2.0", "2.0", "v2"} {
		if out, err := m.run(t, "", "add", tool+"@"+pin, "--yes"); err != nil {
			t.Fatalf("add @%s of a manifest with the version v2.0: %v\n%s", pin, err, out)
		}
	}

	if got := m.lockedDep(t, "tool", data); got != "1.4.0" {
		t.Fatalf("tool took data %s, want 1.4.0, the newest below v1.5", got)
	}

	if _, err := m.run(t, "", "add", tool+"@v3", "--yes"); err == nil {
		t.Fatal("add @v3 took a manifest with the version v2.0")
	}
}

func TestB608ARuntimeOfTheListAndOfTheConfigTakesAV(t *testing.T) {
	for _, file := range []string{"oku.toml", "config.toml"} {
		t.Run(file, func(t *testing.T) {
			m := goMachine(t, "1.2.0")
			m.opts.GitHubAPI = newReleaseServer(t, "v1.0.0", "v2.0.0").URL + "/api"

			archive, sum := m.archive(t, "go", map[string]string{"bin/go": fakeGo})
			goRef := filepath.Join(m.fixtures, "go.toml")
			must(t, os.WriteFile(goRef, []byte("[package]\nname = \"go\"\n"+
				"[version]\nfrom = \"github-releases\"\nrepo = \"owner/tool\"\nstrip_prefix = \"v\"\n"+
				"[[artifact]]\nurl = \"file://"+archive+"\"\nsha256 = \""+sum+"\"\nbin = [\"bin/go\"]\n"), 0o644))

			must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"), nil, 0o644))
			must(t, os.WriteFile(filepath.Join(m.config, file),
				[]byte("[runtimes]\ngo = { ref = \""+goRef+"\", version = \"<v2\" }\n"), 0o644))

			if out, err := m.run(t, "", "add", "go:example.com/tool@v1.2.0", "--yes"); err != nil {
				t.Fatalf("add: %v\n%s", err, out)
			}

			if got := m.lockedDep(t, "tool", goRef); got != "1.0.0" {
				t.Fatalf("the build took go %q, want 1.0.0, the newest below v2", got)
			}
		})
	}
}

// lockedDep returns the version of the dep ref that the global lock pins for the
// package name.
func (m machine) lockedDep(t *testing.T, name, ref string) string {
	t.Helper()

	locked, err := lock.Read(filepath.Join(m.config, "oku.lock"))
	must(t, err)

	pkg, ok := locked.Find(name)
	if !ok {
		t.Fatalf("the lock has no %s", name)
	}

	return pkg.FindDep(ref).Version
}

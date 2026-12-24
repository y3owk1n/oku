package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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

	if _, err := m.run(t, "", "add", tool+"@v3", "--yes"); err == nil {
		t.Fatal("add @v3 took a manifest with the version v2.0")
	}
}

package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/y3owk1n/oku/internal/platform"
)

func TestB603UpdateNamesEachDownloadThatUpstreamReplaced(t *testing.T) {
	m := newMachine(t)
	host, other := platform.Host().String(), otherPlatform()

	files := map[string]string{}
	sums := filepath.Join(m.fixtures, "sums.txt")

	// publish puts body in the archive name and its digest in the checksum file.
	publish := func(name, body string) {
		t.Helper()

		_, files[name] = m.archive(t, name, map[string]string{"tool": body})

		var text strings.Builder
		for name, sum := range files {
			fmt.Fprintf(&text, "%s  %s.tar.gz\n", sum, name)
		}

		must(t, os.WriteFile(sums, []byte(text.String()), 0o644))
	}

	artifact := func(os, name string) string {
		return fmt.Sprintf(
			"[[artifact]]\nmatch = { os = %q }\nurl = \"file://%s\"\nsha256_url = \"file://%s\"\nbin = [\"tool\"]\n",
			os, filepath.Join(m.fixtures, name+".tar.gz"), sums,
		)
	}

	for _, name := range []string{"here", "there", "dep"} {
		publish(name, script)
	}

	m.writeOwnList(t, fmt.Sprintf("[lock]\nplatforms = [%q]\n\n[packages]\n", other))

	dep := m.rawManifest(t, "dep", artifact(platform.Host().OS, "dep"))
	tool := m.rawManifest(t, "tool", artifact(platform.Host().OS, "here")+artifact(other.OS, "there")+
		fmt.Sprintf("[runtime]\ndeps = [{ ref = %q, when = { os = %q } }]\n", dep, platform.Host().OS))

	_, err := m.run(t, "", "add", tool)
	must(t, err)

	if out, err := m.run(t, "", "update"); err != nil || strings.Contains(out, "replaced") {
		t.Fatalf("update with nothing replaced: %v\n%s", err, out)
	}

	for _, c := range []struct{ replace, want string }{
		{"there", "tool 1.2.3: upstream replaced the download for " + other.String()},
		{"here", "tool 1.2.3: upstream replaced the download for " + host},
		{"dep", "dep 1.2.3: upstream replaced the download for " + host},
	} {
		publish(c.replace, script+"# replaced\n")

		for _, args := range [][]string{{"update", "--dry-run"}, {"update"}} {
			out, err := m.run(t, "", args...)
			if err != nil || strings.Count(out, "replaced the download") != 1 || !strings.Contains(out, c.want) ||
				strings.Contains(out, "`oku rollback`") == (len(args) == 2) {
				t.Fatalf("%v after upstream replaced %s, want one line %q: %v\n%s", args, c.replace, c.want, err, out)
			}
		}

		// The lock holds the new digest now.
		if out, err := m.run(t, "", "update"); err != nil || strings.Contains(out, "replaced") {
			t.Fatalf("a second update after upstream replaced %s: %v\n%s", c.replace, err, out)
		}
	}

	// oku.lock says that a signature vouched for the file it pinned, and only the
	// checksum file states the digest of the new one.
	lockPath := filepath.Join(m.config, "oku.lock")
	text, err := os.ReadFile(lockPath)
	must(t, err)

	at := strings.Index(string(text), "[package.platform."+other.String()+"]")
	signed := string(text[:at]) + strings.Replace(string(text[at:]), "'checksum-file'", "'minisign'", 1)
	must(t, os.WriteFile(lockPath, []byte(signed), 0o644))
	publish("there", script+"# replaced again\n")

	if out, err := m.run(t, "", "update"); err == nil || !strings.Contains(err.Error(), "--accept-weaker-check") {
		t.Fatalf("update took a replaced file with a weaker check: %v\n%s", err, out)
	}
}

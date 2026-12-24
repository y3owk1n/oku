package cli_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/y3owk1n/oku/internal/cli"
	"github.com/y3owk1n/oku/internal/platform"
)

func TestB577DiffNamesThePlatformsWithANewChecksum(t *testing.T) {
	m := newMachine(t)

	// sums are the digests of the tool on macOS and on Linux, of its dep, and of
	// the dep of that dep. moved is the version on Linux.
	write := func(name, moved string, sums ...string) string {
		path := filepath.Join(t.TempDir(), name)
		must(t, os.WriteFile(path, []byte(fmt.Sprintf(`
[[package]]
name = 'tool'
ref = 'github:o/tool'
manifest_sha256 = 'a'
version = '1.0.0'
[package.platform.darwin-arm64]
strategy = 'artifact'
sha256 = %q
[package.platform.linux-amd64-glibc]
strategy = 'artifact'
version = %q
sha256 = %q
[[package.dep]]
name = 'lib'
ref = 'github:o/lib'
manifest_sha256 = 'a'
version = '2.0.0'
[package.dep.platform.linux-amd64-glibc]
strategy = 'artifact'
sha256 = %q
[[package.dep.dep]]
name = 'sub'
ref = 'github:o/sub'
manifest_sha256 = 'a'
version = '3.0.0'
[package.dep.dep.platform.darwin-arm64]
strategy = 'artifact'
sha256 = %q
`, sums[0], moved, sums[1], sums[2], sums[3])), 0o644))

		return path
	}

	before := write("before.lock", "1.0.0", "a", "b", "c", "d")

	for _, c := range []struct {
		name, after string
		want        []string
	}{
		{"one platform", write("1.lock", "1.0.0", "a", "X", "c", "d"), []string{
			"| changed | package | `tool` | 1.0.0 | 1.0.0, repinned, new checksum on linux-amd64-glibc |",
		}},
		{"both platforms", write("2.lock", "1.0.0", "X", "X", "c", "d"), []string{
			"| changed | package | `tool` | 1.0.0 | 1.0.0, repinned, new checksum on darwin-arm64, linux-amd64-glibc |",
		}},
		{"one moved, the other repinned", write("3.lock", "1.1.0", "X", "X", "c", "d"), []string{
			"| changed | package | `tool` | 1.0.0 | 1.1.0, on linux-amd64-glibc |",
			"| changed | package | `tool` | 1.0.0 | 1.0.0, repinned, new checksum on darwin-arm64 |",
		}},
		{"a dep", write("4.lock", "1.0.0", "a", "b", "X", "d"), []string{
			"| changed | dep | `tool github:o/lib` | 2.0.0 | 2.0.0, repinned, new checksum on linux-amd64-glibc |",
		}},
		{"a dep of a dep", write("5.lock", "1.0.0", "a", "b", "c", "X"), []string{
			"| changed | dep | `tool github:o/sub` | 3.0.0 | 3.0.0, repinned, new checksum on darwin-arm64 |",
		}},
	} {
		out, err := m.run(t, "", "diff", before, c.after, "--markdown")
		must(t, err)

		_, rows, _ := strings.Cut(out, "|---|---|---|---|---|\n")
		if want := strings.Join(c.want, "\n") + "\n"; rows != want {
			t.Errorf("%s: diff printed\n%s\nwant\n%s", c.name, out, want)
		}
	}
}

func TestB605ADryRunSaysWhatWouldChangeInOkuLock(t *testing.T) {
	m := newMachine(t)
	other := otherPlatform()
	sums := filepath.Join(m.fixtures, "sums.txt")

	artifact := func(os, name string) string {
		return fmt.Sprintf(
			"[[artifact]]\nmatch = { os = %q }\nurl = \"file://%s\"\nsha256_url = \"file://%s\"\nbin = [\"tool\"]\n",
			os, filepath.Join(m.fixtures, name+".tar.gz"), sums,
		)
	}

	publish := func(there string) {
		t.Helper()

		_, a := m.archive(t, "here", map[string]string{"tool": script})
		_, b := m.archive(t, "there", map[string]string{"tool": there})
		must(t, os.WriteFile(sums, []byte(fmt.Sprintf("%s  here.tar.gz\n%s  there.tar.gz\n", a, b)), 0o644))
	}

	publish(script)
	m.writeOwnList(t, fmt.Sprintf("[lock]\nplatforms = [%q]\n\n[packages]\n", other))

	for name, artifacts := range map[string]string{
		"tool":  artifact(platform.Host().OS, "here") + artifact(other.OS, "there"),
		"other": artifact(other.OS, "there"),
	} {
		_, err := m.run(t, "", "add", m.rawManifest(t, name, artifacts))
		must(t, err)
	}

	// changes runs a dry run and checks its lines, its exit code and its JSON.
	changes := func(want string, args ...string) {
		t.Helper()

		lockPath := filepath.Join(m.config, "oku.lock")
		before, err := os.ReadFile(lockPath)
		must(t, err)

		out, err := m.run(t, "", append(args, "--dry-run")...)
		must(t, err)

		if got := strings.Contains(out, "already in sync"); got != (want == "") || !strings.Contains(out, want) {
			t.Fatalf("%v --dry-run should say %q:\n%s", args, want, out)
		}

		var rows []struct {
			Would, Kind, Target string
			Lock                struct{ Kind, Name, Change string }
		}
		must(t, json.Unmarshal([]byte(m.stdout(t, append(args, "--dry-run", "--json")...)), &rows))

		if (len(rows) == 0) != (want == "") {
			t.Fatalf("%v --dry-run --json = %+v", args, rows)
		}

		for _, row := range rows {
			if row.Would != "change" || row.Kind != "lock" || row.Target != lockPath || row.Lock.Kind != "package" {
				t.Fatalf("%v --dry-run --json has the row %+v", args, row)
			}
		}

		if args[0] == "sync" || args[0] == "update" {
			_, err := m.run(t, "", append(args, "--dry-run", "--exit-code")...)

			var exit cli.ExitError
			if errors.As(err, &exit) != (want != "") {
				t.Fatalf("%v --dry-run --exit-code gives %v", args, err)
			}
		}

		if after, _ := os.ReadFile(lockPath); string(after) != string(before) {
			t.Fatalf("%v --dry-run changed oku.lock", args)
		}
	}

	changes("", "sync")
	changes("", "update")
	changes("would remove other from oku.lock\n", "remove", "other")

	publish(script + "# replaced\n")
	changes("would change tool in oku.lock, 1.2.3, repinned, new checksum on "+other.String()+"\n", "update")
	changes("would change other in oku.lock, 1.2.3, repinned, new checksum on "+other.String()+"\n", "update")

	_, err := m.run(t, "", "update")
	must(t, err)

	changes("", "update")
	changes("would change tool in oku.lock, 1.2.3, repinned, new checksum on "+other.String()+"\n", "rollback")

	// A package on this machine gets one line, which does not name oku.lock.
	out, err := m.run(t, "", "remove", "tool", "--dry-run")
	must(t, err)

	if !strings.Contains(out, "would remove the package tool") || strings.Contains(out, "oku.lock") {
		t.Fatalf("remove --dry-run should name tool once:\n%s", out)
	}
}

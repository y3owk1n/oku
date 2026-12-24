package cli_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ageServer fakes GitHub for owner/tool with a release per version, published
// that long ago. A zero age leaves the release without a publish time. It
// returns a manifest that installs the release's tool.
func ageServer(t *testing.T, m *machine, ages map[string]time.Duration) string {
	t.Helper()

	var server *httptest.Server

	archives := map[string]string{}
	for version := range ages {
		archives[version], _ = m.archive(t, "tool-"+version, map[string]string{
			"tool": "#!/bin/sh\necho " + version + "\n",
		})
	}

	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/repos/owner/tool/releases" {
			var releases []string

			for version, age := range ages {
				published := ""
				if age > 0 {
					at := time.Now().Add(-age).UTC().Format(time.RFC3339)
					published = fmt.Sprintf(`, "published_at": %q`, at)
				}

				releases = append(releases, fmt.Sprintf(
					`{"tag_name": "v%s"%s, "assets": [{"name": "tool.tar.gz", "browser_download_url": %q}]}`,
					version, published, server.URL+"/download/v"+version+"/tool.tar.gz",
				))
			}

			fmt.Fprintf(w, "[%s]", strings.Join(releases, ","))

			return
		}

		for version, archive := range archives {
			if r.URL.Path == "/download/v"+version+"/tool.tar.gz" {
				http.ServeFile(w, r, archive)

				return
			}
		}

		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	m.opts.GitHubAPI = server.URL + "/api"

	path := filepath.Join(m.fixtures, "tool.toml")
	must(t, os.WriteFile(path, []byte(fmt.Sprintf(
		"[package]\nname = \"tool\"\n"+
			"[version]\nfrom = \"github-releases\"\nrepo = \"owner/tool\"\nstrip_prefix = \"v\"\n"+
			"[[artifact]]\nurl = \"%s/download/{{tag}}/tool.tar.gz\"\nbin = [\"tool\"]\n",
		server.URL,
	)), 0o644))

	return path
}

func (m machine) toolVersion(t *testing.T) string {
	t.Helper()

	out, err := exec.Command(m.profile("bin", "tool")).Output()
	must(t, err)

	return strings.TrimSpace(string(out))
}

func TestB372AddTakesTheNewestVersionOlderThanTheMinimumReleaseAge(t *testing.T) {
	m := newMachine(t)
	tool := ageServer(t, &m, map[string]time.Duration{
		"1.0.0": 10 * 24 * time.Hour, "1.1.0": 2 * time.Hour,
	})

	_, err := m.run(t, "", "add", tool)
	must(t, err)

	if got := m.toolVersion(t); got != "1.0.0" {
		t.Fatalf("add took %s, want 1.0.0, since 1.1.0 is 2 hours old", got)
	}

	out := m.stdout(t, "outdated")
	if !strings.Contains(out, "waiting") || !strings.Contains(out, "1.1.0 from") {
		t.Fatalf("outdated does not say that 1.1.0 waits:\n%s", out)
	}

	_, err = m.run(t, "", "update", "tool", "--min-release-age", "0")
	must(t, err)

	if got := m.toolVersion(t); got != "1.1.0" {
		t.Fatalf("update --min-release-age 0 took %s, want 1.1.0", got)
	}

	// The age never takes a package back to an older version.
	out, err = m.run(t, "", "update", "tool")
	must(t, err)

	if got := m.toolVersion(t); got != "1.1.0" || strings.Contains(out, "gives no release time") {
		t.Fatalf("a plain update took %s and said:\n%s", got, out)
	}

	// Nor does it fail when every version is too new for it.
	out, err = m.run(t, "", "update", "tool", "--min-release-age", "2w")
	if err != nil {
		t.Fatalf("update --min-release-age 2w: %v\n%s", err, out)
	}

	if got := m.toolVersion(t); got != "1.1.0" {
		t.Fatalf("update --min-release-age 2w took %s, want 1.1.0", got)
	}

	if out := m.stdout(t, "outdated"); strings.Contains(out, "waiting") {
		t.Fatalf("outdated shows a version as waiting behind the locked one:\n%s", out)
	}
}

func TestB372AnAgeTooLongToCountIsRefused(t *testing.T) {
	m := newMachine(t)
	tool := ageServer(t, &m, map[string]time.Duration{"1.0.0": 10 * 24 * time.Hour})

	_, err := m.run(t, "", "add", tool, "--min-release-age", "15251w")
	if err == nil || !strings.Contains(err.Error(), "the most is 15250w") {
		t.Fatalf("want --min-release-age 15251w refused, got %v", err)
	}

	m.writeFilesList(t, fmt.Sprintf("[lock]\nmin_release_age = \"200000d\"\n[packages]\ntool = %q\n", tool))

	if _, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "the most is 106751d") {
		t.Fatalf("want min_release_age 200000d refused, got %v", err)
	}
}

func TestB372ListAndEntrySetTheMinimumReleaseAge(t *testing.T) {
	for _, tc := range []struct {
		name, list, want string
	}{
		{"list turns it off", "[lock]\nmin_release_age = \"0\"\n[packages]\ntool = %q\n", "1.1.0"},
		{"list asks for more", "[lock]\nmin_release_age = \"2w\"\n[packages]\ntool = %q\n", ""},
		{"entry turns it off", "[packages]\ntool = { ref = %q, min_release_age = \"0\" }\n", "1.1.0"},
		{"entry beats the list", "[lock]\nmin_release_age = \"0\"\n" +
			"[packages]\ntool = { ref = %q, min_release_age = \"1d\" }\n", "1.0.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newMachine(t)
			tool := ageServer(t, &m, map[string]time.Duration{
				"1.0.0": 10 * 24 * time.Hour, "1.1.0": 2 * time.Hour,
			})

			m.writeFilesList(t, fmt.Sprintf(tc.list, tool))

			out, err := m.run(t, "", "sync")
			if tc.want == "" {
				if err == nil || !strings.Contains(err.Error(), "--min-release-age 0") {
					t.Fatalf("sync with every version too new: %v\n%s", err, out)
				}

				return
			}

			must(t, err)

			if got := m.toolVersion(t); got != tc.want {
				t.Fatalf("sync took %s, want %s", got, tc.want)
			}
		})
	}
}

func TestB372AnExactVersionSkipsTheMinimumReleaseAge(t *testing.T) {
	m := newMachine(t)
	tool := ageServer(t, &m, map[string]time.Duration{
		"1.0.0": 10 * 24 * time.Hour, "1.1.0": 2 * time.Hour,
	})

	_, err := m.run(t, "", "add", tool+"@1.1.0")
	must(t, err)

	if got := m.toolVersion(t); got != "1.1.0" {
		t.Fatalf("add @1.1.0 took %s", got)
	}
}

func TestB373AVersionWithoutAReleaseTimeIsTakenWithANote(t *testing.T) {
	m := newMachine(t)
	tool := ageServer(t, &m, map[string]time.Duration{"1.0.0": 0})

	// The list says allow, since by default oku asks first.
	m.opts.UnknownReleaseAge = ""
	m.writeFilesList(t, "[lock]\nunknown_release_age = \"allow\"\n")

	out, err := m.run(t, "", "add", tool)
	must(t, err)

	if got := m.toolVersion(t); got != "1.0.0" || !strings.Contains(out, "gives no release time") {
		t.Fatalf("add took %s and said:\n%s", got, out)
	}
}

// undated serves owner/tool with releases 1.0.0 and 1.1.0 and no release times,
// and asks the real default of [lock] unknown_release_age.
func undated(t *testing.T) (machine, string) {
	t.Helper()

	m := newMachine(t)
	m.opts.UnknownReleaseAge = ""
	tool := ageServer(t, &m, map[string]time.Duration{"1.0.0": 0, "1.1.0": 0})

	return m, tool
}

func TestB375WarnRefusesANewUndatedVersionWithoutATerminal(t *testing.T) {
	m, tool := undated(t)

	_, err := m.run(t, "", "add", tool)
	if err == nil || !strings.Contains(err.Error(), "--accept-unknown-age") {
		t.Fatalf("add without a terminal took an undated version: %v", err)
	}

	out, err := m.run(t, "", "add", tool, "--accept-unknown-age")
	must(t, err)

	if got := m.toolVersion(t); got != "1.1.0" || !strings.Contains(out, "gives no release time") {
		t.Fatalf("--accept-unknown-age took %s and said:\n%s", got, out)
	}
}

func TestB375WarnAsksOnATerminal(t *testing.T) {
	m, tool := undated(t)
	m.opts.Interactive = yes()

	out, err := m.run(t, "y\n", "add", tool)
	must(t, err)

	if got := m.toolVersion(t); got != "1.1.0" || !strings.Contains(out, "take it? [y/N]") {
		t.Fatalf("a yes took %s after:\n%s", got, out)
	}
}

func TestB375ANoKeepsTheLockedVersionAndTheUpdateGoesOn(t *testing.T) {
	m, tool := undated(t)

	_, err := m.run(t, "", "add", tool+"@1.0.0")
	must(t, err)

	// The list lets tool move again.
	m.writeFilesList(t, fmt.Sprintf("[packages]\ntool = %q\n", tool))

	for _, tc := range []struct {
		name  string
		stdin string
		tty   bool
	}{
		{"without a terminal", "", false},
		{"a no on a terminal", "n\n", true},
	} {
		m.opts.Interactive = &tc.tty

		out, err := m.run(t, tc.stdin, "update")
		if err != nil {
			t.Fatalf("%s: update failed: %v\n%s", tc.name, err, out)
		}

		if got := m.toolVersion(t); got != "1.0.0" || !strings.Contains(out, "stays at 1.0.0") {
			t.Fatalf("%s: update left %s and said:\n%s", tc.name, got, out)
		}
	}
}

func TestB375RefuseAndThePackagesOwnAge(t *testing.T) {
	m, tool := undated(t)
	m.opts.Interactive = yes()

	m.writeFilesList(t, fmt.Sprintf(
		"[lock]\nunknown_release_age = \"refuse\"\n[packages]\ntool = %q\n", tool,
	))

	if _, err := m.run(t, "y\n", "sync"); err == nil || !strings.Contains(err.Error(), "refuses") {
		t.Fatalf("refuse asked or took an undated version: %v", err)
	}

	m.writeFilesList(t, fmt.Sprintf(
		"[lock]\nunknown_release_age = \"refuse\"\n[packages]\ntool = { ref = %q, min_release_age = \"0\" }\n",
		tool,
	))

	_, err := m.run(t, "", "sync")
	must(t, err)

	if got := m.toolVersion(t); got != "1.1.0" {
		t.Fatalf("min_release_age 0 took %s", got)
	}

	m.writeFilesList(t, "[lock]\nunknown_release_age = \"never\"\n")

	if _, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "wants \"allow\"") {
		t.Fatalf("an unknown value passed: %v", err)
	}
}

func TestB376ASparkleItemsPubDateIsItsReleaseTime(t *testing.T) {
	m := newMachine(t)
	m.opts.UnknownReleaseAge = ""
	s := m.vendorServer(t, "1.2.0")

	feed := func(age time.Duration) {
		s.setFeed(`<rss><channel><item><sparkle:shortVersionString>1.2.0</sparkle:shortVersionString>` +
			`<pubDate>` + time.Now().Add(-age).UTC().Format(time.RFC1123Z) + `</pubDate></item></channel></rss>`)
	}

	ref := m.partsManifest(t, s, "from = \"sparkle\"\nrepo = \""+s.URL+"/feed\"", "{{version}}")

	feed(2 * time.Hour)

	if _, err := m.run(t, "", "add", ref); err == nil || !strings.Contains(err.Error(), "the first to pass") {
		t.Fatalf("a Sparkle item 2 hours old passed the age: %v", err)
	}

	feed(10 * 24 * time.Hour)

	out, err := m.run(t, "", "add", ref)
	if err != nil || strings.Contains(out, "gives no release time") {
		t.Fatalf("a Sparkle item 10 days old: %v\n%s", err, out)
	}
}

func TestB549ManifestTestTakesTheVersionAddTakes(t *testing.T) {
	m := newMachine(t)
	tool := ageServer(t, &m, map[string]time.Duration{
		"1.0.0": 10 * 24 * time.Hour, "1.1.0": 2 * time.Hour,
	})

	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "tool 1.0.0 works"},
		{[]string{"--min-release-age", "0"}, "tool 1.1.0 works"},
	} {
		out, err := m.run(t, "", append([]string{"manifest", "test", tool}, tc.args...)...)
		if err != nil || !strings.Contains(out, tc.want) {
			t.Fatalf("manifest test %v: %v\n%s", tc.args, err, out)
		}
	}
}

func TestB549ManifestTestAsksAboutAnUndatedVersionAsAddDoes(t *testing.T) {
	m, tool := undated(t)

	_, err := m.run(t, "", "manifest", "test", tool)
	if err == nil || !strings.Contains(err.Error(), "--accept-unknown-age") {
		t.Fatalf("manifest test without a terminal took an undated version: %v", err)
	}

	out, err := m.run(t, "", "manifest", "test", tool, "--accept-unknown-age")
	if err != nil || !strings.Contains(out, "tool 1.1.0 works") {
		t.Fatalf("manifest test --accept-unknown-age: %v\n%s", err, out)
	}

	// The list's unknown_release_age and unverified apply.
	m.writeFilesList(t, "[lock]\nunknown_release_age = \"allow\"\nunverified = \"refuse\"\n")

	_, err = m.run(t, "", "manifest", "test", tool)
	if err == nil || !strings.Contains(err.Error(), "--accept-unverified") {
		t.Fatalf("manifest test trusted a download that nothing states a digest for: %v", err)
	}

	out, err = m.run(t, "", "manifest", "test", tool, "--accept-unverified")
	if err != nil || !strings.Contains(out, "tool 1.1.0 works") {
		t.Fatalf("manifest test --accept-unverified: %v\n%s", err, out)
	}
}

func TestB372OutdatedReadsTheReleaseTimesOfAnNPMPackage(t *testing.T) {
	m := newMachine(t)
	now := time.Now().UTC()
	ages := map[string]time.Duration{"1.0.0": 240 * time.Hour}

	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		versions, times, latest := map[string]any{}, map[string]time.Time{}, ""

		for version, age := range ages {
			versions[version] = map[string]any{"dist": map[string]string{"tarball": "https://example.com/" + version}}
			times[version] = now.Add(-age)
			latest = max(latest, version)
		}

		must(t, json.NewEncoder(w).Encode(map[string]any{
			"dist-tags": map[string]string{"latest": latest},
			"modified":  times[latest], "time": times, "versions": versions,
		}))
	}))
	t.Cleanup(registry.Close)
	m.opts.NPMRegistry = registry.URL

	archive, _ := m.archive(t, "tool", map[string]string{"tool": script})
	path := filepath.Join(m.fixtures, "tool.toml")
	must(t, os.WriteFile(path, []byte(fmt.Sprintf(
		"[package]\nname = \"tool\"\n[version]\nfrom = \"npm\"\nrepo = \"tool\"\n"+
			"[[artifact]]\nurl = \"file://%s\"\nbin = [\"tool\"]\n", archive,
	)), 0o644))

	_, err := m.run(t, "", "add", path)
	must(t, err)

	ages["1.1.0"], ages["1.2.0"] = 72*time.Hour, time.Hour

	// outdated looks up the latest version without release times. It then looks
	// up the newest version that is old enough, which needs them.
	var rows []struct{ Newest, Latest, Waiting string }
	must(t, json.Unmarshal([]byte(m.stdout(t, "outdated", "--json")), &rows))

	if len(rows) != 1 || rows[0].Newest != "1.1.0" || rows[0].Latest != "1.2.0" || rows[0].Waiting != "1.2.0" {
		t.Fatalf("outdated gives %+v, want 1.1.0 as the newest and 1.2.0 as the latest, which waits", rows)
	}
}

func TestB622AReleaseNamedLikeAPrefixWaitsForItsAge(t *testing.T) {
	m := newMachine(t)
	tool := ageServer(t, &m, map[string]time.Duration{
		"1.1.0": 10 * 24 * time.Hour, "1.2.0": 3 * time.Hour, "1": 2 * time.Hour,
	})

	_, err := m.run(t, "", "add", tool+"@1")
	must(t, err)

	if got := m.toolVersion(t); got != "1.1.0" {
		t.Fatalf("add @1 took %s, want 1.1.0, since the release 1 is 2 hours old", got)
	}

	_, err = m.run(t, "", "add", tool+"@1", "--min-release-age", "0")
	must(t, err)

	if got := m.toolVersion(t); got != "1" {
		t.Fatalf("add @1 --min-release-age 0 took %s, want the release 1", got)
	}
}

func TestB622AnOldReleaseNamedLikeAPrefixIsTaken(t *testing.T) {
	m := newMachine(t)
	tool := ageServer(t, &m, map[string]time.Duration{
		"1.1.0": 10 * 24 * time.Hour, "1": 9 * 24 * time.Hour,
	})

	_, err := m.run(t, "", "add", tool+"@1")
	must(t, err)

	if got := m.toolVersion(t); got != "1" {
		t.Fatalf("add @1 took %s, want the release 1", got)
	}
}

func TestB622AnUndatedReleaseNamedLikeAPrefixAsks(t *testing.T) {
	m := newMachine(t)
	m.opts.UnknownReleaseAge = ""
	tool := ageServer(t, &m, map[string]time.Duration{"1.1.0": 0, "1": 0})

	if _, err := m.run(t, "", "add", tool+"@1"); err == nil || !strings.Contains(err.Error(), "--accept-unknown-age") {
		t.Fatalf("add @1 took an undated version: %v", err)
	}

	_, err := m.run(t, "", "add", tool+"@1.1.0")
	must(t, err)
}

func TestB623EveryCommandSaysThatAVersionHasNoReleaseTime(t *testing.T) {
	m, tool := undated(t)
	note := "tool 1.1.0: its source gives no release time"

	for _, args := range [][]string{
		{"run", tool, "--accept-unknown-age"},
		{"manifest", "test", tool, "--accept-unknown-age"},
		{"add", tool, "--dry-run"},
		{"add", tool, "--accept-unknown-age"},
	} {
		if out, err := m.run(t, "", args...); err != nil || !strings.Contains(out, note) {
			t.Errorf("oku %s: want %q, got %v\n%s", strings.Join(args, " "), note, err, out)
		}
	}
}

func TestB623ADepWithoutAReleaseTimeIsNamed(t *testing.T) {
	m, tool := undated(t)
	app := m.rawManifest(t, "app", fmt.Sprintf(
		"[runtime]\ndeps = [%q]\n[build]\n[[build.step]]\nrun = \"touch app\"\n[[build.step]]\ninstall = { bin = [\"app\"] }\n", tool,
	))

	out, err := m.run(t, "", "add", app, "--yes", "--accept-unknown-age")
	if err != nil || !strings.Contains(out, "tool 1.1.0: its source gives no release time") {
		t.Fatalf("want a note about the dep, got %v\n%s", err, out)
	}
}

func TestB624AReleaseIsAsOldAsItsNewestFile(t *testing.T) {
	ago := func(age time.Duration) string { return time.Now().Add(-age).UTC().Format(time.RFC3339) }
	month, hour := 30*24*time.Hour, time.Hour

	for _, c := range []struct {
		source, file string
	}{
		{"github-releases", "updated_at"}, {"gitea-releases", "created_at"},
	} {
		t.Run(c.source, func(t *testing.T) {
			m := newMachine(t)
			archive, _ := m.archive(t, "release", map[string]string{"tool": script})

			// 1.1.0 has the date of an old release and a file from an hour ago.
			release := func(tag, uploaded string) string {
				return fmt.Sprintf(
					`{"tag_name": %q, "published_at": %q, "assets": [{"name": "a", "browser_download_url": "https://x/a", %q: %q},`+
						`{"name": "b", "browser_download_url": "https://x/b", %q: %q}]}`,
					tag, ago(month), c.file, uploaded, c.file, ago(month),
				)
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprintf(w, "[%s, %s]", release("v1.1.0", ago(hour)), release("v1.0.0", ago(month)))
			}))
			t.Cleanup(server.Close)

			repo := "owner/tool"
			m.opts.GitHubAPI = server.URL

			if c.source == "gitea-releases" {
				target, err := url.Parse(server.URL)
				must(t, err)

				client := http.DefaultClient.Transport
				http.DefaultClient.Transport = rewriteHost{host: "codeberg.org", server: target}

				t.Cleanup(func() { http.DefaultClient.Transport = client })

				repo = "codeberg.org/owner/tool"
			}

			tool := filepath.Join(m.fixtures, "tool.toml")
			must(t, os.WriteFile(tool, []byte(fmt.Sprintf(
				"[package]\nname = \"tool\"\n[version]\nfrom = %q\nrepo = %q\nstrip_prefix = \"v\"\n"+
					"[[artifact]]\nurl = \"file://%s\"\nbin = [\"tool\"]\n", c.source, repo, archive,
			)), 0o644))

			out, err := m.run(t, "", "add", tool)
			if err != nil || !strings.Contains(out, "added tool 1.0.0") {
				t.Fatalf("want 1.0.0, since a file of 1.1.0 is an hour old, got %v\n%s", err, out)
			}
		})
	}
}

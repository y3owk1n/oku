package cli_test

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/y3owk1n/oku/internal/cli"
	"github.com/y3owk1n/oku/internal/settings"
)

// fakeSettings stands in for the preference domains of macOS.
type fakeSettings struct {
	values map[string]string
	// failWrite names the keys whose Write fails.
	failWrite map[string]bool
	// applied holds the domains of each Applied call.
	applied [][]string
	// reads holds the domain of each Read call.
	reads []string
	// killWrite names the key whose Write kills oku.
	killWrite string
	// changes holds the domain, key and value of each Write, and of each Delete
	// with the value "deleted".
	changes []string
}

func (f *fakeSettings) Unavailable() string { return "" }

func (f *fakeSettings) Encode(value any) (string, error) { return settings.EncodePlist(value) }

func (f *fakeSettings) Same(want, have string) bool { return settings.SamePlist(want, have) }

func (f *fakeSettings) Read(domain string, keys ...string) (map[string]string, error) {
	f.reads = append(f.reads, domain)
	found := map[string]string{}

	for _, key := range keys {
		if value, set := f.values[domain+" "+key]; set {
			found[key] = value
		}
	}

	return found, nil
}

func (f *fakeSettings) Write(domain, key, fragment string) error {
	if key == f.killWrite {
		panic("killed")
	}

	if f.failWrite[key] {
		return fmt.Errorf("the OS refused %s", key)
	}

	f.values[domain+" "+key] = fragment
	f.changes = append(f.changes, domain+" "+key+" "+fragment)

	return nil
}

func (f *fakeSettings) Delete(domain, key string) error {
	delete(f.values, domain+" "+key)
	f.changes = append(f.changes, domain+" "+key+" deleted")

	return nil
}

func (f *fakeSettings) Applied(domains []string) { f.applied = append(f.applied, domains) }

func settingsMachine(t *testing.T) (machine, *fakeSettings) {
	t.Helper()

	m := newMachine(t)
	store := &fakeSettings{values: map[string]string{}}
	m.opts.Settings = store

	return m, store
}

func TestB149ASettingGetsTheValueAndTheTypeOfTheList(t *testing.T) {
	m, store := settingsMachine(t)

	m.writeFilesList(t, "[defaults.\"com.apple.dock\"]\n"+
		"autohide = true\ntilesize = 48\nautohide-delay = 0.5\norientation = \"left\"\n"+
		"looks-like-xml = \"<true/>\"\n"+
		"[defaults.\".GlobalPreferences\"]\nAppleLanguages = [\"en-SG\", \"ms-MY\"]\n"+
		"[defaults.\"com.apple.Safari\".NSUserKeyEquivalents]\n\"Show Next Tab\" = \"^l\"\n\"Pin Tab\" = \"@d\"\n")

	_, err := m.run(t, "", "sync")
	must(t, err)

	for key, want := range map[string]string{
		"com.apple.dock autohide":           "<true/>",
		"com.apple.dock tilesize":           "<integer>48</integer>",
		"com.apple.dock autohide-delay":     "<real>0.5</real>",
		"com.apple.dock orientation":        "<string>left</string>",
		"com.apple.dock looks-like-xml":     "<string>&lt;true/&gt;</string>",
		".GlobalPreferences AppleLanguages": "<array><string>en-SG</string><string>ms-MY</string></array>",
		"com.apple.Safari NSUserKeyEquivalents": "<dict><key>Pin Tab</key><string>@d</string>" +
			"<key>Show Next Tab</key><string>^l</string></dict>",
	} {
		if got := store.values[key]; got != want {
			t.Errorf("%s is %q, want %q", key, got, want)
		}
	}

	want := []string{".GlobalPreferences", "com.apple.Safari", "com.apple.dock"}
	if len(store.applied) != 1 || !slices.Equal(store.applied[0], want) {
		t.Fatalf("oku should tell the OS once which domains changed, got %v", store.applied)
	}

	_, err = m.run(t, "", "sync")
	must(t, err)

	if len(store.applied) != 1 {
		t.Fatalf("a sync that changes no setting should not tell the OS, got %v", store.applied)
	}
}

func TestB150ASettingThatLeavesTheListGetsItsOldValueBack(t *testing.T) {
	m, store := settingsMachine(t)
	store.values["com.apple.dock tilesize"] = "<integer>64</integer>"

	m.writeFilesList(t, "[defaults.\"com.apple.dock\"]\ntilesize = 48\nautohide = true\n")
	_, err := m.run(t, "", "sync")
	must(t, err)

	m.writeFilesList(t, "[defaults.\"com.apple.dock\"]\ntilesize = 32\nautohide = true\n")
	_, err = m.run(t, "", "sync")
	must(t, err)

	if got := store.values["com.apple.dock tilesize"]; got != "<integer>32</integer>" {
		t.Fatalf("a changed value did not arrive, tilesize is %q", got)
	}

	_, err = m.run(t, "", "rollback")
	must(t, err)

	if got := store.values["com.apple.dock tilesize"]; got != "<integer>48</integer>" {
		t.Fatalf("rollback should give the value of generation 1, tilesize is %q", got)
	}

	m.writeFilesList(t, "")
	_, err = m.run(t, "", "sync")
	must(t, err)

	if got := store.values["com.apple.dock tilesize"]; got != "<integer>64</integer>" {
		t.Fatalf("tilesize should be back at the value from before oku, it is %q", got)
	}

	if _, set := store.values["com.apple.dock autohide"]; set {
		t.Fatal("a setting that was not set before oku should be deleted again")
	}
}

func TestB151TheSettingsTablesOfAnotherOSAreSkipped(t *testing.T) {
	m, store := settingsMachine(t)

	m.writeFilesList(t, "[registry.'HKCU\\Control Panel\\Keyboard']\nKeyboardDelay = \"0\"\n"+
		"[dconf.\"org/gnome/desktop/interface\"]\ncolor-scheme = \"prefer-dark\"\n"+
		"[defaults.\"com.apple.dock\"]\ntilesize = 48\n")

	_, err := m.run(t, "", "sync")
	must(t, err)

	if len(store.values) != 1 || store.values["com.apple.dock tilesize"] == "" {
		t.Fatalf("only the table of this OS should be applied, got %v", store.values)
	}
}

func TestB152ARegistryKeyOutsideHKCUIsAnError(t *testing.T) {
	m, _ := settingsMachine(t)

	m.writeFilesList(t, "[registry.'HKLM\\SOFTWARE\\Policies']\nx = \"1\"\n")

	if _, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), "HKCU") {
		t.Fatalf("a key outside HKCU should be refused, got %v", err)
	}
}

func TestB130AFailedSettingLeavesTheOthersAsTheyWere(t *testing.T) {
	m, store := settingsMachine(t)
	store.values["d aaa"] = "<integer>1</integer>"
	store.failWrite = map[string]bool{"zzz": true}

	m.writeFilesList(t, "[defaults.d]\naaa = 2\nzzz = 3\n")

	_, err := m.run(t, "", "sync")
	if err == nil || !strings.Contains(err.Error(), "the OS refused zzz") {
		t.Fatalf("sync should report the setting that failed, got %v", err)
	}

	if got := store.values["d aaa"]; got != "<integer>1</integer>" {
		t.Fatalf("the setting that sync wrote first should be back at its old value, it is %q", got)
	}
}

func TestB95UninstallRestoresEverySetting(t *testing.T) {
	m, store := settingsMachine(t)
	store.values["com.apple.dock tilesize"] = "<integer>64</integer>"

	m.writeFilesList(t, "[defaults.\"com.apple.dock\"]\ntilesize = 48\nautohide = true\n")
	_, err := m.run(t, "", "sync")
	must(t, err)

	_, err = m.run(t, "", "self", "uninstall", "--yes")
	must(t, err)

	if got := store.values["com.apple.dock tilesize"]; got != "<integer>64</integer>" ||
		len(store.values) != 1 {
		t.Fatalf(
			"uninstall should leave the settings as they were before oku, got %v",
			store.values,
		)
	}
}

func TestB168ASettingOfThisMacGoesToItsOwnDomain(t *testing.T) {
	m, store := settingsMachine(t)
	store.values["currentHost:com.apple.controlcenter BatteryShowPercentage"] = "<false/>"

	m.writeFilesList(
		t,
		"[defaults-currenthost.\"com.apple.controlcenter\"]\nBatteryShowPercentage = true\n"+
			"[defaults.\"com.apple.controlcenter\"]\nOther = 1\n",
	)

	_, err := m.run(t, "", "sync")
	must(t, err)

	if got := store.values["currentHost:com.apple.controlcenter BatteryShowPercentage"]; got != "<true/>" {
		t.Fatalf("the setting of this Mac is %q", got)
	}

	if _, set := store.values["com.apple.controlcenter BatteryShowPercentage"]; set {
		t.Fatal("a setting of this Mac reached the domain of the user on every Mac")
	}

	store.values["currentHost:com.apple.controlcenter BatteryShowPercentage"] = "<integer>0</integer>"

	_, err = m.run(t, "", "sync")
	must(t, err)

	if got := store.values["currentHost:com.apple.controlcenter BatteryShowPercentage"]; got != "<true/>" {
		t.Fatalf("sync should write the setting of this Mac again, it is %q", got)
	}

	m.writeFilesList(t, "")

	_, err = m.run(t, "", "sync")
	must(t, err)

	if got := store.values["currentHost:com.apple.controlcenter BatteryShowPercentage"]; got != "<false/>" {
		t.Fatalf("the setting of this Mac should be back at its old value, it is %q", got)
	}
}

func TestB416ADefaultsDomainIsADomainAndNotAPath(t *testing.T) {
	for _, domain := range []string{"~evil", "/Library/Preferences/x", `a\b`} {
		// The fake keeps a sync that should have failed off the real defaults.
		m, _ := settingsMachine(t)
		m.writeFilesList(t, fmt.Sprintf("[defaults.%q]\nkey = 1\n", domain))

		want := fmt.Sprintf("defaults.%q must be a domain such as com.apple.dock, not a path", domain)
		if _, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want the domain %s refused, got %v", domain, err)
		}
	}
}

func TestB588ASettingStringFillsTheLocationsAndTheVarsOfTheList(t *testing.T) {
	m, store := settingsMachine(t)

	m.writeFilesList(t, "[vars]\nshell = \"/bin/sh\"\n"+
		"[defaults.\"com.example\"]\n"+
		"path = \"file://{{home}}/Downloads\"\n"+
		"shells = [\"{{shell}}\", \"{{ shell }} -l\"]\n"+
		"braces = \"\\\\{{home}}\"\n"+
		"count = 3\n"+
		"[defaults.\"com.example\".nested]\nconfig = \"{{config}}/x\"\n"+
		// oku skips a table of another OS before it fills anything in it, so a
		// location of that OS is no error here.
		"[registry.'HKCU\\Software\\Example']\npath = \"{{appdata}}\\\\x\"\n")

	_, err := m.run(t, "", "sync")
	must(t, err)

	for key, want := range map[string]string{
		"com.example path":   "<string>file://" + home("Downloads") + "</string>",
		"com.example shells": "<array><string>/bin/sh</string><string>/bin/sh -l</string></array>",
		"com.example braces": "<string>{{home}}</string>",
		"com.example count":  "<integer>3</integer>",
		"com.example nested": "<dict><key>config</key><string>" + filepath.Dir(m.config) + "/x</string></dict>",
	} {
		if got := store.values[key]; got != want {
			t.Fatalf("%s is %s, want %s", key, got, want)
		}
	}
}

func TestB588ASettingTakesNoPackageAndNoSecret(t *testing.T) {
	for value, want := range map[string]string{
		"{{pkg.tool}}/bin":  "a setting takes locations and [vars], and pkg.tool is neither",
		"{{secret.token}}":  "a setting takes locations and [vars], and secret.token is neither",
		"{{missing}}/where": "missing is not set in [vars]",
	} {
		m, store := settingsMachine(t)
		m.writeFilesList(t, "[defaults.\"com.example\"]\nother = 1\nkey = \""+value+"\"\n")

		_, err := m.run(t, "", "sync")
		if err == nil || !strings.Contains(err.Error(), `defaults."com.example".key:1: `+want) {
			t.Fatalf("%s: want an error with %q, got %v", value, want, err)
		}

		if len(store.values) > 0 {
			t.Fatalf("%s: a refused list wrote %v", value, store.values)
		}
	}
}

// driftedMachine is a machine whose list set flag to false and size to 48, and
// on which another program then set flag to true and deleted size. Before oku,
// flag was the string "old" and size was not set.
func driftedMachine(t *testing.T) (machine, *fakeSettings) {
	t.Helper()

	m, store := settingsMachine(t)
	store.values["com.example flag"] = "<string>old</string>"

	m.writeFilesList(t, "[defaults.\"com.example\"]\nflag = false\nsize = 48\nuntouched = 1\n")

	_, err := m.run(t, "", "sync")
	must(t, err)

	store.values["com.example flag"] = "<true/>"
	delete(store.values, "com.example size")

	store.applied, store.reads = nil, nil

	return m, store
}

func TestB149SyncWritesASettingAgainThatChangedOutsideOku(t *testing.T) {
	m, store := driftedMachine(t)

	out, err := m.run(t, "", "sync")
	must(t, err)

	if flag, size := store.values["com.example flag"], store.values["com.example size"]; flag != "<false/>" ||
		size != "<integer>48</integer>" {
		t.Fatalf("flag is %q and size is %q, want the values of the list", flag, size)
	}

	for _, want := range []string{
		"set com.example flag again, because it changed outside oku",
		"set com.example size again, because it changed outside oku",
		"back in sync",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("sync should say %q:\n%s", want, out)
		}
	}

	if strings.Contains(out, "untouched") || strings.Contains(out, "already in sync") {
		t.Fatalf("sync should name only the settings that changed:\n%s", out)
	}

	if len(store.reads) != 1 {
		t.Fatalf("sync should read a domain once, it read %v", store.reads)
	}

	if len(store.applied) != 1 || !slices.Equal(store.applied[0], []string{"com.example"}) {
		t.Fatalf("oku should tell the OS once that com.example changed, got %v", store.applied)
	}

	if exists(filepath.Join(m.data, "profiles", "global", "gen-2")) {
		t.Fatal("writing a setting again should need no new generation")
	}

	out, err = m.run(t, "", "sync")
	must(t, err)

	if !strings.Contains(out, "already in sync") || strings.Contains(out, "again") || len(store.applied) != 1 {
		t.Fatalf("the next sync should have nothing to do:\n%s", out)
	}
}

func TestB149AValueThatTheOSPrintsInAnotherFormHasNotChanged(t *testing.T) {
	m, store := settingsMachine(t)

	m.writeFilesList(t, "[defaults.d]\nfloat = 0.1\nnarrow = 0.1\nwhole = 0.0\nempty = []\n"+
		"quotes = \"it's \\\"x\\\"\"\nlist = [0.3, \"a\"]\n[defaults.d.dict]\nb = 1\na = [true]\n")

	_, err := m.run(t, "", "sync")
	must(t, err)

	// These are the forms that "defaults export" prints. An app that stores a
	// float in 32 bits leaves the one of narrow.
	for key, printed := range map[string]string{
		"float":  "<real>0.10000000000000001</real>",
		"narrow": "<real>0.10000000149011612</real>",
		"whole":  "<real>0.0</real>",
		"empty":  "<array/>",
		"quotes": "<string>it's \"x\"</string>",
		"list":   "<array>\n\t\t<real>0.29999999999999999</real>\n\t\t<string>a</string>\n\t</array>",
		"dict": "<dict>\n\t\t<key>a</key>\n\t\t<array>\n\t\t\t<true/>\n\t\t</array>\n" +
			"\t\t<key>b</key>\n\t\t<integer>1</integer>\n\t</dict>",
	} {
		store.values["d "+key] = printed
	}

	out, err := m.run(t, "", "sync")
	must(t, err)

	if !strings.Contains(out, "already in sync") {
		t.Fatalf("no value changed, and sync says:\n%s", out)
	}

	for key, changed := range map[string]string{
		"float": "<real>0.2</real>",
		"whole": "<integer>0</integer>",
		"empty": "<dict/>",
		"list":  "<array><string>a</string><real>0.3</real></array>",
		"dict":  "<dict><key>b</key><integer>1</integer></dict>",
	} {
		store.values["d "+key] = changed

		out, err := m.run(t, "", "sync")
		must(t, err)

		if !strings.Contains(out, "set d "+key+" again") {
			t.Fatalf("%s changed to %s, and sync says:\n%s", key, changed, out)
		}
	}
}

func TestB651ADryRunListsTheSettingsThatChangedOutsideOku(t *testing.T) {
	m, store := driftedMachine(t)

	out, err := m.run(t, "", "sync", "--dry-run", "--exit-code")

	var exit cli.ExitError
	if !errors.As(err, &exit) || exit.Code != 2 {
		t.Fatalf("a dry run that finds a changed setting should exit with 2, got %v", err)
	}

	for _, want := range []string{
		"would change the setting com.example flag", "would change the setting com.example size",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the dry run should say %q:\n%s", want, out)
		}
	}

	if _, set := store.values["com.example size"]; set || store.values["com.example flag"] != "<true/>" ||
		len(store.applied) > 0 {
		t.Fatalf("the dry run wrote a setting: %v", store.values)
	}
}

func TestB150ASettingWrittenAgainKeepsTheValueFromBeforeOku(t *testing.T) {
	m, store := driftedMachine(t)

	_, err := m.run(t, "", "sync")
	must(t, err)

	m.writeFilesList(t, "")

	_, err = m.run(t, "", "sync")
	must(t, err)

	if len(store.values) != 1 || store.values["com.example flag"] != "<string>old</string>" {
		t.Fatalf("the settings should be as they were before oku, got %v", store.values)
	}
}

func TestB150RollbackWritesASettingAgainThatChangedOutsideOku(t *testing.T) {
	m, store := driftedMachine(t)

	m.writeFilesList(t, "[defaults.\"com.example\"]\nflag = false\nsize = 32\n")

	_, err := m.run(t, "", "sync")
	must(t, err)

	store.values["com.example flag"] = "<true/>"

	_, err = m.run(t, "", "rollback")
	must(t, err)

	if flag, size := store.values["com.example flag"], store.values["com.example size"]; flag != "<false/>" ||
		size != "<integer>48</integer>" {
		t.Fatalf("flag is %q and size is %q, want the values of generation 1", flag, size)
	}
}

func TestB130AFailedRepairLeavesTheSettingsAsTheyWere(t *testing.T) {
	// The first list changes only what drifted. The second also sets size to
	// another value and adds a key.
	for _, list := range []string{
		"flag = false\nsize = 48\nuntouched = 1\n",
		"flag = false\nsize = 32\nuntouched = 1\nnew = 1\n",
	} {
		m, store := driftedMachine(t)
		store.values["com.example untouched"] = "<integer>9</integer>"
		before := maps.Clone(store.values)
		store.failWrite = map[string]bool{"untouched": true}

		m.writeFilesList(t, "[defaults.\"com.example\"]\n"+list)

		_, err := m.run(t, "", "sync")
		if err == nil || !strings.Contains(err.Error(), "the OS refused untouched") {
			t.Fatalf("sync should report the setting that failed, got %v", err)
		}

		if !maps.Equal(store.values, before) || exists(m.pending()) {
			t.Fatalf("the settings are %v, want %v", store.values, before)
		}
	}
}

func TestB133TheNextCommandUndoesARepairThatWasKilled(t *testing.T) {
	m, store := driftedMachine(t)
	store.values["com.example untouched"] = "<integer>9</integer>"
	before := maps.Clone(store.values)
	store.killWrite = "untouched"

	func() {
		defer func() { _ = recover() }()

		_, _ = m.run(t, "", "sync")
	}()

	if store.values["com.example flag"] != "<false/>" || !exists(m.pending()) {
		t.Fatal("the killed sync should have written flag again and left pending.toml")
	}

	store.killWrite = ""

	// add changes the machine, so it undoes the repair first.
	out, err := m.run(t, "", "add", m.desktopManifest(t))
	must(t, err)

	if !strings.Contains(out, "did not finish") || !maps.Equal(store.values, before) {
		t.Fatalf("the settings are %v, want %v:\n%s", store.values, before, out)
	}
}

// changedMachine is a machine on which oku set size to 48 and gap to 1, and
// whose list now has 32 and 2. Before oku, size was 64 and gap was not set.
func changedMachine(t *testing.T) (machine, *fakeSettings) {
	t.Helper()

	m, store := settingsMachine(t)
	store.values["com.example size"] = "<integer>64</integer>"

	m.writeFilesList(t, "[defaults.\"com.example\"]\nsize = 48\ngap = 1\n")

	_, err := m.run(t, "", "sync")
	must(t, err)

	m.writeFilesList(t, "[defaults.\"com.example\"]\nsize = 32\ngap = 2\n")

	store.changes = nil

	return m, store
}

func TestB652AChangedSettingIsWrittenOnce(t *testing.T) {
	m, store := changedMachine(t)

	out, err := m.run(t, "", "sync")
	must(t, err)

	want := []string{"com.example gap <integer>2</integer>", "com.example size <integer>32</integer>"}
	if !slices.Equal(store.changes, want) {
		t.Fatalf("sync wrote %v, want %v", store.changes, want)
	}

	if !strings.Contains(out, "changed com.example size") || !strings.Contains(out, "changed com.example gap") {
		t.Fatalf("sync should name both settings as changed:\n%s", out)
	}

	store.changes = nil

	_, err = m.run(t, "", "rollback")
	must(t, err)

	want = []string{"com.example gap <integer>1</integer>", "com.example size <integer>48</integer>"}
	if !slices.Equal(store.changes, want) {
		t.Fatalf("rollback wrote %v, want %v", store.changes, want)
	}
}

func TestB133TheNextCommandUndoesAChangedSettingThatWasKilled(t *testing.T) {
	m, store := changedMachine(t)
	store.killWrite = "size"

	func() {
		defer func() { _ = recover() }()

		_, _ = m.run(t, "", "sync")
	}()

	if store.values["com.example gap"] != "<integer>2</integer>" || !exists(m.pending()) {
		t.Fatal("the killed sync should have written gap and left pending.toml")
	}

	store.killWrite = ""

	// add changes the machine, so it undoes the sync first.
	_, err := m.run(t, "", "add", m.desktopManifest(t))
	must(t, err)

	if size, gap := store.values["com.example size"], store.values["com.example gap"]; size != "<integer>48</integer>" ||
		gap != "<integer>1</integer>" {
		t.Fatalf("size is %q and gap is %q, want the values from before the sync", size, gap)
	}

	m.writeFilesList(t, "")

	_, err = m.run(t, "", "sync")
	must(t, err)

	if len(store.values) != 1 || store.values["com.example size"] != "<integer>64</integer>" {
		t.Fatalf("the settings should be as they were before oku, got %v", store.values)
	}
}

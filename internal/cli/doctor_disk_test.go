package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestB606DoctorSaysWhetherPackagesShareTheirFiles(t *testing.T) {
	m := newMachine(t)

	if out, _ := m.run(t, "", "doctor"); strings.Contains(out, "identical files") {
		t.Fatalf("doctor checks a store that does not exist:\n%s", out)
	}

	_, err := m.run(t, "", "add", m.blobManifest(t, "one"))
	must(t, err)

	entries := m.storeEntries(t)

	if out, _ := m.run(t, "", "doctor"); !strings.Contains(out, "ok       packages share their identical files") {
		t.Fatalf("doctor does not say that packages share files:\n%s", out)
	}

	if after := m.storeEntries(t); len(after) != len(entries) {
		t.Fatalf("doctor left files in the store: %v, was %v", after, entries)
	}

	// An older oku left an empty record for a store path that shared nothing.
	records, err := filepath.Glob(filepath.Join(m.data, "store", ".links", "paths", "one-*"))
	must(t, err)
	must(t, os.Truncate(records[0], 0))

	if out, _ := m.run(t, "", "doctor"); !strings.Contains(out, "note     1 store path from an older oku") {
		t.Fatalf("doctor does not name the store path that shares nothing:\n%s", out)
	}

	_, err = m.run(t, "", "gc")
	must(t, err)

	if out, _ := m.run(t, "", "doctor"); !strings.Contains(out, "ok       packages share their identical files") {
		t.Fatalf("doctor still names a store path after gc:\n%s", out)
	}
}

func TestB606DoctorSaysWhenMostOfTheStoreIsOld(t *testing.T) {
	m := newMachine(t)

	var list strings.Builder
	for i := range 51 {
		name := fmt.Sprintf("tool%d", i)
		fmt.Fprintf(&list, "%s = %q\n", name, m.namedManifest(t, name, name, name))
	}

	doctor := func(want string) {
		t.Helper()

		out, _ := m.run(t, "", "doctor")
		if got := strings.Contains(out, "store paths"); got != (want != "") || !strings.Contains(out, want) {
			t.Fatalf("doctor should say %q:\n%s", want, out)
		}
	}

	m.writeOwnList(t, "[packages]\n"+list.String())
	_, err := m.run(t, "", "sync")
	must(t, err)
	doctor("")

	m.writeOwnList(t, "[packages]\n")
	_, err = m.run(t, "", "sync")
	must(t, err)
	doctor("only old generations use 51 of the 51 store paths. `oku gc --older-than 30d`")

	config := filepath.Join(m.config, "config.toml")
	must(t, os.WriteFile(config, []byte("[gc]\nolder_than = \"30d\"\n"), 0o644))
	doctor("")

	must(t, os.WriteFile(config, []byte("[gc]\nkeep = 1\n"), 0o644))
	doctor("`oku gc` deletes 51 of the 51 store paths")

	_, err = m.run(t, "", "gc")
	must(t, err)
	doctor("")
}

package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/y3owk1n/oku/internal/status"
)

// agedGenerations gives m four generations, made 60, 40, 10 and 0 days ago. The
// package "one" is in the first alone.
func agedGenerations(t *testing.T, m machine) {
	t.Helper()

	for i, step := range []struct {
		args []string
		days int
	}{
		{[]string{"add", m.namedManifest(t, "one", "one", "one")}, 60},
		{[]string{"remove", "one"}, 40},
		{[]string{"add", m.namedManifest(t, "two", "two", "two")}, 10},
		{[]string{"add", m.namedManifest(t, "three", "three", "three")}, 0},
	} {
		_, err := m.run(t, "", step.args...)
		must(t, err)

		path := filepath.Join(m.genDir(i+1), "oku-gen.toml")
		data, err := os.ReadFile(path)
		must(t, err)

		created := time.Now().AddDate(0, 0, -step.days).UTC().Format(time.RFC3339)
		data = regexp.MustCompile(`(?m)^created = .*$`).ReplaceAll(data, []byte("created = "+created))
		must(t, os.WriteFile(path, data, 0o644))
	}
}

func (m machine) generationsLeft(t *testing.T) []int {
	t.Helper()

	var left []int

	for n := 1; n <= 4; n++ {
		if _, err := os.Stat(m.genDir(n)); err == nil {
			left = append(left, n)
		}
	}

	return left
}

func TestB604GCFollowsTheRetentionOfConfigToml(t *testing.T) {
	for _, c := range []struct {
		name, config string
		args         []string
		left         []int
	}{
		{"no setting", "", nil, []int{1, 2, 3, 4}},
		{"older_than", "[gc]\nolder_than = \"30d\"\n", nil, []int{2, 3, 4}},
		{"keep", "[gc]\nkeep = 1\n", nil, []int{4}},
		{"both keep", "[gc]\nkeep = 1\nolder_than = \"30d\"\n", nil, []int{2, 3, 4}},
		{"--keep replaces it", "[gc]\nolder_than = \"30d\"\n", []string{"--keep", "1"}, []int{4}},
		{"--older-than replaces it", "[gc]\nkeep = 1\n", []string{"--older-than", "30d"}, []int{2, 3, 4}},
		{"--dry-run", "[gc]\nkeep = 1\n", []string{"--dry-run"}, []int{1, 2, 3, 4}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newMachine(t)
			agedGenerations(t, m)
			must(t, os.WriteFile(filepath.Join(m.config, "config.toml"), []byte(c.config), 0o644))

			out, err := m.run(t, "", append([]string{"gc"}, c.args...)...)
			must(t, err)

			if left := m.generationsLeft(t); !slices.Equal(left, c.left) {
				t.Fatalf("gc left the generations %v, want %v:\n%s", left, c.left, out)
			}

			// gc names the setting when that is what deletes generations.
			fromConfig := c.config != "" && (c.args == nil || c.args[0] == "--dry-run")
			if got := strings.Contains(out, "[gc] in config.toml"); got != fromConfig {
				t.Fatalf("gc names the setting: %v, want %v:\n%s", got, fromConfig, out)
			}
		})
	}
}

func TestB604DuCountsWhatTheRetentionFrees(t *testing.T) {
	m := newMachine(t)
	agedGenerations(t, m)

	if out := m.stdout(t, "du"); !strings.Contains(out, "`oku gc --older-than 30d`") {
		t.Fatalf("du names no command that frees old generations:\n%s", out)
	}

	must(t, os.WriteFile(filepath.Join(m.config, "config.toml"), []byte("[gc]\nkeep = 1\n"), 0o644))

	if out := m.stdout(t, "du"); strings.Contains(out, "--older-than") || strings.Contains(out, "old generations") {
		t.Fatalf("du still names old generations that gc deletes:\n%s", out)
	}

	var du struct {
		GCFrees int64 `json:"gc_frees"`
	}
	must(t, json.Unmarshal([]byte(m.stdout(t, "du", "--json")), &du))

	out, err := m.run(t, "", "gc")
	must(t, err)

	if du.GCFrees == 0 || !strings.Contains(out, "freed "+status.Size(du.GCFrees)) {
		t.Fatalf("du says gc frees %s:\n%s", status.Size(du.GCFrees), out)
	}
}

func TestB604TheRetentionLeavesTheAgeOfTheCacheAlone(t *testing.T) {
	m := newMachine(t)
	must(t, os.MkdirAll(m.config, 0o755))
	must(t, os.WriteFile(filepath.Join(m.config, "config.toml"), []byte("[gc]\nolder_than = \"30d\"\n"), 0o644))

	download := filepath.Join(m.cache, "downloads", strings.Repeat("a", 64))
	must(t, os.MkdirAll(filepath.Dir(download), 0o755))
	must(t, os.WriteFile(download, []byte("x"), 0o644))

	old := time.Now().Add(-72 * time.Hour)
	must(t, os.Chtimes(download, old, old))

	_, err := m.run(t, "", "gc", "--cache")
	must(t, err)

	if _, err := os.Stat(download); err == nil {
		t.Fatal("gc --cache kept a download that no install read for three days")
	}
}

func TestB604GCRefusesARetentionItCannotRead(t *testing.T) {
	m := newMachine(t)
	agedGenerations(t, m)

	for config, key := range map[string]string{
		"[gc]\nolder_than = \"30\"\n":      "gc.older_than",
		"[gc]\nolder_than = \"0\"\n":       "gc.older_than",
		"[gc]\nolder_than = \"\"\n":        "gc.older_than",
		"[gc]\nolder_than = \"200000d\"\n": "gc.older_than",
		"[gc]\nkeep = 0\n":                 "gc.keep",
		"[gc]\nkeep = -1\n":                "gc.keep",
	} {
		must(t, os.WriteFile(filepath.Join(m.config, "config.toml"), []byte(config), 0o644))

		if out, err := m.run(t, "", "gc"); err == nil || !strings.Contains(err.Error(), key) ||
			!strings.Contains(err.Error(), "config.toml") {
			t.Errorf("gc with %q gives %v, want an error that names %s:\n%s", config, err, key, out)
		}
	}

	if left := m.generationsLeft(t); len(left) != 4 {
		t.Fatalf("gc deleted generations, %v are left", left)
	}
}

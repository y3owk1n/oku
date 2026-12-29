package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// appSettings is a settings file as an app writes it, with comments of the user.
const appSettings = `{
  // my theme
  "theme": "light", // for the day
  "env": { "LANG": "C" },
  "permissions": {
    "allow": ["Read"],
    "deny": []
  },
  "size": 12
}
`

// mergeMachine is a machine with an app whose settings file holds have, and a
// list that merges source into it.
func mergeMachine(t *testing.T, have, source string) (machine, string) {
	t.Helper()

	m := newMachine(t)
	app := home(".app", "settings.json")
	must(t, os.MkdirAll(filepath.Dir(app), 0o755))

	if have != "" {
		must(t, os.WriteFile(app, []byte(have), 0o600))
	}

	m.writeFilesList(t, "[vars]\nfont = \"Iosevka\"\n[files]\n"+
		"\"{{home}}/.app/settings.json\" = { merge = \"./files/app.json\" }\n")
	m.writeMergeSource(t, source)

	return m, app
}

func (m machine) writeMergeSource(t *testing.T, source string) {
	t.Helper()

	must(t, os.MkdirAll(filepath.Join(m.config, "files"), 0o755))
	must(t, os.WriteFile(filepath.Join(m.config, "files", "app.json"), []byte(source), 0o644))
}

func (m machine) wantFile(t *testing.T, path, want string) {
	t.Helper()

	got, err := os.ReadFile(path)
	must(t, err)

	if string(got) != want {
		t.Fatalf("%s holds\n%s\nwant\n%s", path, got, want)
	}
}

func TestB653AMergeSetsItsKeysAndKeepsTheRestOfTheFile(t *testing.T) {
	m, app := mergeMachine(t, appSettings, `{
  // what I want everywhere
  "theme": "dark",
  "env": { "FONT": "{{font}} {{home}}" },
  "permissions": { "deny": ["Bash(rm:*)"] },
  "hooks": { "Stop": [{ "run": "say done", "after": 1.50 }] }
}`)

	// An older oku wrote the ledger with a mode that lets every user read it.
	must(t, os.MkdirAll(m.data, 0o755))
	must(t, os.WriteFile(filepath.Join(m.data, "exposed.toml"), nil, 0o644))

	out, err := m.run(t, "", "sync")
	must(t, err)

	font, err := json.Marshal("Iosevka " + home())
	must(t, err)

	want := `{
  // my theme
  "theme": "dark", // for the day
  "env": { "LANG": "C", "FONT": ` + string(font) + ` },
  "permissions": {
    "allow": ["Read"],
    "deny": [
      "Bash(rm:*)"
    ]
  },
  "size": 12,
  "hooks": {
    "Stop": [
      {
        "run": "say done",
        "after": 1.50
      }
    ]
  }
}
`
	m.wantFile(t, app, want)

	if !strings.Contains(out, "set "+app+" /permissions/deny") {
		t.Fatalf("sync should name each key it set:\n%s", out)
	}

	// The ledger holds values of the file, which only the user can read.
	for _, path := range []string{app, filepath.Join(m.data, "exposed.toml")} {
		info, err := os.Stat(path)
		must(t, err)

		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			t.Fatalf("%s should be for the user alone, it is %v", path, info.Mode())
		}
	}

	out, err = m.run(t, "", "sync")
	must(t, err)

	if !strings.Contains(out, "already in sync") {
		t.Fatalf("a second sync should have nothing to do:\n%s", out)
	}

	_, err = m.run(t, "", "self", "uninstall", "--yes")
	must(t, err)
	m.wantFile(t, app, appSettings)
}

func TestB653AMergeCreatesAFileAndRemovesItAgain(t *testing.T) {
	m, app := mergeMachine(t, "", `{"a/b": {"~c": true}}`)

	_, err := m.run(t, "", "sync")
	must(t, err)
	m.wantFile(t, app, "{\n  \"a/b\": {\n    \"~c\": true\n  }\n}\n")

	m.writeFilesList(t, "")

	_, err = m.run(t, "", "sync")
	must(t, err)

	if exists(app) {
		t.Fatal("a file that oku created should go with its last key")
	}
}

func TestB653AMergeWritesEveryTargetOfAlso(t *testing.T) {
	m := newMachine(t)
	m.writeFilesList(t, "[files]\n\"{{home}}/a.json\" = { merge = \"./files/app.json\", also = [\"{{home}}/b.json\"] }\n")
	m.writeMergeSource(t, `{"theme": "dark"}`)

	_, err := m.run(t, "", "sync")
	must(t, err)

	for _, name := range []string{"a.json", "b.json"} {
		m.wantFile(t, home(name), "{\n  \"theme\": \"dark\"\n}\n")
	}
}

func TestB654SyncSetsAKeyAgainThatTheAppChanged(t *testing.T) {
	m, app := mergeMachine(t, "{\n  \"size\": 12\n}\n", `{"theme": "dark", "scale": 1.0}`)

	_, err := m.run(t, "", "sync")
	must(t, err)

	// The app writes its own form of the file, and the user picks another theme.
	theirs := `{"scale":1,"size":14,"theme":"light"}`
	must(t, os.WriteFile(app, []byte(theirs), 0o600))

	out, err := m.run(t, "", "sync", "--dry-run")
	must(t, err)
	m.wantFile(t, app, theirs)

	if !strings.Contains(out, "would change the setting "+app+" /theme") || strings.Contains(out, "/scale") {
		t.Fatalf("the dry run should name theme alone:\n%s", out)
	}

	out, err = m.run(t, "", "sync")
	must(t, err)
	m.wantFile(t, app, `{"scale":1,"size":14,"theme":"dark"}`)

	if !strings.Contains(out, "set "+app+" /theme again, because it changed outside oku") {
		t.Fatalf("sync should name the key:\n%s", out)
	}
}

func TestB655AKeyThatLeavesTheSourceGetsItsOldValueBack(t *testing.T) {
	m, app := mergeMachine(t, appSettings, `{"theme": "dark", "permissions": {"deny": ["a"]}, "new": {"x": 1}}`)

	_, err := m.run(t, "", "sync")
	must(t, err)

	m.writeMergeSource(t, `{"theme": "blue"}`)

	_, err = m.run(t, "", "sync")
	must(t, err)
	m.wantFile(t, app, strings.Replace(appSettings, `"light"`, `"blue"`, 1))

	_, err = m.run(t, "", "rollback")
	must(t, err)

	got, err := os.ReadFile(app)
	must(t, err)

	for _, want := range []string{`"theme": "dark"`, "\"deny\": [\n      \"a\"\n    ]", "\"new\": {\n    \"x\": 1\n  }"} {
		if !strings.Contains(string(got), want) {
			t.Fatalf("rollback should bring back %s, the file holds\n%s", want, got)
		}
	}

	m.writeFilesList(t, "")

	_, err = m.run(t, "", "sync")
	must(t, err)
	m.wantFile(t, app, appSettings)
}

func TestB656AMergeThatCannotApplyChangesNothing(t *testing.T) {
	for name, c := range map[string]struct{ have, source, want string }{
		"a broken file":     {`{"theme": }`, `{"theme": "dark"}`, "is not valid JSON"},
		"no object":         {`[1]`, `{"theme": "dark"}`, "holds no JSON object"},
		"a value above":     {`{"env": "x"}`, `{"theme": "dark", "env": {"A": "1"}}`, "/env is not an object"},
		"a name twice":      {`{"a": 1, "a": 2}`, `{"a": 3}`, "has /a twice"},
		"a broken source":   {`{}`, `{"theme"}`, "app.json"},
		"an empty object":   {`{}`, `{"env": {}}`, "/env is an empty object"},
		"a source twice":    {`{}`, `{"a": 1, "a": 2}`, "/a is there twice"},
		"a source no table": {`{}`, `["a"]`, "a merge source is a JSON object"},
		"a secret":          {`{}`, `{"a": "{{secret.token}}"}`, "a merge takes no secret"},
		"an unset variable": {`{}`, `{"a": "{{nope}}"}`, "nope is not set in [vars]"},
	} {
		t.Run(name, func(t *testing.T) {
			m, app := mergeMachine(t, c.have, c.source)

			_, err := m.run(t, "", "sync")
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want an error with %q, got %v", c.want, err)
			}

			m.wantFile(t, app, c.have)

			if exists(m.pending()) {
				t.Fatal("the sync should stop before it starts to change anything")
			}
		})
	}
}

func TestB655AnObjectLeftEmptyGoesUnlessItHasAComment(t *testing.T) {
	source := `{"env": {"A": "1"}, "hooks": {"Stop": []}}`

	for name, c := range map[string]struct{ have, want string }{
		"an empty object": {
			"{\r\n  \"size\": 12,\r\n  \"env\": {}\r\n}\r\n",
			"{\r\n  \"size\": 12\r\n}\r\n",
		},
		"a comment": {
			"{\n  \"size\": 12, // in px\n  // for the shell\n  \"env\": {}\n}\n",
			"{\n  \"size\": 12, // in px\n  // for the shell\n  \"env\": {}\n}\n",
		},
		"an empty file": {"{}\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			m, app := mergeMachine(t, c.have, source)

			_, err := m.run(t, "", "sync")
			must(t, err)

			if strings.Contains(c.have, "\r\n") {
				got, err := os.ReadFile(app)
				must(t, err)

				if strings.Count(string(got), "\n") != strings.Count(string(got), "\r\n") {
					t.Fatalf("the file should keep its line endings:\n%q", got)
				}
			}

			m.writeFilesList(t, "")

			_, err = m.run(t, "", "sync")
			must(t, err)

			if c.want == "" {
				if exists(app) {
					t.Fatal("a file left with nothing should go")
				}

				return
			}

			m.wantFile(t, app, c.want)
		})
	}
}

func TestB655APathMayTurnFromALinkIntoAMergeAndBack(t *testing.T) {
	m, app := mergeMachine(t, "", `{"theme": "dark"}`)
	merge, err := os.ReadFile(filepath.Join(m.config, "oku.toml"))
	must(t, err)

	link := "[files]\n\"{{home}}/.app/settings.json\" = { link = \"./files/app.json\" }\n"

	for _, body := range []string{link, string(merge)} {
		m.writeFilesList(t, body)

		_, err := m.run(t, "", "sync")
		must(t, err)
	}

	// The app's own key would be lost, so the file stays.
	theirs := "{\n  \"theme\": \"dark\",\n  \"size\": 12\n}\n"
	must(t, os.WriteFile(app, []byte(theirs), 0o600))

	_, err = m.run(t, "", "rollback")
	if err == nil || !strings.Contains(err.Error(), "already exists and oku did not put it there") {
		t.Fatalf("want a file with the app's keys kept, got %v", err)
	}

	m.wantFile(t, app, theirs)
	must(t, os.WriteFile(app, []byte(`{"theme": "dark"}`), 0o600))

	_, err = m.run(t, "", "rollback")
	must(t, err)
	m.wantFile(t, app, `{"theme": "dark"}`)

	if m.writeMergeSource(t, `{"theme": "blue"}`); runtime.GOOS != "windows" {
		m.wantFile(t, app, `{"theme": "blue"}`)
	}
}

func TestB653AMergeKeepsAByteOrderMark(t *testing.T) {
	m, app := mergeMachine(t, "\ufeff{\"size\":12}", `{"theme": "dark"}`)

	_, err := m.run(t, "", "sync")
	must(t, err)
	m.wantFile(t, app, "\ufeff{\"size\":12,\"theme\":\"dark\"}")
}

func TestB656AnAppThatReplacesAnObjectBlocksOnlyTheKeysToSet(t *testing.T) {
	for name, leave := range map[string]func(m machine){
		"the entry leaves": func(m machine) {
			m.writeFilesList(t, "")

			_, err := m.run(t, "", "sync")
			must(t, err)
		},
		"uninstall": func(m machine) {
			_, err := m.run(t, "", "self", "uninstall", "--yes")
			must(t, err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			m, app := mergeMachine(t, `{"env":{"A":"0"},"theme":"light"}`, `{"env": {"A": "1", "B": "2"}, "theme": "dark"}`)

			_, err := m.run(t, "", "sync")
			must(t, err)

			theirs := `{"env":"none","theme":"dark"}`
			must(t, os.WriteFile(app, []byte(theirs), 0o600))

			_, err = m.run(t, "", "sync")
			if err == nil || !strings.Contains(err.Error(), "/env is not an object") {
				t.Fatalf("want the value in the way named, got %v", err)
			}

			m.wantFile(t, app, theirs)

			if exists(m.pending()) {
				t.Fatal("the sync should stop before it starts to change anything")
			}

			leave(m)
			m.wantFile(t, app, `{"env":"none","theme":"light"}`)
		})
	}
}

func TestB656AMergeIsOneKindOfFile(t *testing.T) {
	m := newMachine(t)

	for entry, want := range map[string]string{
		`{ merge = "./a.json", mode = "0600" }`: "mode does not apply to a merge",
		`{ merge = "./a.json", text = "x" }`:    "exactly one of",
	} {
		m.writeFilesList(t, "[files]\n\"{{home}}/a.json\" = "+entry+"\n")

		if _, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: want an error with %q, got %v", entry, want, err)
		}
	}
}

func TestB657AValueMayBecomeAnObjectAndBack(t *testing.T) {
	m, app := mergeMachine(t, "{\n  \"size\": 12\n}\n", `{"env": "none"}`)

	for _, step := range [][2]string{
		{`{"env": "none"}`, "{\n  \"size\": 12,\n  \"env\": \"none\"\n}\n"},
		{`{"env": {"A": "1"}}`, "{\n  \"size\": 12,\n  \"env\": {\n    \"A\": \"1\"\n  }\n}\n"},
		{`{"env": "none"}`, "{\n  \"size\": 12,\n  \"env\": \"none\"\n}\n"},
	} {
		m.writeMergeSource(t, step[0])

		_, err := m.run(t, "", "sync")
		must(t, err)
		m.wantFile(t, app, step[1])
	}
}

func TestB226ListNamesAMergeAndItsKeys(t *testing.T) {
	m, app := mergeMachine(t, appSettings, `{"theme": "dark", "new": [1]}`)

	_, err := m.run(t, "", "sync")
	must(t, err)

	out, err := m.run(t, "", "list", "--files")
	must(t, err)

	if !strings.Contains(out, "merge") || !strings.Contains(out, "./files/app.json") {
		t.Fatalf("list --files should show the merge:\n%s", out)
	}

	out, err = m.run(t, "", "list", "--settings", "--json")
	must(t, err)

	path, err := json.Marshal(app)
	must(t, err)

	for _, want := range []string{string(path), `"/theme"`, `"dark"`, `\"light\"`, `"/new"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("list --settings should show %s:\n%s", want, out)
		}
	}
}

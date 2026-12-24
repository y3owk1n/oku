package cli_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// listRepo makes the fixtures a git repo with base.toml as its list, includes
// it in the global list, and returns a function that commits new list text.
func listRepo(t *testing.T, m machine, text string) func(string) {
	t.Helper()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}

	commit := func(text string) {
		must(t, os.WriteFile(filepath.Join(m.fixtures, "base.toml"), []byte(text), 0o644))

		for _, args := range [][]string{
			{"init", "--quiet"},
			{"add", "."},
			{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "list"},
		} {
			cmd := exec.Command("git", append([]string{"-C", m.fixtures}, args...)...)
			cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull)

			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
	}

	commit(text)

	must(t, os.MkdirAll(m.config, 0o755))
	must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"),
		[]byte("include = [\"git+file://"+m.fixtures+"#base.toml\"]\n"), 0o644))

	return commit
}

func TestB475UpdateShowsAChangedIncludeAndAsks(t *testing.T) {
	m := newMachine(t)
	m.namedManifest(t, "extra", "extra", "extra")
	m.namedManifest(t, "other", "other", "other")

	commit := listRepo(t, m, "[packages]\nextra = \"./extra.toml\"\n")

	if out, err := m.run(t, "", "sync"); err != nil {
		t.Fatalf("sync: %v\n%s", err, out)
	}

	commit("[packages]\nextra = \"./extra.toml\"\nother = \"./other.toml\"\n")

	out, err := m.run(t, "", "update")
	if err == nil || !strings.Contains(err.Error(), "pass --yes") {
		t.Fatalf("want update without a terminal refused, got %v:\n%s", err, out)
	}

	if !strings.Contains(out, "[packages]") || !strings.Contains(out, `+ other = "./other.toml"`) ||
		strings.Contains(out, `extra = "./extra.toml"`) {
		t.Fatalf("want the added line under its table and no unchanged line, got:\n%s", out)
	}

	m.opts.Interactive = yes()

	if out, err := m.run(t, "n\n", "update"); err == nil || exists(m.profile("bin", "other")) {
		t.Fatalf("a no should change nothing, got %v:\n%s", err, out)
	}

	if out, err := m.run(t, "y\n", "update"); err != nil || !exists(m.profile("bin", "other")) {
		t.Fatalf("a yes should take the change: %v\n%s", err, out)
	}
}

func TestB476AListAtAURLShowsItsWholeTextAndYesTakesIt(t *testing.T) {
	m := newMachine(t)

	server := httptest.NewServer(http.FileServer(http.Dir(m.fixtures)))
	t.Cleanup(server.Close)

	m.namedManifest(t, "extra", "extra", "extra")
	m.namedManifest(t, "other", "other", "other")

	base := filepath.Join(m.fixtures, "base.toml")
	must(t, os.WriteFile(base, []byte("[packages]\nextra = \""+server.URL+"/extra.toml\"\n"), 0o644))
	must(t, os.MkdirAll(m.config, 0o755))
	must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"),
		[]byte("include = [\""+server.URL+"/base.toml\"]\n"), 0o644))

	if out, err := m.run(t, "", "sync"); err != nil {
		t.Fatalf("sync: %v\n%s", err, out)
	}

	must(t, os.WriteFile(base, []byte("[packages]\nother = \""+server.URL+"/other.toml\"\n"), 0o644))

	out, err := m.run(t, "", "update")
	if err == nil || !strings.Contains(out, "this is the whole list") {
		t.Fatalf("want the whole list shown and the update refused, got %v:\n%s", err, out)
	}

	out, err = m.run(t, "", "update", "--yes")
	if err != nil || !strings.Contains(out, "--yes took the changed included list") {
		t.Fatalf("--yes should take the change and say so: %v\n%s", err, out)
	}
}

func TestB619UpdateShowsTheChangedFilesOfAnIncludeAndAsks(t *testing.T) {
	m := newMachine(t)
	linked := func() string {
		data, err := os.ReadFile(filepath.Join(os.Getenv("HOME"), "linked"))
		must(t, err)

		return string(data)
	}
	write := func(name, text string) {
		path := filepath.Join(m.fixtures, name)
		must(t, os.MkdirAll(filepath.Dir(path), 0o755))
		must(t, os.WriteFile(path, []byte(text), 0o644))
	}
	entries := "[files]\n\"{{home}}/linked\" = { link = \"./linked.sh\" }\n" +
		"\"{{home}}/rendered\" = { render = \"./rendered.txt\" }\n\"{{home}}/dir\" = { link = \"./dir\" }\n"

	write("linked.sh", "echo one\necho same\n")
	write("rendered.txt", "one\n")
	write("dir/a", "one\n")
	write("dir/b", "one\n")
	must(t, os.Symlink("../behind.txt", filepath.Join(m.fixtures, "dir", "c")))
	write("behind.txt", "one\n")
	write("unused.txt", "one\n")
	write("later.txt", "there from the start\n")

	commit := listRepo(t, m, entries)

	if out, err := m.run(t, "", "sync"); err != nil {
		t.Fatalf("sync: %v\n%s", err, out)
	}

	// A file that no entry names asks nothing.
	write("unused.txt", "two\n")
	commit(entries)

	if out, err := m.run(t, "", "update"); err != nil || strings.Contains(out, "unused") {
		t.Fatalf("a file the list does not place needs no question: %v\n%s", err, out)
	}

	write("linked.sh", "echo two\necho same\n")
	write("rendered.txt", "two\u202e\n")
	write("dir/a", "two\n")
	write("dir/new", "\x00\x01")
	must(t, os.Remove(filepath.Join(m.fixtures, "dir", "b")))
	write("behind.txt", "behind two\n")
	commit(entries)

	out, err := m.run(t, "", "update")
	if err == nil || !strings.Contains(err.Error(), "pass --yes") {
		t.Fatalf("want update without a terminal refused, got %v:\n%s", err, out)
	}

	for _, want := range []string{
		"linked.sh", "-echo one", "+echo two", "rendered.txt", `+two\u202e`, "dir/a", "dir/new", "dir/b", "+behind two",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the review does not show %q:\n%s", want, out)
		}
	}

	m.opts.Interactive = yes()

	if out, err := m.run(t, "n\n", "update"); err == nil || !strings.Contains(linked(), "one") {
		t.Fatalf("a no should change nothing, got %v:\n%s", err, out)
	}

	if out, err := m.run(t, "y\n", "update"); err != nil || !strings.Contains(linked(), "two") {
		t.Fatalf("a yes should take the change: %v\n%s", err, out)
	}

	// The user never saw a file that the list only now starts to place.
	commit(entries + "\"{{home}}/later\" = { link = \"./later.txt\" }\n")

	out, err = m.run(t, "n\n", "update")
	if err == nil || !strings.Contains(out, "+there from the start") || strings.Contains(out, "echo") {
		t.Fatalf("want the text of the added file only, got %v:\n%s", err, out)
	}

	write("linked.sh", "echo three\n")
	commit(entries)

	out, err = m.run(t, "", "update", "--yes")
	if err != nil || !strings.Contains(out, "--yes took the changed files of the included list") || !strings.Contains(out, "linked.sh") {
		t.Fatalf("--yes should take the files and name them: %v\n%s", err, out)
	}
}

func TestB619AChangedSecretOfAnIncludeIsNamedWithoutItsText(t *testing.T) {
	m := newMachine(t)
	key := m.ageKey(t, "")
	secret := func(value string) {
		m.encrypt(t, "token.age", value, key)

		data, err := os.ReadFile(filepath.Join(m.config, "token.age"))
		must(t, err)
		must(t, os.MkdirAll(m.fixtures, 0o755))
		must(t, os.WriteFile(filepath.Join(m.fixtures, "token.age"), data, 0o644))
	}
	entry := "[files]\n\"{{home}}/token\" = { secret = \"./token.age\" }\n"

	secret("one")
	commit := listRepo(t, m, entry)

	if out, err := m.run(t, "", "sync"); err != nil {
		t.Fatalf("sync: %v\n%s", err, out)
	}

	secret("two")
	commit(entry)

	out, err := m.run(t, "", "update")
	if err == nil || !strings.Contains(out, "token.age changed, and it is encrypted") || strings.Contains(out, "age-encryption") {
		t.Fatalf("want the file named without its text, got %v:\n%s", err, out)
	}
}

package schema_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/manifest"
)

// format is one of the two files a schema describes.
type format struct {
	schema *jsonschema.Schema
	// parse is how oku reads the file.
	parse func(text string) error
}

func formats(t *testing.T) (okuToml, pkg format) {
	t.Helper()

	compiler := jsonschema.NewCompiler()

	compile := func(name string) *jsonschema.Schema {
		compiled, err := compiler.Compile(name)
		if err != nil {
			t.Fatal(err)
		}

		return compiled
	}

	okuToml = format{compile("oku.schema.json"), func(text string) error {
		_, err := list.Parse([]byte(text), list.FileName)

		return err
	}}
	pkg = format{compile("oku.pkg.schema.json"), func(text string) error {
		if found := manifest.Lint([]byte(text)).Errors; len(found) > 0 {
			return lintError(found)
		}

		return nil
	}}

	return okuToml, pkg
}

type lintError []string

func (e lintError) Error() string { return strings.Join(e, "\n") }

// check validates text against the schema.
func (f format) check(t *testing.T, text string) error {
	t.Helper()

	var value map[string]any
	if err := toml.Unmarshal([]byte(text), &value); err != nil {
		t.Fatalf("%v in\n%s", err, text)
	}

	if value == nil {
		value = map[string]any{}
	}

	return f.schema.Validate(value)
}

var tomlBlock = regexp.MustCompile("(?ms)^```toml\n(.*?)^```$")

// examples returns the TOML of the docs and the TOML files of the repo.
func examples(t *testing.T) []string {
	t.Helper()

	var texts []string

	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() && (d.Name() == ".git" || d.Name() == "testdata") {
			return filepath.SkipDir
		}

		ext := filepath.Ext(path)
		if ext != ".md" && ext != ".toml" {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		if ext == ".toml" {
			texts = append(texts, text)

			return nil
		}

		for _, match := range tomlBlock.FindAllStringSubmatch(text, -1) {
			texts = append(texts, match[1])
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return texts
}

// TestB631SchemaTakesWhatOkuTakes checks the examples of the docs, most of
// which show one table, so a manifest gets the tables that it needs.
func TestB631SchemaTakesWhatOkuTakes(t *testing.T) {
	okuToml, pkg := formats(t)

	const (
		name     = "[package]\nname = \"tool\"\n"
		version  = "[version]\nvalue = \"1.0.0\"\n"
		artifact = "[[artifact]]\nurl = \"https://example.com/tool\"\nbin = [\"tool\"]\n"
	)

	var lists, manifests int

	for _, text := range examples(t) {
		if okuToml.parse(text) == nil {
			lists++

			if err := okuToml.check(t, text); err != nil {
				t.Errorf("oku reads this oku.toml and the schema refuses it: %v\n%s", err, text)
			}
		}

		for _, whole := range []string{
			text, text + name, text + name + version, text + version,
			text + name + artifact, text + name + version + artifact,
		} {
			if pkg.parse(whole) != nil {
				continue
			}

			manifests++

			if err := pkg.check(t, whole); err != nil {
				t.Errorf("oku reads this manifest and the schema refuses it: %v\n%s", err, whole)
			}

			break
		}
	}

	if lists < 40 || manifests < 40 {
		t.Errorf("checked %d lists and %d manifests of the docs, want at least 40 of each", lists, manifests)
	}
}

func TestB631SchemaTakesEveryForm(t *testing.T) {
	okuToml, pkg := formats(t)

	const head = "[package]\nname = \"tool\"\n[version]\nvalue = \"1.0.0\"\n"

	for _, tt := range []struct {
		file  format
		texts []string
	}{
		{okuToml, []string{
			"",
			"include = [\"./a.toml\", { ref = \"./b.toml\", when = [{ host = \"work\" }, { libc = \"musl\" }] }]",
			"[packages]\na = { ref = \"github:a/b\", min_release_age = \"0\", when = { os = \"freebsd\", arch = \"riscv64\" } }",
			"[packages]\na = { ref = \"github:a/b\", asset = \"a-*\", bin = [\"a\"] }\nb = { ref = \"github:a/c\", from_source = true }",
			"[lock]\nunknown_release_age = \"allow\"\nunverified = \"refuse\"",
			"[runtimes]\nnode = { ref = \"github:a/b\", when = [{ os = \"linux\", arch = \"arm64\", libc = \"musl\" }] }",
			"[env]\nA = \"\"\nB = false\nPATH = { prepend = [\"bin\"] }\nMANPATH = { prepend = [\"man\"] }\nC = { required = \"\" }",
			"[env]\nfile = \"a variable of that name\"",
			"[[env.file]]\npath = \".env\"\nscope = \"exec\"\nunless = [\"CI\"]\nsecret = true\noptional = true",
			"[vars]\na = \"b\"\n[vars.theme.dark]\nbase00 = \"#000\"",
			"[files]\n\"{{home}}/a\" = { text = \"\", mode = \"0600\", vars = { a = \"b\" }, also = [\"{{home}}/b\"] }",
			"[files]\n\"{{home}}/a\" = { link = \"\", text = \"a\" }",
			"[files]\n\"{{home}}/a\" = { secret = \"s.yaml\", key = \"a/b\" }",
			"[registry.'hkcu\\Software\\Tool']\nSize = 3\n[registry.'HKEY_CURRENT_USER\\Software\\Tool']\n\"\" = \"x\"",
			"[defaults.NSGlobalDomain]\nKeyRepeat = 2\nlist = [1, 2]\nd = { a = 1.5 }\n[defaults-currenthost.\"com.apple.x\"]\na = 1",
			"[host]\ngl = { apk = \"mesa-gl\", zypper = \"Mesa-libGL1\", pacman = \"libgl\" }",
			"[host]\ngl = { dnf = \"pkgconfig(gl)\", apt = \"libgl1\", when = { host = \"work\" } }",
		}},
		{pkg, []string{
			head,
			head + "[[artifact]]\nurl = \"https://e.com/x\"\ndata = true\nstrip = 1",
			head + "[[artifact]]\nurl = \"https://e.com/x\"\nbin = [\"a\", { name = \"b\", run = \"node\", args = [\"x.js\"] }, { name = \"c\", path = \"d\" }]\n" +
				"app = [\"Foo.app\", { path = \"bin/foo\", name = \"Foo\", icon = \"foo.png\" }]\ncompletions = { generate = \"tool completions {{shell}}\", name = \"tool\" }",
			head + "[[artifact]]\nurl = \"https://e.com/x\"\nbin = [\"a\"]\ncompletions = \"completions\"\n[[service]]\nname = \"a\"\ncommand = \"bin/a\"\nschedule = { at = \"03:00\", weekdays = [\"mon\"] }",
			"[package]\nname = \"tool\"\n[[artifact]]\nurl = \"https://e.com/x\"\nbin = [\"a\"]\nversion = { from = \"page\", repo = \"https://e.com\", json = [\"a.0.b\"], join = \"+\" }",
			head + "[[artifact]]\nurl = \"https://e.com/x\"\nbin = [\"a\"]\nintegrity = \"sha512-" + strings.Repeat("a", 86) + "==\"\n" +
				"completions = { bash = \"a.bash\", powershell = \"a.ps1\" }\n[[artifact]]\nurl = \"https://e.com/x\"\nbin = [\"a\"]\ncompletions = { pwsh = \"a.ps1\" }",
			"[package]\nname = \"tool\"\nsigner_workflow = \"a/b/.github/workflows/c.yml\"\n[version]\nfrom = \"github-releases\"\nrepo = \"a/b\"\n" +
				"[[artifact]]\nurl = \"https://e.com/x\"\nbin = [\"a\"]\nsigstore_bundle = \"https://e.com/a\"\nprovenance = \"https://e.com/b\"\n" +
				"[[artifact]]\nurl = \"https://e.com/x\"\nbin = [\"a\"]\nsigstore_signature = \"https://e.com/a\"\nsigstore_certificate = \"https://e.com/b\"\n" +
				"sha256_url = \"https://e.com/c\"\nsha256_url_signature = \"https://e.com/d\"\nsha256_url_certificate = \"https://e.com/e\"",
			"[package]\nname = \"tool\"\n[[artifact]]\nurl = \"https://e.com/x\"\nbin = [\"a\"]\nversion = { from = \"github-releases\", repo = \"a/b\", latest = true }",
			head + "[build]\nsource = { url = \"https://e.com/x\", sha256 = \"a\", strip = 1 }\n[[build.step]]\ncopy = { from = \"a\", to = \"b\" }\n[[build.step]]\npatch = { file = \"a\", strip = 1 }\n" +
				"[[build.step]]\ninstall = { bin = [\"a\"], man = [\"a.1\"], lib = [\"b\"], include = [\"c\"], share = [\"d\"], app = [\"e.app\"], font = [\"f.ttf\"], completions = \"g\" }",
			head + "[build]\nsource = { url = \"https://e.com/x\", sha256_url = \"https://e.com/y\" }",
			head + "[[service]]\nname = \"a\"\ncommand = \"bin/a\"\ninteractive = true",
			head + "[host]\ngl = { apk = \"mesa-gl\", zypper = \"Mesa-libGL1\" }",
			head + "[build]\nneeds = [\"cc\"]\ndeps = [\"github:a/b\", { ref = \"github:a/c\", version = \">=3\", when = { os = \"linux\" } }]\n" +
				"[[build.step]]\nvendor = \"npm\"\npackage = \"@a/b\"\nscripts = [\"c\"]\n[[build.step]]\npatch = { file = \"a.diff\" }\n[[build.step]]\nfetch = { url = \"https://e.com/x\", sha256_url = \"https://e.com/y\", to = \"x\" }",
		}},
	} {
		for _, text := range tt.texts {
			if err := tt.file.parse(text); err != nil {
				t.Errorf("oku refuses this, so it is no example: %v\n%s", err, text)
			}

			if err := tt.file.check(t, text); err != nil {
				t.Errorf("the schema refuses what oku reads: %v\n%s", err, text)
			}
		}
	}
}

func TestB631SchemaRefusesMistakes(t *testing.T) {
	okuToml, pkg := formats(t)

	const (
		head     = "[package]\nname = \"tool\"\n[version]\nvalue = \"1.0.0\"\n"
		artifact = head + "[[artifact]]\nurl = \"https://e.com/x\"\n"
	)

	for _, tt := range []struct {
		file  format
		texts []string
	}{
		{okuToml, []string{
			"[package]\na = \"github:a/b\"",
			"[packages]\na = { ref = \"github:a/b\", verison = \"1\" }",
			"[packages]\na = { ref = \"github:a/b\", version = 22 }",
			"[packages]\na = { version = \"22\" }",
			"[packages]\na = { ref = \"github:a/b\", when = { os = \"macos\" } }",
			"[packages]\na = { ref = \"github:a/b\", when = [] }",
			"[lock]\nplatforms = [\"linux-amd64\"]",
			"[lock]\nmin_release_age = \"3 days\"",
			"[lock]\nunverified = \"deny\"",
			"[runtimes]\nnode = { ref = \"github:a/b\", when = { host = \"work\" } }",
			"[runtimes]\nnode = { ref = \"github:a/b\", version = 22 }",
			"[env]\nA = true",
			"[env]\nPATH = \"/bin\"",
			"[env]\nLD_PRELOAD = \"x\"",
			"[env]\nA = { prepend = [\"a\"], required = \"b\" }",
			"[files]\n\"{{home}}/a\" = { link = \"a\", text = \"b\" }",
			"[files]\n\"{{home}}/a\" = { mode = \"0600\" }",
			"[files]\n\"{{home}}/a\" = { text = \"a\", mode = 600 }",
			"[secrets]\na = \"s.yaml\"",
			"[host]\na = { install = \"b\" }",
			"[registry.'HKLM\\Software']\na = 1",
			"[defaults.\"~/Library/x\"]\na = 1",
			"[vars]\na = 1",
		}},
		{pkg, []string{
			"[version]\nvalue = \"1.0.0\"",
			"[package]\nname = \"tool\"",
			"[package]\nname = \"Tool\"\n[version]\nvalue = \"1.0.0\"",
			"[package]\nname = \"tool\"\n[version]\nfrom = \"github\"",
			head + "[artifacts]\nurl = \"x\"",
			head + "[[app]]\nname = \"a\"",
			head + "[env]\nPATH = \"/bin\"",
			artifact,
			artifact + "bin = [\"a\"]\nsha256 = \"abc\"",
			artifact + "bin = [{ name = \"a\", runs = \"b\" }]",
			artifact + "bin = [{ name = \"a\", run = \"b\", args = \"c\" }]",
			head + "[runtime]\ndeps = [{ ref = \"github:a/b\", version = 22 }]",
			artifact + "bin = [\"a\"]\nmatch = { host = \"work\" }",
			artifact + "bin = [\"a\"]\ncompletions = { nu = \"a.nu\" }",
			artifact + "bin = [\"a\"]\nversion = { from = \"npm\", repo = \"a\" }",
			head + "[[build.step]]\nshell = \"sh\"",
			head + "[[build.step]]\nrun = \"a\"\ncopy = { from = \"a\", to = \"b\" }",
			head + "[[build.step]]\nvendor = \"yarn\"",
			head + "[[build.step]]\nfetch = { url = \"https://e.com/x\", to = \"x\" }",
			head + "[[service]]\nname = \"a\"\ncommand = \"bin/a\"\nrestart = \"yes\"",
			head + "[[service]]\nname = \"a\"\ncommand = \"bin/a\"\nschedule = { every = \"1d\" }",
		}},
	} {
		for _, text := range tt.texts {
			if tt.file.parse(text) == nil {
				t.Errorf("oku reads this, so it is no mistake:\n%s", text)
			}

			if tt.file.check(t, text) == nil {
				t.Errorf("the schema takes what oku refuses:\n%s", text)
			}
		}
	}
}

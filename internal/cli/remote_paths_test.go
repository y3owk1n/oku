package cli_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestB626ARemoteFileNamesNoRepoOfThisMachine(t *testing.T) {
	local := "git+file:///srv/repo"

	for name, c := range map[string]struct{ list, remote, want string }{
		"a dep": {
			"[packages]\ntool = \"@\"\n", toolHead + fixed + "[runtime]\ndeps = [\"" + local + "\"]\n" + acmeFile,
			"a remote manifest cannot depend on a local path",
		},
		"a package":  {"include = [\"@\"]\n", "[packages]\ntool = \"" + local + "\"\n", "a remote list cannot point at the local path " + local},
		"an include": {"include = [\"@\"]\n", "include = [\"" + local + "#x.toml\"]\n", "a remote list cannot point at the local path " + local},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMachine(t)

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, c.remote)
			}))
			t.Cleanup(server.Close)

			must(t, os.MkdirAll(m.config, 0o755))
			must(t, os.WriteFile(filepath.Join(m.config, "oku.toml"),
				[]byte(strings.ReplaceAll(c.list, "@", server.URL+"/x.toml")), 0o644))

			if out, err := m.run(t, "", "sync"); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want %q, got %v\n%s", c.want, err, out)
			}
		})
	}
}

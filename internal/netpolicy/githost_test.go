package netpolicy_test

import (
	"testing"

	"github.com/y3owk1n/oku/internal/netpolicy"
)

func TestB620TheHostThatGitConnectsTo(t *testing.T) {
	for raw, want := range map[string]string{
		"https://example.org/x":        "example.org",
		"ssh://git@example.org:22/x":   "example.org",
		"git@example.org:owner/repo":   "example.org",
		"example.org:owner/repo":       "example.org",
		"[::1]:repo":                   "::1",
		"git@[::1]:repo":               "::1",
		"[git@127.0.0.1:2222]:repo":    "127.0.0.1",
		"file:///srv/repo":             "",
		"/srv/repo":                    "",
		"../repo":                      "",
		"dir/a:b":                      "",
		`C:\src\repo`:                  "",
		"C:/src/repo":                  "",
		"http::http://127.0.0.1/x":     "error",
		"https::https://example.org/x": "error",
		"ext::sh -c id":                "error",
		"https:///x":                   "error",
		"https:example.org/x":          "https",
		" http://127.0.0.1/x":          "error",
		"git@:repo":                    "error",
		"[::1":                         "error",
	} {
		got, err := netpolicy.GitHost(raw)
		if err != nil {
			got = "error"
		}

		if got != want {
			t.Errorf("%q: want %q, got %q (%v)", raw, want, got, err)
		}
	}
}

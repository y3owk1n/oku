package ref_test

import (
	"runtime"
	"testing"

	"github.com/y3owk1n/oku/internal/ref"
)

func TestB625TheMachineOfANetworkShare(t *testing.T) {
	for path, want := range map[string]string{
		`\\server\share\tool.toml`:      "server",
		`//server/share/tool.toml`:      "server",
		`/\server/share`:                "server",
		`\\server@SSL\share`:            "server@SSL",
		`\\?\UNC\server\share\x`:        "server",
		`\??\unc\server\share\x`:        "server",
		`\\?\C:\x`:                      "",
		`\\?\GLOBALROOT\Device\Mup\s\x`: `\\?\GLOBALROOT\Device\Mup\s\x`,
		`\\localhost\c$\x`:              "",
		`C:\x\tool.toml`:                "",
		`\x\tool.toml`:                  "",
		`tool.toml`:                     "",
	} {
		if got := ref.ShareHost(path, "windows"); got != want {
			t.Errorf("%s on Windows is on %q, want %q", path, got, want)
		}

		if got := ref.ShareHost(path, "linux"); got != "" {
			t.Errorf("%s on Linux is on %q, want this machine", path, got)
		}
	}
}

func TestB625TheSourceOfARefOnAnotherMachine(t *testing.T) {
	wants := map[string]string{
		"git+file://server/x":         "server",
		"git+file:///srv/x":           "",
		"git+file://localhost/srv/x":  "",
		"git+https://example.org/%zz": "git+https://example.org/%zz",
	}
	if runtime.GOOS == "windows" {
		wants["git+file:////server/x"] = "server"
	}

	for s, want := range wants {
		r, err := ref.Parse(s)
		if err != nil {
			t.Fatal(err)
		}

		if got := r.Origin(); got != want {
			t.Errorf("%s has the source %q, want %q", s, got, want)
		}
	}
}

func TestB625AShareOfTheProjectsOwnServerNeedsNoTrust(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("only Windows opens a share by its path")
	}

	for dir, want := range map[string]string{`C:\project`: "server", `\\SERVER\work\project`: ""} {
		if got := ref.Elsewhere(dir, `\\server\share\tool.toml`); got != want {
			t.Errorf("from %s the share is on %q, want %q", dir, got, want)
		}
	}
}

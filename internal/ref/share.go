package ref

import (
	"runtime"
	"strings"
)

// ShareHost returns the machine whose network share the path on goos is on, or
// "" when it is on this machine. Only Windows opens a share by its path, such as
// \\server\share\x or //server/share/x, and it signs in to the server first.
func ShareHost(path, goos string) string {
	if goos != "windows" {
		return ""
	}

	path = strings.ReplaceAll(path, "/", `\`)
	if !strings.HasPrefix(path, `\\`) && !strings.HasPrefix(path, `\??\`) {
		return ""
	}

	parts := strings.Split(strings.TrimLeft(path, `\`), `\`)

	host := parts[0]
	if host == "?" || host == "." || host == "??" {
		switch rest := parts[1:]; {
		case len(rest) > 0 && len(rest[0]) == 2 && rest[0][1] == ':':
			return ""
		case len(rest) > 1 && strings.EqualFold(rest[0], "UNC"):
			host = rest[1]
		default:
			// Windows can also name a share in this form.
			return path
		}
	}

	if local(strings.ToLower(host)) {
		return ""
	}

	return host
}

// Elsewhere is ShareHost for a path that something in the folder dir names. It
// is "" for a share of the machine that dir is on too.
func Elsewhere(dir, path string) string {
	host := ShareHost(path, runtime.GOOS)
	if strings.EqualFold(host, ShareHost(dir, runtime.GOOS)) {
		return ""
	}

	return host
}

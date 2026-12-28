package settings

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Dconf is the settings database of GNOME and related desktops, through the
// dconf tool. Writing needs the dconf service and a D-Bus session.
type Dconf struct{}

// dconfPath is the dconf of the system. A program called dconf on the user's
// PATH, which a package could ship, would get every setting oku writes.
func dconfPath() string {
	for _, path := range []string{"/usr/bin/dconf", "/bin/dconf"} {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return ""
}

func dconf(args ...string) (string, error) {
	var stderr bytes.Buffer

	// dconf may print a warning, which is not part of a value.
	cmd := exec.Command(dconfPath(), args...)
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("dconf %s: %w: %s", args[0], err, bytes.TrimSpace(stderr.Bytes()))
	}

	return strings.TrimSpace(string(out)), nil
}

// Unavailable reports a machine without the dconf tool, such as a server.
func (Dconf) Unavailable() string {
	if dconfPath() == "" {
		return "the dconf tool is not in /usr/bin or /bin"
	}

	return ""
}

func (Dconf) Encode(value any) (string, error) { return EncodeDconf(value) }

func (Dconf) Same(want, have string) bool { return SameDconf(want, have) }

func (Dconf) Read(dir string, keys ...string) (map[string]string, error) {
	dump, err := dconf("dump", DconfPath(dir, ""))
	if err != nil {
		return nil, err
	}

	return FindDconf(dump, keys), nil
}

func (Dconf) Write(dir, key, fragment string) error {
	_, err := dconf("write", DconfPath(dir, key), fragment)

	return err
}

func (Dconf) Delete(dir, key string) error {
	_, err := dconf("reset", DconfPath(dir, key))

	return err
}

// Applied does nothing. dconf tells the programs that watch a key.
func (Dconf) Applied([]string) {}

// OS returns the settings mechanism of this OS.
func OS() (Store, string) { return Dconf{}, "dconf" }

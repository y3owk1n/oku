package sandbox

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// AppArmorProfile is where the profile that lets oku create user namespaces is.
const AppArmorProfile = "/etc/apparmor.d/oku"

const appArmorMark = "# Written by `oku setup --sandbox`."

// plainPath matches a path without the characters that AppArmor reads as a
// pattern or as the end of the path, such as * and quotes.
var plainPath = regexp.MustCompile(`^/[A-Za-z0-9/._+ -]*[A-Za-z0-9._+-]$`)

// AppArmorBlocks reports whether this host lets only programs with an AppArmor
// profile create user namespaces, as Ubuntu 23.10 and later do.
func AppArmorBlocks() bool {
	data, err := os.ReadFile("/proc/sys/kernel/apparmor_restrict_unprivileged_userns")

	return err == nil && strings.TrimSpace(string(data)) == "1"
}

// AppArmorText returns the profile for the oku binary at program. The profile
// lets that program create user namespaces and limits nothing.
func AppArmorText(program string) (string, error) {
	if !plainPath.MatchString(program) {
		return "", fmt.Errorf("an AppArmor profile cannot name %q, move oku to a path of letters, digits, spaces and ._+-", program)
	}

	return appArmorMark + `
abi <abi/4.0>,
include <tunables/global>

profile oku "` + program + `" flags=(unconfined) {
  userns,
}
`, nil
}

// HasAppArmorProfile reports whether AppArmorProfile is one that oku wrote.
func HasAppArmorProfile() bool {
	data, err := os.ReadFile(AppArmorProfile)

	return err == nil && strings.HasPrefix(string(data), appArmorMark)
}

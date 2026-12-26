package sandbox

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
)

const sandboxExec = "/usr/bin/sandbox-exec"

// unavailable tries a profile once. macOS refuses a sandbox inside another one,
// such as when a sandboxed app runs oku. It allows a profile that denies nothing
// there, so this one denies the network.
var unavailable = sync.OnceValue(func() string {
	out, err := exec.Command(sandboxExec, "-p", "(version 1)(allow default)(deny network*)", "/usr/bin/true").CombinedOutput()
	if err == nil {
		return ""
	}

	return strings.TrimSpace(fmt.Sprintf("%s does not start (%v %s", sandboxExec, err, out)) + ")"
})

func command(ctx context.Context, spec Spec) (*exec.Cmd, string) {
	if why := unavailable(); why != "" {
		return nil, why
	}

	self, err := os.Executable()
	if err != nil {
		return nil, "oku cannot find its own binary: " + err.Error()
	}

	self = resolve(self)
	spec.Readable = append(slices.Clone(spec.Readable), self)

	encoded, err := json.Marshal(initSpec{Argv: spec.Argv, Parent: os.Getpid(), MaxProcesses: maxProcesses()})
	if err != nil {
		return nil, err.Error()
	}

	cmd := exec.CommandContext(ctx, sandboxExec, "-p", profile(spec), self, InitCommand)
	cmd.Env = append(slices.Clone(spec.Env), specEnv+"="+string(encoded))
	// A build that kills the init process may leave a process that holds the
	// output open.
	cmd.WaitDelay = stopTime

	return cmd, ""
}

// services are the system services a build may use. They answer for user and
// group names, notifications and the log. Every other service runs outside the
// sandbox and could do there what the build may not. Spotlight searches the
// user's home, cfprefsd reads their preferences, and securityd reads their
// keychain. nsurlsessiond downloads files, also for a step without the network.
var services = []string{
	"com.apple.system.opendirectoryd.libinfo", "com.apple.system.opendirectoryd.membership",
	"com.apple.system.notification_center", "com.apple.logd",
}

// networkServices are the services that a step with the network may use as well.
// They check TLS certificates and answer for the proxy settings and DNS.
var networkServices = []string{
	"com.apple.trustd", "com.apple.trustd.agent",
	"com.apple.SystemConfiguration.configd", "com.apple.dnssd.service",
}

// profile writes the sandbox rules. The read rule is one deny that leaves out
// the readable paths, because newer macOS does not let a later allow override
// it. Reads of file names and sizes under Home stay allowed, because resolving
// a path to the store passes through Home. File contents and directory listings
// do not.
func profile(spec Spec) string {
	var b strings.Builder

	b.WriteString("(version 1)\n(allow default)\n")

	if !spec.Network {
		b.WriteString("(deny network*)\n")
	} else {
		// With the network the build still must not reach the user's agents, such as
		// ssh-agent under /private/var/run or Docker's socket in home. The rule
		// allows mDNSResponder, for DNS, and the sockets in the build's own
		// directories.
		b.WriteString(`(deny network-outbound (require-all (remote unix-socket)` +
			` (require-not (remote unix-socket (path-literal "/private/var/run/mDNSResponder")))`)

		for _, path := range spec.Writable {
			fmt.Fprintf(&b, " (require-not (remote unix-socket (subpath %q)))", path)
		}

		b.WriteString("))\n")
	}

	// A build may signal and debug its own processes only. It also cannot read the
	// arguments and environment of the user's processes, which may hold a token.
	// The kernel allows that read when either the process-info rule or the sysctl
	// rule allows it, so the profile needs both.
	b.WriteString(`(deny signal (require-not (target same-sandbox)))
(deny mach-priv-task-port (require-not (target same-sandbox)))
(deny process-info* (require-not (target same-sandbox)))
(deny sysctl-read (sysctl-name-prefix "kern.procargs"))
`)

	// A build that could ask LaunchServices, another app or launchd to start a
	// program would run that program outside the sandbox. launchd itself refuses
	// a new job from a sandboxed process. It still starts a job that is already
	// loaded, over the bootstrap port that no rule covers.
	b.WriteString(`(deny appleevent-send)
(deny process-exec (literal "/bin/launchctl"))
`)

	allowed := services
	if spec.Network {
		allowed = append(slices.Clone(services), networkServices...)
	}

	b.WriteString("(deny mach-lookup (require-all")

	for _, name := range allowed {
		fmt.Fprintf(&b, " (require-not (global-name %q))", name)
	}

	b.WriteString("))\n")

	// The build runs in a session without a terminal, and this also keeps it from
	// reading what the user types into one.
	b.WriteString(`(deny file-read-data (literal "/dev/tty") (regex #"^/dev/ttys[0-9]+$"))
`)

	keep := append(append([]string{}, spec.Readable...), spec.Writable...)

	if spec.Home != "" {
		denyRead(&b, spec.Home, keep)
	}

	// The user's temporary and cache directories are under /private/var/folders.
	denyRead(&b, "/private/var/folders", keep)

	b.WriteString("(deny file-write*)\n")

	for _, path := range spec.Writable {
		fmt.Fprintf(&b, "(allow file-write* (subpath %q))\n", path)
	}

	// With a link in place of the prefix or the source directory, the next command
	// could write where the link leads, and oku would follow it there.
	for _, path := range append(slices.Clone(spec.Writable), spec.Dir) {
		fmt.Fprintf(&b, "(deny file-write-unlink (literal %q))\n", path)
	}

	// Shells and compilers write to these devices.
	b.WriteString(
		`(allow file-write* (literal "/dev/null") (literal "/dev/dtracehelper") (subpath "/dev/fd"))` + "\n",
	)

	return b.String()
}

// denyRead denies reading file contents and listings under dir, except under
// the paths of keep.
func denyRead(b *strings.Builder, dir string, keep []string) {
	fmt.Fprintf(b, "(deny file-read-data (require-all (subpath %q)", dir)

	for _, path := range keep {
		fmt.Fprintf(b, " (require-not (subpath %q))", path)
	}

	b.WriteString("))\n")
}

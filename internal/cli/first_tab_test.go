package cli_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// tabbed adds a package with the programs tool and tl, whose one completion
// file is body and completes both. It returns the hook of shell in a file.
func tabbed(t *testing.T, m machine, shell, file, body string) string {
	t.Helper()

	ref := m.manifest(t, "tool", map[string]string{"tool": script, "tl": script, file: body},
		fmt.Sprintf("bin = [\"tool\", \"tl\"]\ncompletions = { %s = %q }", shell, file))
	if out, err := m.run(t, "", "add", ref); err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}

	// The hook evaluates what oku prints for its own completions, and PowerShell
	// takes no empty text.
	must(t, os.WriteFile(m.exe, []byte("#!/bin/sh\necho '#'\n"), 0o755))

	hook, err := m.run(t, "", "hook", shell)
	must(t, err)

	path := filepath.Join(t.TempDir(), "hook.ps1")
	must(t, os.WriteFile(path, []byte(hook), 0o644))

	return path
}

func TestB627BashRunsACompletionFileOnTheFirstTab(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}

	m := newMachine(t)
	hook := tabbed(t, m, "bash", "tool.bash", "echo loaded\n_tool() { COMPREPLY=(one); }\ncomplete -F _tool tool tl\n")

	// What bash does for a Tab after tl. bash 4 calls the new function itself
	// after a 124, and bash 3 does not.
	check := `echo ready
_oku_complete tl "" tl
status=$?
[ "${BASH_VERSINFO[0]}" -ge 4 ] && { [ $status = 124 ] || echo "status $status"; _tool; }
echo "reply ${COMPREPLY[*]}"
complete -p tl tool`

	out, err := exec.Command(bash, "--norc", "-c", "source "+hook+"\n"+check).CombinedOutput()
	if want := "ready\nloaded\nreply one\ncomplete -F _tool tl\ncomplete -F _tool tool\n"; err != nil || string(out) != want {
		t.Fatalf("want the file to run at the Tab:\n%s\ngot %v\n%s", want, err, out)
	}
}

func TestB627PowerShellRunsACompletionFileOnTheFirstTab(t *testing.T) {
	pwsh, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("no PowerShell")
	}

	m := newMachine(t)
	hook := tabbed(t, m, "pwsh", "_tool.ps1", `[Console]::WriteLine('loaded')
function __tool { 'one' }
Register-ArgumentCompleter -Native -CommandName 'tool', 'tl' -ScriptBlock { __tool }
`)

	// The second Tab finds the functions of the file too.
	check := "[Console]::WriteLine('ready'); foreach ($i in 1, 2) { " +
		"[Console]::WriteLine('reply ' + (TabExpansion2 'tl x' 4).CompletionMatches[0].CompletionText) }"

	out, err := exec.Command(pwsh, "-NoProfile", "-Command", ". '"+hook+"'; "+check).CombinedOutput()
	if want := "ready\nloaded\nreply one\nloaded\nreply one\n"; err != nil || strings.ReplaceAll(string(out), "\r", "") != want {
		t.Fatalf("want the file to run at the Tab:\n%s\ngot %v\n%s", want, err, out)
	}
}

// On Windows the store holds tool.exe and tool.shim for a program. For a program
// that starts through another one it holds only the .shim.
func TestB627TheHookNamesTheProgramsOfWindows(t *testing.T) {
	m := newMachine(t)

	ref := m.manifest(t, "tool", map[string]string{
		"tool.exe": script, "tool.shim": "path = x", "wrapped.shim": "path = x", "_all.ps1": "",
	}, `bin = ["tool.exe", "tool.shim", "wrapped.shim"]
completions = { pwsh = "_all.ps1" }`)
	if out, err := m.run(t, "", "add", ref); err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}

	out, err := m.run(t, "", "hook", "pwsh")
	must(t, err)

	var got []string

	for line := range strings.Lines(out) {
		if rest, ok := strings.CutPrefix(line, "_oku_register '"); ok {
			name, _, _ := strings.Cut(rest, "'")
			got = append(got, name)
		}
	}

	if strings.Join(got, " ") != "all tool wrapped" {
		t.Fatalf("the hook should complete all, tool and wrapped, got %q", got)
	}
}

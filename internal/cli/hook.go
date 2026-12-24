package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/profile"
	"github.com/y3owk1n/oku/internal/shellhook"
	"github.com/y3owk1n/oku/internal/shim"
	"github.com/y3owk1n/oku/internal/trust"
	"github.com/y3owk1n/oku/internal/ui"
)

// completionsOf returns the programs of prof whose packages ship completions
// for shell, sorted, with the files to load for each. A program without a file
// of its own name gets every file of its package, since one file may complete
// several programs. It is empty when oku cannot read prof, so the hook still
// sets PATH.
func completionsOf(prof *profile.Profile, shell string) []shellhook.Completion {
	switch shell {
	case "powershell":
		shell = "pwsh"
	case "bash", "pwsh":
	default:
		return nil
	}

	pkgs, err := prof.Packages()
	if err != nil {
		return nil
	}

	files := map[string][]string{}

	for _, pkg := range pkgs {
		var all []string

		own := map[string]string{}

		shipped, _ := os.ReadDir(filepath.Join(pkg.StorePath, "share", "completions", shell))
		for _, entry := range shipped {
			file := filepath.Join(prof.ShareDir(), "completions", shell, entry.Name())
			all = append(all, file)

			name := strings.TrimPrefix(strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())), "_")
			own[name] = file
			files[name] = []string{file}
		}

		if len(all) == 0 {
			continue
		}

		programs, _ := os.ReadDir(filepath.Join(pkg.StorePath, "bin"))
		for _, entry := range programs {
			// On Windows a program is a .exe, a .shim or both.
			name := strings.TrimSuffix(strings.TrimSuffix(entry.Name(), shim.Ext), ".exe")
			if own[name] == "" {
				files[name] = all
			}
		}
	}

	var out []shellhook.Completion
	for _, name := range slices.Sorted(maps.Keys(files)) {
		out = append(out, shellhook.Completion{Program: name, Files: files[name]})
	}

	return out
}

func newHookCmd(opts Options) *cobra.Command {
	oku := displayPath(opts.Executable)

	long := "Print the shell code that sets oku up in a shell.\n\n" +
		"Add one line to your shell's startup file. oku never edits that file.\n\n"
	for _, shell := range shellhook.Shells {
		long += "  " + shellhook.StartupFile(shell) + "\n    " + shellhook.Line(shell, oku) + "\n\n"
	}

	long += "That one line puts oku and the programs it installs on PATH, and applies a\n" +
		"project's environment while you are inside the project. It does nothing when\n" +
		"oku is not installed, so it is safe to leave behind."

	return &cobra.Command{
		Use:               "hook <bash|zsh|fish|pwsh>",
		Short:             "Print the shell code that sets oku up in a shell",
		Long:              long,
		Args:              exactArgs(1),
		ValidArgsFunction: completeShells,
		RunE: func(cmd *cobra.Command, args []string) error {
			e, err := loadEnv()
			if err != nil {
				return err
			}

			prof := e.globalProfile()

			// A shell that oku shell started keeps the packages it asked for first.
			dirs := append(filepath.SplitList(os.Getenv(shellPathVar)), prof.BinDir())
			oku := "oku"
			if opts.Executable != "" {
				dirs = append(dirs, filepath.Dir(opts.Executable))
				oku = opts.Executable
			}

			code, err := shellhook.Hook(
				args[0], dirs, filepath.Join(prof.ShareDir(), "completions"), completionsOf(prof, args[0]), oku,
			)
			if err != nil {
				return err
			}

			fmt.Fprint(cmd.OutOrStdout(), code)

			return nil
		},
	}
}

func newEnvCmd(opts Options) *cobra.Command {
	var (
		shell  string
		dotenv bool
	)

	cmd := &cobra.Command{
		Use:   "env",
		Short: "Print the environment changes for the current directory",
		Long: `Print the environment changes for the current directory.

This is what the shell hook evaluates before each prompt. It reads local files
only. It never uses the network and never runs anything from a manifest.

With --json or --dotenv, oku prints every variable the directory sets, for an
editor or a tool that reads an environment file. JSON gives an unset variable
as null, and a .env file leaves it out.`,
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			e, err := loadEnv()
			if err != nil {
				return err
			}

			dir := opts.WorkDir
			if dir == "" {
				if dir, err = os.Getwd(); err != nil {
					return err
				}
			}

			project := findProject(dir, e.Config)
			if wantJSON(cmd) && dotenv {
				return errors.New("--json and --dotenv print different formats, pick one")
			}

			if !wantJSON(cmd) && !dotenv {
				out, err := shellhook.Render(shell, e.hookChange(project))
				if err != nil {
					return err
				}

				fmt.Fprint(cmd.OutOrStdout(), out)

				return nil
			}

			final, _, _, problems := e.dirEnv(project, readHookState())
			for _, problem := range problems {
				printf(cmd.ErrOrStderr(), "oku: %s\n", problem)
			}

			if wantJSON(cmd) {
				return printJSON(cmd, final)
			}

			for _, name := range slices.Sorted(maps.Keys(final)) {
				if value := final[name]; value != nil {
					fmt.Fprintln(cmd.OutOrStdout(), name+"="+dotenvQuote(*value))
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&dotenv, "dotenv", false, "print the variables as a .env file")

	cmd.Flags().
		StringVar(&shell, "shell", "bash", "the shell to write for: "+strings.Join(shellhook.Shells, ", "))
	_ = cmd.RegisterFlagCompletionFunc("shell", completeShells)

	return cmd
}

// hookChange works out what the shell must change for project, which is empty
// outside a project. It undoes what the last run applied, using the state the
// hook keeps in the environment, and then applies what holds now. A variable
// the hook stops setting gets back the value it had before.
func (e env) hookChange(project string) shellhook.Change {
	state := readHookState()
	final, prepended, active, problems := e.dirEnv(project, state)

	if path := final["PATH"]; path != nil {
		first := sessionFirst(*path)
		final["PATH"] = &first
	}
	change := shellhook.Change{Set: map[string]string{}}
	saved := map[string]*string{}

	apply := func(name string, value *string) {
		current, isSet := os.LookupEnv(name)

		switch {
		case value == nil && isSet:
			change.Unset = append(change.Unset, name)
		case value != nil && (!isSet || current != *value) && name == "PATH":
			change.Path = *value
		case value != nil && (!isSet || current != *value):
			change.Set[name] = *value
		}
	}

	for name, value := range final {
		_, only := prepended[name]
		old, wasSaved := state.saved[name]
		_, isSet := os.LookupEnv(name)

		switch {
		case !only:
			saved[name] = orNil(state.base(name))
		// A list variable that was not set before the hook first put entries in
		// it is not set again once the hook takes them out.
		case wasSaved && old == nil, !wasSaved && state.added[name] == nil && !isSet:
			saved[name] = nil
		}

		apply(name, value)
	}

	// A variable the hook set before and does not now gets its old value back.
	for name := range state.saved {
		if _, still := final[name]; !still {
			apply(name, orNil(state.base(name)))
		}
	}

	for name := range state.added {
		if _, alsoSaved := state.saved[name]; alsoSaved {
			continue
		}

		if _, still := final[name]; !still {
			old, _ := state.base(name)
			apply(name, &old)
		}
	}

	for name, value := range map[string]any{shellhook.StateSaved: saved, shellhook.StateAdded: prepended} {
		encoded := ""
		if data, _ := json.Marshal(value); string(data) != "{}" && string(data) != "null" {
			encoded = string(data)
		}

		if name != shellhook.StateSaved || os.Getenv(shellhook.LocalMarker) != "1" {
			keepState(&change, name, encoded)

			continue
		}

		// The saved values may be secrets that a project unset, so the shell
		// keeps them where no program it starts sees them, and the prompt hook
		// passes them to this command alone. Programs see only the names.
		if _, exported := os.LookupEnv(name); exported {
			change.Unset = append(change.Unset, name)
		}

		if encoded != os.Getenv(shellhook.SavedPassed) {
			change.Saved = &encoded
		}

		names := ""
		if len(saved) > 0 {
			data, _ := json.Marshal(slices.Sorted(maps.Keys(saved)))
			names = string(data)
		}

		keepState(&change, shellhook.StateChanged, names)
	}

	if !active {
		project = ""
	}

	keepState(&change, shellhook.Project, project)

	// This run read the state of an older oku, so the old variables go.
	keepState(&change, shellhook.StatePath, "")
	keepState(&change, shellhook.StateKeys, "")

	// A hint is shown once, until the directory or the reason changes.
	hint := ""
	if len(problems) > 0 {
		hint = ui.Clean("oku: " + strings.Join(problems, "\noku: "))
	}

	if hint != os.Getenv(shellhook.StateHint) {
		keepState(&change, shellhook.StateHint, hint)
		change.Hint = hint
	}

	slices.Sort(change.Unset)

	return change
}

// dirEnv returns the value of each variable the hook sets in project, nil for
// one it unsets, with PATH in full, and the entries it only puts in front of a
// list variable. It also returns whether the project applies, and what keeps a
// part from applying, such as a project that is not allowed.
func (e env) dirEnv(
	project string, state hookState,
) (map[string]*string, map[string][]string, bool, []string) {
	active, why := false, ""
	if project != "" {
		e.Project = project
		active, why = e.projectActive()
	}

	want, problems := e.wantedEnv(project, active, false, state.base)
	if why != "" {
		problems = append([]string{why}, problems...)
	}

	final, prepended := want.finalValues(state.base)

	return final, prepended, active, problems
}

// shellPathVar holds the bin directories of the packages of an oku shell, which
// stay ahead of the profiles' in that shell.
const shellPathVar = "OKU_SHELL_PATH"

// sessionFirst moves the directories of shellPathVar to the front of path.
func sessionFirst(path string) string {
	first := filepath.SplitList(os.Getenv(shellPathVar))
	if len(first) == 0 {
		return path
	}

	rest := slices.DeleteFunc(filepath.SplitList(path), func(dir string) bool { return slices.Contains(first, dir) })

	return strings.Join(append(first, rest...), string(os.PathListSeparator))
}

// orNil returns a pointer to value, or nil when ok is false.
func orNil(value string, ok bool) *string {
	if !ok {
		return nil
	}

	return &value
}

// dotenvQuote quotes value for a .env file. Single quotes keep it as it is in
// every reader, and a value that holds one or a newline takes double quotes.
func dotenvQuote(value string) string {
	if !strings.ContainsAny(value, "'\n") {
		return "'" + value + "'"
	}

	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "$", `\$`).Replace(value) + `"`
}

// keepState sets the state variable name to value, or removes it when value is
// empty.
func keepState(change *shellhook.Change, name, value string) {
	current, isSet := os.LookupEnv(name)

	switch {
	case value == "" && isSet:
		change.Unset = append(change.Unset, name)
	case value != "" && current != value:
		change.Set[name] = value
	}
}

// projectActive reports whether the hook may apply the project in e. It may when
// the user allowed this exact oku.toml, with the .env files it loads that git
// tracks, and the profile matches oku.lock. The
// string says what to run otherwise.
func (e env) projectActive() (bool, string) {
	allowed, err := trust.ReadAllowed(e.data)
	if err != nil {
		return false, err.Error()
	}

	holds, err := e.allowHolds(allowed)
	if err != nil {
		return false, err.Error()
	}

	if !holds {
		return false, fmt.Sprintf(
			"%s is not allowed, run `oku allow` to use its programs here",
			e.ListPath(),
		)
	}

	if why := e.projectUnsynced(); why != "" {
		return false, why
	}

	return true, ""
}

// projectUnsynced says how the profile of the project in e differs from its
// oku.lock, and is empty when they match. A project that lists no packages has
// no lock and needs none.
func (e env) projectUnsynced() string {
	snapshot := e.profile().LockSnapshotOfCurrent()
	locked, err := os.ReadFile(e.LockPath())

	switch {
	case err == nil && bytes.Equal(locked, snapshot):
		return ""
	case snapshot != nil:
		return "this project's profile is behind its oku.lock, run `oku sync`"
	}

	if errors.Is(err, fs.ErrNotExist) {
		if l, err := list.Read(e.ListPath()); err == nil && len(l.Packages) == 0 && len(l.Include) == 0 {
			return ""
		}
	}

	return "this project's packages are not installed yet, run `oku sync`"
}

func newAllowCmd(opts Options) *cobra.Command {
	return &cobra.Command{
		Use:   "allow [dir]",
		Short: "Let the shell hook apply this project's environment",
		Long: `Let the shell hook apply this project's environment.

An allow belongs to the oku.toml as it is now, and to each .env file it loads
that git tracks, since a pull can change those. After one of them changes, the
hook stops and asks you to allow it again. A .env file that git does not track
is yours, and you change it without a new allow.`,
		Args: maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return setAllowed(cmd, opts, args, true)
		},
	}
}

func newDenyCmd(opts Options) *cobra.Command {
	return &cobra.Command{
		Use:   "deny [dir]",
		Short: "Stop the shell hook from applying this project's environment",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return setAllowed(cmd, opts, args, false)
		},
	}
}

func setAllowed(cmd *cobra.Command, opts Options, args []string, allow bool) error {
	e, err := loadEnv()
	if err != nil {
		return err
	}

	dir := opts.WorkDir
	if len(args) == 1 {
		dir = args[0]
	}

	if dir == "" {
		if dir, err = os.Getwd(); err != nil {
			return err
		}
	}

	if dir, err = filepath.Abs(dir); err != nil {
		return err
	}

	e.Project = findProject(dir, e.Config)
	if e.Project == "" {
		return fmt.Errorf("no oku.toml in %s or above it", dir)
	}

	allowed, err := trust.ReadAllowed(e.data)
	if err != nil {
		return err
	}

	if !allow {
		if err := allowed.Set(e.Project, nil); err != nil {
			return err
		}

		removed(cmd.OutOrStdout(), "denied %s", e.Project)

		return nil
	}

	record, tracked, err := e.newAllow()
	if err != nil {
		return err
	}

	if err := allowed.Set(e.Project, record); err != nil {
		return err
	}

	finished(cmd.OutOrStdout(), "allowed %s", e.Project)

	found, err := e.untrusted()
	if err != nil {
		return err
	}

	if found != nil {
		if err := e.recordTrust(cmd, found); err != nil {
			return err
		}
	}

	for _, path := range tracked {
		printf(cmd.OutOrStdout(), "  git tracks %s, so a change to it needs a new allow\n", path)
	}

	for _, u := range record.Untracked {
		printf(cmd.OutOrStdout(), "  git does not track %s, so it is yours to change\n", u.Path)
	}

	return nil
}

// displayPath writes a path under the home directory with $HOME, which every
// shell oku supports expands, so the line also works in a shared dotfiles repo.
func displayPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}

	if rel, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
		return "$HOME" + string(filepath.Separator) + rel
	}

	return path
}

// setupHint says which line to add to which file, for the user's shell. It is
// empty when oku does not know the shell. Where Group Policy keeps PowerShell
// from loading a profile, it gives the command that puts oku and the global
// profile's programs on the user's PATH instead.
func setupHint(opts Options, e env) string {
	shell := filepath.Base(os.Getenv("SHELL"))
	if runtime.GOOS == "windows" {
		if policy := blockingScriptPolicy(); policy != "" {
			dirs := []string{e.globalProfile().BinDir()}
			if opts.Executable != "" {
				dirs = append(dirs, filepath.Dir(opts.Executable))
			}

			return "paste this command, which puts oku and its programs on your user PATH, " +
				"then open a new terminal:\n  " + shellhook.UserPathLine(dirs)
		}

		shell = "pwsh"
	}

	if !slices.Contains(shellhook.Shells, shell) {
		return ""
	}

	return fmt.Sprintf(
		"add this line to %s, then open a new terminal:\n  %s",
		shellhook.StartupFile(shell), shellhook.Line(shell, displayPath(opts.Executable)),
	)
}

// hookLines returns the lines in the user's shell startup files that load the
// oku hook, as "file: line".
func hookLines() []string {
	var found []string

	for _, file := range startupFiles() {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		for _, line := range strings.Split(string(data), "\n") {
			if shellhook.IsHookLine(line) {
				found = append(found, file+": "+strings.TrimSpace(line))
			}
		}
	}

	return found
}

// startupFiles names the files a shell reads at startup, where the hook line
// can sit. Every shell but PowerShell has one file per user. PowerShell has one
// profile per scope and host: profile.ps1 for every host, and
// Microsoft.<host>_profile.ps1 for a single host. Each PowerShell edition keeps
// them in a directory of its own.
func startupFiles() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	var files []string

	for _, name := range []string{
		".bashrc", ".bash_profile", ".profile", ".zshrc", ".zprofile", ".config/fish/config.fish",
	} {
		files = append(files, filepath.Join(home, filepath.FromSlash(name)))
	}

	dirs := []string{filepath.Join(home, ".config", "powershell")}
	for _, documents := range documentsDirs(home) {
		dirs = append(
			dirs,
			filepath.Join(documents, "PowerShell"),
			filepath.Join(documents, "WindowsPowerShell"),
		)
	}

	for _, dir := range dirs {
		for _, pattern := range []string{"profile.ps1", "Microsoft.*_profile.ps1"} {
			matches, _ := filepath.Glob(filepath.Join(dir, pattern))
			files = append(files, matches...)
		}
	}

	return files
}

// documentsDirs returns the Documents directories a PowerShell profile can sit
// under: the one in the home directory, and the one Windows records, which
// OneDrive's Known Folder Move redirects to OneDrive\Documents.
func documentsDirs(home string) []string {
	dirs := []string{filepath.Join(home, "Documents")}

	if known := knownDocumentsDir(); known != "" && !strings.EqualFold(known, dirs[0]) {
		dirs = append(dirs, known)
	}

	return dirs
}

// Package cli holds the cobra commands.
package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/y3owk1n/oku/internal/dirs"
	"github.com/y3owk1n/oku/internal/expose"
	"github.com/y3owk1n/oku/internal/forge"
	"github.com/y3owk1n/oku/internal/install"
	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/osv"
	"github.com/y3owk1n/oku/internal/profile"
	"github.com/y3owk1n/oku/internal/resolve"
	"github.com/y3owk1n/oku/internal/sandbox"
	"github.com/y3owk1n/oku/internal/service"
	"github.com/y3owk1n/oku/internal/settings"
	"github.com/y3owk1n/oku/internal/sigstore"
	"github.com/y3owk1n/oku/internal/source"
	"github.com/y3owk1n/oku/internal/status"
	"github.com/y3owk1n/oku/internal/store"
	"github.com/y3owk1n/oku/internal/ui"
)

// Options are the values main and the tests pass to the command tree.
type Options struct {
	install.Options

	Version string
	// Executable is the path of the running binary, which "self uninstall"
	// deletes.
	Executable string
	// WorkDir is where oku looks for a project list. Empty means the working
	// directory. Tests set it.
	WorkDir string
	// Services replaces the OS's service manager. Tests set it, because a real
	// one changes the user's login session.
	Services service.Manager
	// Sleep replaces time.Sleep where a command waits, such as the check after
	// "service start". Tests set it to a no-op.
	Sleep func(time.Duration)
	// ReleaseRepo and ReleaseKey replace the GitHub repo that "oku self update"
	// reads and the minisign key it trusts. Tests set them.
	ReleaseRepo string
	ReleaseKey  string
	// Settings replaces the OS's store of per-user settings. Tests set it, because
	// the real one changes the preferences of whoever runs the tests.
	Settings settings.Store
	// SystemRoot replaces the shared store root that "oku setup --system" creates.
	SystemRoot string
	// SystemDirs replaces the directories for apps and fonts in system scope.
	SystemDirs *expose.Dirs
	// ActiveExtensions replaces the list of macOS system extensions that are on.
	// Tests set it.
	ActiveExtensions func() ([]string, error)
	// Elevate replaces how oku runs a command with administrator rights. Tests
	// set it.
	Elevate func(ctx context.Context, argv []string) error
	// Interactive overrides the check for a terminal on stdin. Tests set it.
	Interactive *bool
	// UnknownReleaseAge replaces the default of [lock] unknown_release_age. Tests
	// set it to allow, since their fake registries give no release times.
	UnknownReleaseAge string
	// Sigstore replaces the Sigstore public instance that checks bundles. Tests
	// set one that trusts their own CA.
	Sigstore *sigstore.Verifier
}

// NewRootCmd builds the oku command tree.
func NewRootCmd(opts Options) *cobra.Command {
	root := &cobra.Command{
		Use:           "oku",
		Short:         "Set up your machine from one file: tools, dotfiles, secrets and settings",
		Version:       opts.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkJSON(cmd); err != nil {
				return err
			}

			diff, _ := cmd.Flags().GetBool(diffFlag)
			if dryRun, _ := cmd.Flags().GetBool(dryRunFlag); diff && !dryRun {
				return fmt.Errorf("--%s goes with --%s", diffFlag, dryRunFlag)
			}

			ctx := status.With(cmd.Context(), status.New(cmd.ErrOrStderr()))
			cmd.SetContext(store.WithChecksums(resolve.WithMemo(forge.WithAnswers(ctx))))

			return nil
		},
	}

	root.PersistentFlags().BoolP(
		globalFlag, "g", false, "use the global list even inside a project",
	)
	root.PersistentFlags().Bool(
		jsonFlag, false, "print data as JSON, on the commands that print data",
	)
	// cobra gives --version the shorthand -v, which every command that installs
	// uses for --verbose, so "oku -v sync" printed the version and synced nothing.
	// The root knows -v as a flag of its own, so "oku -v sync" is "oku sync -v",
	// and "oku -v" alone still prints the version.
	root.Flags().Bool("version", false, "print the version of oku")
	root.Flags().BoolP("verbose", "v", false, "")
	_ = root.Flags().MarkHidden("verbose")
	root.RunE = func(cmd *cobra.Command, _ []string) error {
		if verbose, _ := cmd.Flags().GetBool("verbose"); verbose {
			fmt.Fprintf(cmd.OutOrStdout(), "oku version %s\n", opts.Version)

			return nil
		}

		return cmd.Help()
	}

	// An unknown flag points at the help of the command.
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("%w\nsee `%s --help`", err, cmd.CommandPath())
	})

	root.AddCommand(
		newAddCmd(opts),
		newRemoveCmd(opts),
		newSyncCmd(opts),
		newUpdateCmd(opts),
		newOutdatedCmd(opts),
		newGenerationsCmd(opts),
		newDiffCmd(opts),
		newRollbackCmd(opts),
		newGCCmd(),
		newDuCmd(),
		newServiceCmd(opts),
		newHookCmd(opts),
		newEnvCmd(opts),
		newAllowCmd(opts),
		newDenyCmd(opts),
		newManifestCmd(opts),
		newSourceCmd(),
		newSearchCmd(opts),
		newListCmd(opts),
		newWhyCmd(opts),
		newWhichCmd(opts),
		newInfoCmd(opts),
		newCacheCmd(),
		newKeyCmd(),
		newShellCmd(opts),
		newRunCmd(opts),
		newExecCmd(opts),
		newDoctorCmd(opts),
		newVerifyCmd(opts),
		newSetupCmd(opts),
		newSystemApplyCmd(opts),
		newSelfCmd(opts),
	)

	root.AddCommand(platformCommands()...)
	groupCommands(root)
	// cobra adds its completion command at the first run, after the walk below,
	// so oku adds it here. PowerShell is "pwsh" everywhere else in oku.
	root.InitDefaultCompletionCmd()

	if pwsh, _, err := root.Find([]string{"completion", "powershell"}); err == nil {
		pwsh.Aliases = append(pwsh.Aliases, "pwsh")
	}

	refuseUnknownSubcommands(root)

	for _, path := range exclusive {
		if c, _, err := root.Find(path); err == nil && c != root {
			oneAtATime(c)
		}
	}

	// The sandbox runs oku again inside itself, to run the build command from there.
	// With "check" it only reports whether this host can sandbox.
	root.AddCommand(&cobra.Command{
		Use:    sandbox.InitCommand,
		Hidden: true,
		Args:   cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return sandbox.Init()
			}

			if ok, why := sandbox.Available(); !ok {
				return errors.New(why)
			}

			return nil
		},
	})

	return root
}

// refuseUnknownSubcommands makes each command that only groups others, such
// as cache, refuse a subcommand it does not have, as the root does. Cobra
// would print the group's help and exit 0.
func refuseUnknownSubcommands(cmd *cobra.Command) {
	for _, c := range cmd.Commands() {
		if c.HasSubCommands() && !c.Runnable() {
			c.Args = func(c *cobra.Command, args []string) error {
				if len(args) > 0 {
					return fmt.Errorf("unknown command %q for %q", args[0], c.CommandPath())
				}

				return nil
			}
			c.RunE = func(c *cobra.Command, _ []string) error { return c.Help() }
		}

		refuseUnknownSubcommands(c)
	}
}

const globalFlag = "global"

// projectShown is the annotation a command gets once it printed its project.
const projectShown = "oku-project-shown"

// groupCommands sorts the help into sections, so that a reader finds the
// command for a job without reading all of them. Colour and headings come from
// the Style of the writer the help goes to.
func groupCommands(root *cobra.Command) {
	groups := []struct {
		title    string
		commands []string
	}{
		// The groups and their order follow docs/reference/commands.md.
		{
			"Packages",
			[]string{"add", "remove", "update", "outdated", "list", "info", "why", "which", "shell", "run"},
		},
		{"The machine", []string{"sync", "service", "setup"}},
		{"History", []string{"generations", "diff", "rollback", "gc", "du"}},
		{"Projects", []string{"allow", "deny", "hook", "env", "exec"}},
		{"Manifests", []string{"manifest"}},
		{"Sources, caches and keys", []string{"source", "search", "cache", "key"}},
		{"Self and diagnostics", []string{"doctor", "verify", "self", "completion", "help"}},
	}

	groupOf := map[string]string{}

	for _, g := range groups {
		root.AddGroup(&cobra.Group{ID: g.title, Title: g.title})

		for _, name := range g.commands {
			groupOf[name] = g.title
		}
	}

	for _, c := range root.Commands() {
		c.GroupID = groupOf[c.Name()]
	}

	root.SetHelpCommandGroupID(groupOf["help"])
	root.SetCompletionCommandGroupID(groupOf["completion"])

	style := func() ui.Style { return ui.For(root.OutOrStdout()) }

	cobra.AddTemplateFunc("heading", func(text string) string {
		s := style()
		if s.On() {
			return s.Heading(text)
		}

		return text + ":"
	})
	cobra.AddTemplateFunc("dim", func(text string) string { return style().Dim(text) })
	cobra.AddTemplateFunc("name", func(text string) string { return style().Accent(text) })
	cobra.AddTemplateFunc("flags", func(flags *pflag.FlagSet) string {
		return flagUsages(style(), flags)
	})
	cobra.AddTemplateFunc("fit", func(text string) string { return fit(style(), text) })

	// The commands stay in the order AddCommand gave them, which puts the daily
	// ones first in each section.
	cobra.EnableCommandSorting = false

	root.SetUsageTemplate(usageTemplate)
	root.SetHelpTemplate(helpTemplate)
}

// flagUsages lists the flags of a help page. A pipe, and a terminal wide
// enough, get pflag's list. A narrower terminal gets each description wrapped
// beside its flag, or under it when two columns do not fit.
func flagUsages(s ui.Style, flags *pflag.FlagSet) string {
	usages := flags.FlagUsages()
	if s.Width() <= 0 || !slices.ContainsFunc(strings.Split(usages, "\n"), func(line string) bool {
		return len([]rune(line)) > s.Width()
	}) {
		return usages
	}

	type entry struct{ name, usage string }

	var (
		entries []entry
		width   int
	)

	flags.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}

		name := "      --" + f.Name
		if f.Shorthand != "" && f.ShorthandDeprecated == "" {
			name = "  -" + f.Shorthand + ", --" + f.Name
		}

		kind, usage := pflag.UnquoteUsage(f)
		if kind != "" {
			name += " " + kind
		}

		if !slices.Contains([]string{"", "false", "0", "[]"}, f.DefValue) {
			usage += " (default " + f.DefValue + ")"
		}

		entries = append(entries, entry{name, usage})
		width = max(width, len(name))
	})

	// A description narrower than this reads better under its flag.
	const minUsage = 24

	var b strings.Builder

	for _, e := range entries {
		if width+gapColumns+minUsage <= s.Width() {
			pad := strings.Repeat(" ", width+gapColumns)
			fmt.Fprintf(&b, "%-*s%s\n", width+gapColumns, e.name,
				strings.TrimPrefix(s.Wrap(pad+e.usage, width+gapColumns), pad))

			continue
		}

		fmt.Fprintf(&b, "%s\n%s\n", e.name, s.Wrap(strings.Repeat(" ", usageIndent)+e.usage, usageIndent))
	}

	return b.String()
}

const (
	// gapColumns is the space between a flag and its description.
	gapColumns = 3
	// usageIndent is where a description under its flag starts.
	usageIndent = 10
)

// helpWidth is the width the long help is written at.
const helpWidth = 80

// fit reflows the long help of a command for a terminal narrower than the
// width it is written at. A paragraph joins into one line and wraps again. An
// indented line, such as an example, and a list item keep their own line.
func fit(s ui.Style, text string) string {
	if s.Width() <= 0 || s.Width() >= helpWidth {
		return text
	}

	paragraphs := strings.Split(text, "\n\n")

	for i, p := range paragraphs {
		var lines []string

		for _, line := range strings.Split(p, "\n") {
			if n := len(lines); n > 0 && !ownLine(line) && !strings.HasPrefix(lines[n-1], " ") {
				lines[n-1] += " " + line

				continue
			}

			lines = append(lines, line)
		}

		paragraphs[i] = s.Wrap(strings.Join(lines, "\n"), 0)
	}

	return strings.Join(paragraphs, "\n\n")
}

// ownLine reports whether a line of help stays on a line of its own: an
// indented one, or an item of a list.
func ownLine(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "- ")
}

// helpTemplate is cobra's default, with the long help fitted to the terminal.
const helpTemplate = `{{with (or .Long .Short)}}{{fit . | trimTrailingWhitespaces}}

{{end}}{{if or .Runnable .HasSubCommands}}{{.UsageString}}{{end}}`

// usageTemplate is cobra's default with styled headings, coloured command
// names and grouped commands.
const usageTemplate = `{{heading "Usage"}}{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

{{heading "Aliases"}}
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

{{heading "Examples"}}
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

{{heading "Commands"}}{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{name (rpad .Name .NamePadding)}} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{heading $group.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{name (rpad .Name .NamePadding)}} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

{{heading "Other"}}{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{name (rpad .Name .NamePadding)}} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

{{heading "Flags"}}
{{flags .LocalFlags | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

{{heading "Global flags"}}
{{flags .InheritedFlags | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

{{heading "Additional help topics"}}{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

{{dim (printf "Use \"%s [command] --help\" for more information about a command." .CommandPath)}}{{end}}
`

// env is what a command works with. The installer has the list in use and where
// oku keeps its files, apart from the data directory.
type env struct {
	install.Installer

	data string
}

func loadEnv() (env, error) {
	var (
		e   env
		err error
	)

	if e.Config, err = dirs.Config(); err != nil {
		return e, err
	}

	if e.data, err = dirs.Data(); err != nil {
		return e, err
	}

	if e.Cache, err = dirs.Cache(); err != nil {
		return e, err
	}

	config, err := source.Read(filepath.Join(e.Config, source.FileName))
	if err != nil {
		return e, err
	}

	e.Net = config.Policy()
	e.Transport = e.Net.Transport(http.DefaultTransport.(*http.Transport).Clone())
	e.StoreTransport = store.Transport(e.Net)
	e.ForgeHosts = config.Forge.Hosts
	e.Hosts.Net = e.Net
	e.Hosts.HTTP = &http.Client{Transport: e.Transport, CheckRedirect: forge.CheckRedirect}
	e.Sigstore = sigstore.Public(filepath.Join(e.Cache, "sigstore"), e.Hosts.HTTP)
	e.OSVClient = osv.Client{Base: osv.API, HTTP: e.Hosts.HTTP}

	e.Root = e.data
	if config.StoreRoot != "" {
		e.Root = config.StoreRoot
	}

	return e, nil
}

// scopedEnv is loadEnv for commands that act on a list. Inside a directory tree
// with an oku.toml they act on that project, unless --global is set.
func scopedEnv(cmd *cobra.Command, opts Options) (env, error) {
	e, err := quietScopedEnv(cmd, opts)
	if err != nil {
		return e, err
	}

	// A command can load its env more than once, and says which project once.
	if e.Project != "" && cmd.Annotations[projectShown] == "" {
		if cmd.Annotations == nil {
			cmd.Annotations = map[string]string{}
		}

		cmd.Annotations[projectShown] = "yes"
		s := ui.For(cmd.ErrOrStderr())
		fmt.Fprintln(cmd.ErrOrStderr(), s.Dim("project "+s.Home(ui.Clean(e.Project))))
	}

	return e, nil
}

// quietScopedEnv is scopedEnv without the line that names the project, for a
// shell completion, which prints only candidates.
func quietScopedEnv(cmd *cobra.Command, opts Options) (env, error) {
	e, err := loadEnv()
	if err != nil {
		return e, err
	}

	e.useServices(opts)

	if global, _ := cmd.Flags().GetBool(globalFlag); global {
		return e, nil
	}

	dir := opts.WorkDir
	if dir == "" {
		if dir, err = os.Getwd(); err != nil {
			return e, err
		}
	}

	e.Project = findProject(dir, e.Config)

	return e, nil
}

// useServices points e at the forges, Sigstore and OSV that opts gives.
func (e *env) useServices(opts Options) {
	e.Hosts.GitHubAPI, e.Hosts.GitHubRaw, e.Hosts.GitHubWeb = opts.GitHubAPI, opts.GitHubRaw, opts.GitHubWeb
	if opts.Sigstore != nil {
		e.Sigstore = opts.Sigstore
	}

	e.StallAfter = opts.StallAfter

	if opts.OSVAPI != "" {
		e.OSVClient.Base = opts.OSVAPI
	}
}

// findProject returns the nearest directory at or above dir that holds an
// oku.toml. The config directory holds the global list and is not a project.
func findProject(dir, config string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, list.FileName)); err == nil && dir != config {
			return dir
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}

		dir = parent
	}
}

// profile returns the profile of the list in use. A project profile is named
// after a hash of its directory, so moving a project gives it a new profile.
func (e env) profile() *profile.Profile {
	if e.Project == "" {
		return e.globalProfile()
	}

	return profile.OpenProject(e.data, projectProfile(e.Project), e.Project)
}

// projectProfile is the name of the profile of the project in dir.
func projectProfile(dir string) string {
	sum := sha256.Sum256([]byte(dir))

	return "project-" + hex.EncodeToString(sum[:])[:12]
}

// stores returns every store that can hold packages. After "oku setup
// --system", older generations still point into the store in the data directory.
func (e env) stores() []*store.Store {
	if e.Root == e.data {
		return []*store.Store{e.Store()}
	}

	return []*store.Store{e.Store(), store.New(e.data, e.Cache, e.Net, e.StoreTransport)}
}

func (e env) globalProfile() *profile.Profile {
	return profile.Open(e.data, "global")
}

# Agent guide

For any AI agent that works on this repo. `CLAUDE.md` is a symlink to this
file, so edit this one. Personal notes go in `AGENTS.local.md` or
`CLAUDE.local.md`, which git ignores.

oku is a Go CLI that sets up a machine from one `oku.toml`: packages, dotfiles,
secrets and OS settings, on Linux, macOS and Windows. `oku.lock` pins every
download, and `oku rollback` reverts a change.

## Product rules

Check a feature against these before you design it. The reasons are in
`prd/product.md` and `prd/decisions.md`.

- **No registry and no default source.** oku reads the refs that the user
  writes.
- **A ref names one source.** `github:` reads GitHub and `aqua:` reads the aqua
  registry. When a source fails, the error may suggest another ref, and the
  user picks it.
- **oku translates recipes.** It reads a Homebrew, Scoop, winget or aqua recipe
  once and writes its own manifest from it. Downloads and versions then come
  from the vendor. oku never runs those tools.
- **oku unpacks installers.** It never runs an installer or a package's
  scripts.
- **A change finishes or reverts.** Check what you can before the first step. When
  a later step fails, undo the ones before it.
- **The lock sets the platforms.** Work for a platform other than the host
  happens only when `[lock] platforms` names it. `manifest init` is the
  exception, since a published manifest serves every platform.

## Where to look

| Question | File |
|---|---|
| The steps of a change, what each package does, file formats | `prd/architecture.md` |
| What a word means | `prd/glossary.md` |
| What oku promises, one line per behaviour | `prd/behaviours.md` |
| Why oku works this way | `prd/decisions.md` |
| Every command, key and path a user sees | `docs/reference/` |
| Builds, tests, live test beds, releases | `CONTRIBUTING.md` |

`prd/behaviours.md` and `prd/decisions.md` are too long to read whole. Search
them by topic or by number:

```sh
grep -n -i -A3 'rollback' prd/behaviours.md
grep -n '^## D' prd/decisions.md          # every decision, one line each
grep -rn 'TestB195' internal              # the tests of behaviour B195
```

## Commands

`oku sync && oku allow` installs the pinned tools. Then:

```sh
just build                                # bin/oku
just test                                 # every package
go test -run TestB195 ./internal/cli      # the tests of one behaviour
just lint
just fmt
```

`just lint` checks only the files of your OS. After an edit to a `_windows.go`,
`_linux.go` or `_darwin.go` file, run `GOOS=<os> golangci-lint run` too.

## Run oku without touching a real setup

This repo has its own `oku.toml` and `oku.lock`, and your account may have a
real list. So run a built oku from a scratch directory, with its directories
there too:

```sh
bin=$PWD/bin/oku
scratch=$(mktemp -d) && cd "$scratch"
export XDG_CONFIG_HOME=$scratch/config XDG_DATA_HOME=$scratch/data XDG_CACHE_HOME=$scratch/cache
"$bin" add github:sharkdp/fd
```

These variables do not move everything. Apps, fonts, services, `[files]`
targets and OS settings still go to the real account. Test those through the
fakes in `internal/cli`, or in a container as `CONTRIBUTING.md` shows.

Afterwards run `chmod -R u+w` on the scratch directory, since the store is
read-only, and delete it. Then check that `git status` shows no change to
`oku.toml` or `oku.lock`.

## Code rules

- **Tests go through the CLI.** `newMachine` in `internal/cli/cli_test.go` makes
  a throwaway machine with fake services. Set the fields of `cli.Options` to
  replace the network or the OS. Add a fake there when you reach a new part of
  the OS.
- **A test is named after its behaviour**, as in
  `TestB195RemoveTakesSeveralNamesInOneGeneration`. Before you take a
  new B or D number, fetch `origin/main` and check that the number is free.
- **stdout holds only the result.** Notes, progress and questions go to stderr.
  Output goes through `internal/ui`, which leaves it plain in a pipe.
- **An error names the thing that failed.** The lines after it say what to do.
- **Git that reaches a remote goes through `internal/gitcmd`.** It never waits
  for a password.
- **HTTP goes through the transport of the command's `env`.** It applies
  `[network]` of `config.toml`.
- **An answer from a registry or a recipe goes through `internal/shape`** before
  oku uses it. A source that changed its format then gives an error.
- **Temporary directories come from `internal/tempdir`.** `oku gc` then finds
  the ones that a killed oku left.

## What a change includes

One pull request holds all of these that apply:

- The code and its tests.
- A line in `prd/behaviours.md` for a new promise, and an entry in
  `prd/decisions.md` for a choice that a reader could question.
- The docs a user reads: the page in `docs/reference/`, the guide in
  `docs/guides/`, and `docs/troubleshooting.md` for a new error that stops a
  user. Describe what oku does. Notes on tests go in `CONTRIBUTING.md`.
- For a new key of `oku.toml` or a manifest, its entry in `schema/` and a TOML
  example in the docs. The schema test reads those examples, so it misses a key
  that has none.

The repo squash-merges, and the title of the pull request becomes the commit and
the line in the changelog. Write it as a conventional commit that says what
changes for a user, such as
`fix(store): refuse a 7z archive that claims too many files`. Leave
out `!` and `BREAKING CHANGE`, because the maintainer picks the version.

## Skills

`.agents/skills/` holds the skills, and `.claude/skills` is a symlink to it.

- `oku-create-pr` and `oku-add-config-key` are for work on this repo.
- `oku-ask`, `oku-setup-config`, `oku-write-manifest` and `oku-troubleshoot` are
  for users of oku, who have the binary and no checkout. The skills come from
  `main` and the binary is often the last release, so point to `--help` and to the
  docs of the installed version. Update them when a command, flag or key they name
  changes.

## Edit this file

Every agent session loads it. Add only a rule that the code does not show and
that applies to most changes.

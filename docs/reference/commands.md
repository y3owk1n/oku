# Commands

Every oku command, its flags, what it prints and how it exits. For the tasks
behind the commands, see the [guides](../README.md).

| Group | Commands |
|---|---|
| [Packages](#packages) | [`add`](#oku-add), [`remove`](#oku-remove), [`update`](#oku-update), [`outdated`](#oku-outdated), [`list`](#oku-list), [`info`](#oku-info), [`why`](#oku-why), [`which`](#oku-which), [`shell`](#oku-shell), [`run`](#oku-run) |
| [The machine](#the-machine) | [`sync`](#oku-sync), [`service`](#oku-service), [`setup`](#oku-setup) |
| [History](#history) | [`generations`](#oku-generations), [`diff`](#oku-diff), [`rollback`](#oku-rollback), [`gc`](#oku-gc), [`du`](#oku-du) |
| [Projects](#projects) | [`allow`, `deny`](#oku-allow-oku-deny), [`hook`](#oku-hook), [`env`](#oku-env), [`exec`](#oku-exec) |
| [Manifests](#manifests) | [`manifest init`](#oku-manifest-init), [`lint`](#oku-manifest-lint), [`test`](#oku-manifest-test), [`bump`](#oku-manifest-bump), [`hash`](#oku-manifest-hash) |
| [Sources, caches and keys](#sources-caches-and-keys) | [`source`](#oku-source), [`search`](#oku-search), [`cache`](#oku-cache), [`key`](#oku-key) |
| [Self and diagnostics](#self-and-diagnostics) | [`doctor`](#oku-doctor), [`verify`](#oku-verify), [`self update`](#oku-self-update), [`self man`](#oku-self-man), [`self uninstall`](#oku-self-uninstall), [`--version`, `--help`, `completion`](#oku---version-oku---help-oku-completion) |
| Reading the output | [Global flags](#global-flags), [Exit codes](#exit-codes), [JSON output](#json-output), [Error messages](#error-messages), [Output](#output) |

## Global flags

These work on every command.

| Flag | Effect |
|---|---|
| `--global`, `-g` | Uses the global list even inside a [project](../how-oku-works.md#project). |
| `--json` | Prints data as JSON on stdout, on the commands that print data. Other commands refuse it. See [JSON output](#json-output). |
| `--help`, `-h` | Prints the help of the command. |

Inside a directory tree that has an `oku.toml`, the commands that read or
change a list act on that project and print `project <dir>` on stderr, once
per command. These are `add`, `remove`, `list`, `sync`, `update`, `outdated`,
`info`, `why`, `which`, `exec`, `verify`, `generations`, `diff` and `rollback`. `gc`, `source`, `search`,
`manifest` and `self` use no list. See [Projects](../guides/projects.md).

## Exit codes

| Code | When |
|---|---|
| `0` | The command succeeded. |
| `1` | The command failed. oku prints `oku: <reason>` on stderr, and the lines after it say what to do when there is something to do. |
| `2` | With `--exit-code`, there is something to do: `outdated` found a version that `oku update` would take, `self update --check` found a newer release, or a dry run of `sync` or `update` would change the machine or `oku.lock`. The output is the same as without the flag. A failure still exits with `1`. |
| the command's code | `oku exec`, `oku run` and `oku shell -- <command>` exit with the code of the program they ran, and add no message. |

`oku doctor`, `oku verify` and `oku manifest lint` exit with `1` when they
find a problem.
`--json` does not change an exit code. A command that gets the wrong number of
arguments says whether one is missing or there are too many, prints its usage
line and exits with `1`. A command that groups others, such as `oku cache`,
lists its commands when run alone. Given a subcommand it does not have, it
exits with `1`, as in `oku: unknown command "bogus" for "oku cache"`.

`add`, `remove`, `sync`, `update` and `rollback` change the machine all the way
or not at all. See [the transaction model](paths.md#how-a-change-applies).

## Packages

### oku add

```
oku add <ref>[@version]... [flags]
```

Alias: `install`.

Installs the package that a [ref](refs.md) points at, and writes it to
`oku.toml` and `oku.lock`.

| Flag | Effect |
|---|---|
| `--system` | Puts the package's apps, fonts and services in [system scope](../how-oku-works.md#system-scope), and writes `system = true` to `oku.toml`. oku lists the files, asks unless you pass `--yes`, and uses `sudo`. |
| `--service` | Runs the package's services now and at every login, and writes `service = true` to `oku.toml`. |
| `--from-source` | Builds from source even when a prebuilt download fits. oku writes `from_source = true` to `oku.toml`, so `oku sync` and `oku update` build too. |
| `--asset <glob>` | For a repo with no manifest, the release asset to use. A glob that names one asset takes it for this machine. One that names more takes the best of them on every platform. Other platforms take the asset of the same program. |
| `--bin <name>` | For a repo with no manifest, or a URL of the download itself, the file name of a program inside it. Give it once per program. oku records `--asset` and `--bin` in `oku.toml` and `oku.lock`, and `oku update` infers the next version with them. |
| `--yes`, `-y` | Approves the manifest's build commands, the command that generates an artifact's completions, and the variables its `[env]` sets, without asking. See [approvals](security.md#approve-build-commands). In a project it also trusts the [sources](security.md#trusted-sources) of the project's other entries. |
| `--accept-key` | Accepts a manifest whose `signing_key` or `signer_workflow` differs from the one in `oku.lock`. See [signing keys](security.md#signing-keys-of-a-manifest) and [Sigstore signatures](security.md#sigstore-signatures-of-a-manifest). |
| `--accept-weaker-check` | Accepts a download that oku checks more weakly than the one in `oku.lock`. See [weaker checks](security.md#weaker-checks). |
| `--min-release-age AGE` | Takes only a version that came out at least AGE ago, such as `3d`, in place of the list's. `0` takes the newest. See [Minimum release age](security.md#minimum-release-age). |
| `--accept-unknown-age` | Takes a version whose source gives no release time without asking, whatever `[lock]` `unknown_release_age` says. See [Minimum release age](security.md#minimum-release-age). |
| `--accept-unverified` | Trusts a download that nothing states a digest for without asking, whatever `[lock]` `unverified` says. See [Trust on first use](security.md#trust-on-first-use). |
| `--verbose`, `-v` | Shows the output of build commands as they run, and prints a manifest that oku inferred. |
| `--when <key=value,...>` | Limits the package to matching platforms and writes `when` to `oku.toml`, such as `--when os=linux,libc=glibc` or `--when host=work`. Give it once per table of an array. When it leaves out this machine, `add` pins the package for the `[lock]` platforms it matches and installs nothing. |
| `--dry-run` | Prints what oku found for the ref and what `add` would do, and changes nothing. See [A dry run of add](#a-dry-run-of-add). |
| `--manifest` | Prints the manifest `add` would use and changes nothing. See [A dry run of add](#a-dry-run-of-add). |

What it does, in order:

1. Fetches the manifest. For a forge ref whose repo has none, oku
   [infers one](manifest.md) and says so.
2. Picks the first `[[artifact]]` whose `match` fits this machine. With none,
   or with `--from-source`, it builds from source.
3. Downloads the artifact, verifies the checksum and unpacks it into the
   store. A build runs its steps in the [sandbox](sandbox.md)
   and installs into the store.
4. Activates a new [generation](../how-oku-works.md#generation) that includes
   the package.
5. Writes the package to `oku.toml` and its resolution to `oku.lock`.

Rules:

- Several refs install one after another, one generation each. A failure
  stops the command, and the packages added before it stay.
- `--asset` and `--bin` describe one download, so they take one ref.
- Adding a package that is already installed replaces it. Its entry keeps
  `min_release_age`, `signing_key` and `signer_workflow`, and `run_as` while
  the entry stays in system scope.
- Without `@version`, oku installs the newest version. `@version`, a range or
  a prefix picks one, see [Pin a version](refs.md#pin-a-version). oku writes
  it to `oku.toml` as `{ ref = "...", version = "..." }`.
- A bare word that is no file here fails with `there is no file named <word>
  here`, and says how to write a ref.
- When the host cannot give a build a sandbox, oku builds anyway and prints a
  warning that names the reason. With `require_sandbox = true` in
  `config.toml` it refuses instead.

```
$ oku add github:BurntSushi/ripgrep@14.1.1
github:BurntSushi/ripgrep has no manifest, so oku inferred one from its newest release, --verbose prints it
added ripgrep 14.1.1
```

On stderr oku also prints, when they apply:

- one `exposed ...` line for each app or font it copies to your per-user app
  and font folders
- a line that names the profile `bin` directory, with the hook line to add,
  when that directory is not on `PATH`
- a line that says oku trusted a download because the manifest publishes no
  checksum, see [trust on first use](security.md#trust-on-first-use)
- a `!` note for each [`[host]`](oku-toml.md#host) entry of the package and
  its deps that the machine lacks, with the package manager's command or the entry's
  `install` text. oku installs nothing for it, and `add` still succeeds

A failed `add` leaves the previous generation active, and the list, the lock
and every app, font and service unchanged. The messages it can stop with are
in [Error messages](#error-messages).

#### A dry run of add

`oku add <ref> --dry-run` fetches the manifest, or infers one, picks the version
and the download or build for this machine, and prints what it found. It
takes the other flags of `add`, such as `@version`, `--from-source`, `--asset`
and `--bin`, and plans what they would do.

```
$ oku add github:sharkdp/fd --dry-run
name       fd
version    10.5.0
homepage   https://github.com/sharkdp/fd
ref        github:sharkdp/fd
manifest   inferred by oku, because the ref has none
commit     14dcd92fb76ca0ebc2e82671a275f67c790d25fc
asset      fd-v10.5.0-aarch64-apple-darwin.tar.gz
install    download for darwin-arm64
url        https://github.com/sharkdp/fd/releases/download/v10.5.0/fd-v10.5.0-aarch64-apple-darwin.tar.gz
verify     Sigstore signature by the manifest's signer workflow
signed     Sigstore, by the workflow sharkdp/fd/.github/workflows/CICD.yml
programs   fd
platforms  darwin-amd64, darwin-arm64, linux-amd64-glibc, linux-amd64-musl, linux-arm64-glibc, linux-arm64-musl
installed  no
list       ~/.config/oku/oku.toml
`oku add github:sharkdp/fd --manifest` prints the inferred manifest
dry run: nothing was changed
```

- `install` is `download`, `build from source`, or `pin in oku.lock only`
  when nothing fits this machine but a `[lock]` platform does.
- `verify` says how oku checks the download. `none` means oku
  [trusts the first download](security.md#trust-on-first-use). `--json`
  also gives `verified`, the value `oku.lock` records, see
  [What oku checked](lock.md#what-oku-checked). The dry run stops as `add` does
  when the check is [weaker](security.md#weaker-checks) than the one in
  `oku.lock`.
- `commands` appears when the manifest runs commands, in a build or to
  generate completions. oku [asks you to approve](security.md#approve-build-commands)
  them before it runs them.
- `also fits` lists the other assets that fit this machine, and a line names
  the `--asset` flag that picks one.
- `also holds` lists the programs in the download that the inferred manifest
  leaves out, and a line gives the `--bin` flags that add them.
- `installed` names the version that `oku.lock` holds now.
- Other rows, such as `deps`, `build deps`, `needs`, `apps`, `services` and
  `env`, appear when the manifest has them. `--json` prints the same fields.
- A warning names a check that oku could not make, such as the age of a version
  without a release time. `--json` lists the warnings in `notes`.

`oku add <ref> --manifest` prints the manifest `add` would use, ready to save
as a file. A manifest that oku infers covers every platform, as
[`oku manifest init`](#oku-manifest-init) does, and a published one prints as
fetched.

A dry run fails where `add` would fail. That covers a ref, a version or an asset
that does not exist, and a download, checksum file or signature that the
server does not have. oku checks those files without downloading them.

Neither writes to the list, the lock, the store or a generation, and neither
waits for another oku process. Inference still opens a release asset to find
the programs inside it, so a dry run of a repo with no manifest downloads that
asset. Neither runs a build step or a command from the manifest.

### oku remove

```
oku remove <name>... [--dry-run] [--system] [--yes]
```

Aliases: `rm`, `uninstall`.

Drops packages from the profile, from `oku.toml` and from `oku.lock`, in one
generation.

| Flag | Effect |
|---|---|
| `--dry-run` | Prints what would change, and changes nothing. See [A dry run](#a-dry-run). |
| `--diff` | With `--dry-run`, also prints how the text of each file would change. See [A dry run](#a-dry-run). |
| `--system` | Also removes the package's system-scope apps, fonts and services, which needs administrator rights. oku lists them and asks first. |
| `--yes`, `-y` | Answers yes to the system-scope question. |

The packages' files stay in the store, so adding one again needs no download.
`oku gc` deletes them once no generation uses them.

- It also works when only the list or the lock still names the package, as
  after the data directory was deleted.
- A name given twice counts once, and an empty name fails.
- A name found nowhere stops the command before anything changes, with
  `<name> is not installed, so nothing was removed`.
- It refuses a package that only an included list declares, because oku does
  not edit included lists. Remove it there, or take the include out.
- It refuses a package written as its own `[packages.<name>]` table. Edit that
  by hand.

### oku update

```
oku update [name...] [flags]
```

Alias: `upgrade`.

Resolves packages from their refs again, rewrites `oku.lock`, then syncs.
With no names it updates every package of the list.

| Flag | Effect |
|---|---|
| `--dry-run` | Checks everything and prints what would change. It changes only the store and the cache. See [A dry run](#a-dry-run). |
| `--diff` | With `--dry-run`, also prints how the text of each file would change. See [A dry run](#a-dry-run). |
| `--exit-code` | With `--dry-run`, exits with `2` when something would change. See [Exit codes](#exit-codes). |
| `--system` | Also applies system-scope apps, fonts and services, which needs administrator rights. oku lists them and asks first, and `--yes` answers yes. |
| `--yes`, `-y` | Approves a manifest's commands and `[env]` without asking, takes a changed included list, and in a project trusts the [sources](security.md#trusted-sources) its `oku.toml` installs from. |
| `--accept-key` | Accepts a changed `signing_key` or `signer_workflow`. |
| `--accept-weaker-check` | As in `oku add`. |
| `--min-release-age AGE` | As in `oku add`. `0` takes a version that waits now. |
| `--accept-unknown-age` | As in `oku add`. |
| `--accept-unverified` | As in `oku add`. |
| `--verbose`, `-v` | Shows build output, and a manifest that oku inferred. |

It reads the newest commit of forge and `git+` refs, and moves each package to
the newest version it may take. It accepts a changed manifest, and a new
checksum when the manifest states one.

- A package with a `version` in `oku.toml` moves to the newest version that
  it allows. An exact version stays where it is, and `^1.4` moves to the
  newest 1.x.
- A package that follows a moving tag moves when the tag points at another
  commit.
- With no names it also reads included lists fresh, so packages they gained
  are installed and packages they lost are dropped. With names, includes stay
  pinned, so it never adds or drops packages.
- An included list from a repo or a URL, or a file that the list places, may
  have changed since `oku.lock` pinned it. oku then shows the lines that changed
  and asks before it takes them. See
  [Changed included lists](security.md#changed-included-lists).
- A name that is in neither `oku.toml` nor its includes fails.
- `oku update` is the only command that accepts a changed manifest or
  checksum. See [what the lock pins](lock.md#what-each-pin-does).

It prints one line per package that changed:

```
hello 1.0.0 -> 2.0.0
ripgrep 14.1.1, manifest changed
tool 1.0.0, checksum changed
```

When a download has another checksum than `oku.lock` pinned for the same
version and URL, oku warns and names each platform. It compares every platform
in the lock, and the deps of each package:

```
tool 1.0.0: upstream replaced the download for linux-amd64-glibc after oku.lock pinned it, and kept the version
if its developer did not announce that, `oku rollback` brings the old checksum back
```

When nothing changed it prints `already in sync`.

### oku outdated

```
oku outdated [--exit-code]
```

Lists the packages that have a newer version than `oku.lock` pins. It
downloads no package and changes nothing. With `--exit-code` it exits with `2`
when `oku update` would take a newer version, for a scheduled job.

```
$ oku outdated
name     locked  newest  latest  ref
ripgrep  14.1.1  14.1.1  15.2.0  github:BurntSushi/ripgrep
the version in oku.toml keeps ripgrep below the latest. To take the latest, change that version
```

| Column | Meaning |
|---|---|
| `locked` | The version `oku.lock` pins. |
| `newest` | The newest version that the package's `version` in `oku.toml` allows and that is older than the [minimum release age](security.md#minimum-release-age). `oku update` takes it. |
| `latest` | The newest release. It differs from `newest` when `version` leaves it out, as `^2` leaves out 3.0.0. |
| `waiting` | A newer version that `version` allows and that came out less than the minimum release age ago, with the time `oku update` takes it from. The column shows only when a version waits. |
| `ref` | The ref from the list. |

- A package shows when `newest` or `latest` is newer than the lock, or when a
  version waits. `oku update <name> --min-release-age 0` takes a waiting
  version now.
- oku reads an inferred manifest from `oku.lock`, and any other manifest from
  its ref.
- oku looks up only the packages that `oku.toml` names. When `oku.lock` holds
  another one, or one from another ref, oku says so and connects to no host for
  it.
- When every package is at its newest version, oku says so.
- When a version source cannot answer, oku lists the rest and ends with an
  error that names the package. It counts only the packages it could look
  up, as in `3 of 4 packages are at their newest version`.
- oku looks up 16 packages at once, or the number in
  [`OKU_PARALLEL`](paths.md#environment-variables).

`--json` prints only the packages that have a newer version, which suits a bot
that opens a pull request. See [CI](../guides/ci.md).

### oku list

```
oku list [--files | --settings]
```

Alias: `ls`.

Prints one line per installed package: name, version and ref.

| Flag | Effect |
|---|---|
| `--files` | Lists the [`[files]`](oku-toml.md#files) entries that apply to this machine instead: the target as the list writes it, the kind (`link`, `text`, `render`, `secret` or `merge`), the source, and the directory of the list that declares it. |
| `--settings` | Lists the [settings](oku-toml.md#settings-tables) of this OS instead: domain, key, the value the list wants, and the value the key had before oku wrote it, or `not set`. It also lists each key that a [`merge`](oku-toml.md#merge-into-a-json-file) set, with the path of the file as the domain. |

```
$ oku list
fd       10.5.0  github:sharkdp/fd
ripgrep  14.1.1  github:BurntSushi/ripgrep
```

On a terminal a last column says `service` or `system` for a package that has
one, and a footer counts the packages and names the list. With nothing
installed it says so and points at `oku add`. When `oku.toml` does not parse,
`list` prints the error with its line and column above the packages that the
last sync installed.

### oku info

```
oku info <name>
```

Alias: `show`.

Shows what oku knows about an installed package.

```
$ oku info ripgrep
name       ripgrep
version    14.1.1
ref        github:BurntSushi/ripgrep
commit     3fce3b5bb0236da2df6d99672afb8a719642eca7
installed  artifact
store      /home/you/.local/share/oku/store/ripgrep-14.1.1-0eeda6a14fd8165d
manifest   inferred by oku from the repo's releases
verified   the checksum file at the manifest's sha256_url
programs   rg
```

| Line | Meaning |
|---|---|
| `installed` | `artifact` or `build`. On a terminal it reads `from a release download` or `built from source`. |
| `commit` | The commit oku read the manifest at. A terminal shows its first 12 characters. |
| `manifest` | Present when oku inferred the manifest. |
| `verified` | What oku checked the download against when it pinned it, from `verified` in `oku.lock`. See [What oku checked](lock.md#what-oku-checked). Absent for a lock written before oku recorded it. |
| `vendored` | The digest of what a build's vendor steps downloaded. |
| `impure` | Present for a build that used `network = true`, which is not reproducible. |
| `deps` | The packages in its closure. |
| `programs` | The programs it puts in the profile. |

oku leaves out a line that does not apply. It fails for a name that is not in
your list. For a dep, use `oku why`.

### oku why

```
oku why <name>
```

Says why a package is in the store. oku does not link deps into your
profile, so `oku list` does not show them.

```
$ oku why openssl
openssl 3.4.0 is needed by curl 8.11.0
openssl 1.1.1w is needed by legacy-tool 2.0
$ oku why ripgrep
ripgrep 14.1.1 is in your list, from github:BurntSushi/ripgrep
```

It names the installed packages that depend on it, directly or through
another dep. It fails for a name that nothing installed uses, with `--json` too.

### oku which

```
oku which <program>
```

Says which package provides a program and which file in the store it runs.
Inside a project it looks in the project's profile first, then in the global
one. An empty name, `.`, `..` or a path is no program name, and `which` refuses
it.

```
$ oku which rg
program  rg
package  ripgrep 14.1.1
path     /home/you/.local/share/oku/store/ripgrep-14.1.1-77da99cdceeb3140/pkg/rg
```

When a program of the same name earlier on `PATH` runs in place of oku's, it
says so on stderr and points at `oku doctor`. For a program oku did not
install it fails and names what `PATH` runs.

### oku shell

```
oku shell <ref>... [-- command [args...]]
```

Puts packages in the store and starts `$SHELL` with their programs first on
`PATH` and their `[env]` set. When `$SHELL` is not set, oku starts PowerShell on
Windows and `/bin/sh` elsewhere. It changes no `oku.toml`, no `oku.lock` and no
profile. For one program, or for an app, use [oku run](#oku-run).

| Flag | Effect |
|---|---|
| `--asset <glob>` | As in `oku add`. It describes one download, so it takes one ref. |
| `--bin <name>` | As in `oku add`. It describes one download, so it takes one ref. |
| `--from-source` | As in `oku add`. |
| `--yes`, `-y` | As in `oku add`. |
| `--accept-key` | As in `oku add`. |
| `--accept-weaker-check` | As in `oku add`. |
| `--min-release-age AGE` | As in `oku add`. |
| `--accept-unknown-age` | As in `oku add`. |
| `--accept-unverified` | As in `oku add`. |
| `--verbose`, `-v` | As in `oku add`. |

```
$ oku shell github:BurntSushi/ripgrep github:sharkdp/fd
oku shell with github:BurntSushi/ripgrep, github:sharkdp/fd, leave it with exit
$ rg --version
ripgrep 15.2.0
$ exit
```

- After `--` oku runs that command in place of a shell, finds it on the new
  `PATH`, and exits with its exit code.
- A ref takes `@version` as in `oku add`.
- Inside, `OKU_SHELL` holds the refs and `OKU_SHELL_PATH` the `bin` folders
  of the packages. Your shell's startup files still run. The oku hook line
  keeps those folders first on `PATH`, also inside a project, and a startup
  file that resets `PATH` removes them.
- The packages stay in the store and no generation uses them. `oku gc` keeps
  them while the shell runs, and deletes them after. With a published checksum the next `oku shell` reuses them.
  Without one oku downloads the file again and trusts it again, because
  `shell` writes no lock.

### oku run

```
oku run <ref> [--app <name>] [-- args...]
```

Puts a package in the store and starts its app, without installing it. It
changes no `oku.toml`, no `oku.lock` and no profile, and it places no launcher
and no copy of an app.

| What you want | Command |
|---|---|
| One run of a program you installed | `oku exec <command>` |
| A session with what you installed | The [shell hook](#oku-hook) |
| One run of a package you have not installed | `oku run <ref>` |
| A session with packages you have not installed | `oku shell <ref>...` |

| Flag | Effect |
|---|---|
| `--app <name>` | The app to start, of a package that ships several. The name ignores case and a `.app` suffix. |
| `--asset <glob>` | As in `oku add`. |
| `--bin <name>` | As in `oku add`. |
| `--from-source` | As in `oku add`. |
| `--yes`, `-y` | As in `oku add`. |
| `--accept-key` | As in `oku add`. |
| `--accept-weaker-check` | As in `oku add`. |
| `--min-release-age AGE` | As in `oku add`. |
| `--accept-unknown-age` | As in `oku add`. |
| `--accept-unverified` | As in `oku add`. |
| `--verbose`, `-v` | As in `oku add`. |

```
$ oku run cask:rectangle
$ oku run github:BurntSushi/ripgrep -- TODO src/
```

- The app is the package's `app` entry, which is a bundle on macOS and a
  desktop entry or a program on Linux and Windows. A package with several apps
  fails and names them, and `--app` picks one.
- A package that ships no app and one program runs that program. With several
  programs it fails and names them, since `oku shell <ref> -- <program>` says
  which one to run.
- Arguments after `--` reach the program. A macOS app that opens a document
  through Finder may ignore a file name there.
- The program runs with the package's `bin` first on `PATH` and its `[env]`
  set, as in `oku shell`, and oku exits with the program's code.
- A ref takes `@version` as in `oku add`. `run` reads the ref again on each
  run, so it may start a newer version than the one you have installed.
- For a repo with no manifest, `--asset` and `--bin` steer what oku infers, and
  `--from-source` takes a manifest's build over its prebuilt download, as in
  `oku add`.
- Nothing of the app reaches the desktop. It is in no menu, in no Spotlight
  result and in no "Open with" list. macOS ties a permission such as
  Accessibility to the app that asked for it, so a later install asks for it
  again. `oku add` places an app to keep.
- The package stays in the store and no generation uses it, so `oku gc` deletes
  it. As in `oku shell`, oku trusts a download with no published checksum again
  on each run, because `run` writes no lock.

## The machine

### oku sync

```
oku sync [list-ref] [flags]
```

Makes the profile match `oku.toml` and the lists it includes, at the versions
pinned in `oku.lock`. It also applies `[files]`, `[secrets]` and the settings
tables.

| Flag | Effect |
|---|---|
| `--dry-run` | Checks everything and prints what would change. It changes only the store and the cache. See [A dry run](#a-dry-run). |
| `--diff` | With `--dry-run`, also prints how the text of each file would change. See [A dry run](#a-dry-run). |
| `--exit-code` | With `--dry-run`, exits with `2` when something would change. See [Exit codes](#exit-codes). |
| `--locked` | Fails when `oku.lock` would change. For CI. |
| `--rebuild <name>` | Builds the package again even though the store holds its build. Repeat the flag, or separate names with commas. |
| `--system` | Also applies system-scope apps, fonts and services, which needs administrator rights. oku lists them and asks first, and `--yes` answers yes. |
| `--yes`, `-y` | Approves a manifest's commands and `[env]` without asking, and in a project trusts the [sources](security.md#trusted-sources) its `oku.toml` installs from. |
| `--accept-key` | Accepts a changed `signing_key` or `signer_workflow`. |
| `--accept-weaker-check` | As in `oku add`. |
| `--min-release-age AGE` | As in `oku add`, for the packages that sync picks a version for. |
| `--accept-unknown-age` | As in `oku add`. |
| `--accept-unverified` | As in `oku add`. |
| `--verbose`, `-v` | Shows build output, and a manifest that oku inferred. |

What it does:

- Installs a package that is in the list and not installed, and drops one that
  is installed and not in the list, from the profile and from the lock.
- Installs every package at the version, commit and checksum in the lock. It
  asks upstream for nothing, so a newer release waits for `oku update`.
- Resolves a package with no lock entry fresh and locks it.
- On a platform the lock has not seen, resolves the package for that platform
  and adds an entry. It does not touch the entries of other platforms.
- Skips a package whose `when` does not match this machine, and pins it for
  the platforms of [`[lock]`](oku-toml.md#lock) that the lock lacks.
- Reads an included list at the commit in the lock.
- Checks each [`[host]`](oku-toml.md#host) entry of the list and of the
  installed packages whose `when` matches. It installs nothing for them and
  finishes the sync, then prints a `!` note for each missing entry with the
  package manager's command or the entry's `install` text.
- Changes files in system scope only with `--system`, after it lists them and
  you agree, or with `--yes`. Without the flag it lists them and leaves them.
- With `--system`, refuses to remove a system-scope app while its macOS
  system extension is on, since the extension keeps running once the app is
  gone. An update that replaces the app goes ahead.

It stops before it downloads anything when a manifest or an included list no
longer has the hash in the lock:

```
oku: ripgrep: the manifest changed since oku.lock was written
run `oku update ripgrep` to accept it
```

When several packages drifted, the error lists each and ends with one
`oku update` that names them all. An `oku update` of some names that finds
another package drifted writes nothing, and its error names the packages you
gave too. After a terminal showed a row for a package, a failed `sync`
or `update` ends with `nothing was installed, and the next run reuses the
downloads above`.

`--locked` checks before any download, so a locked sync never trusts a
download on first use:

```
oku: ./oku.lock does not pin ripgrep for linux-amd64-glibc
run `oku sync` without --locked, and commit oku.lock
```

It also stops when the lock pins a package at a version that the list's
`version` leaves out:

```
oku: ./oku.lock pins ripgrep at 15.2.0, which version "14" leaves out
run `oku sync` without --locked, and commit oku.lock
```

It also fails with `oku.lock is out of date` when the lock holds a package
that left the list, or lacks a platform that `[lock]` names. Line endings do
not count, so a lock and a local manifest that git checked out with CRLF pass.

`--rebuild` rules:

- The new build takes the place of the old one under the same store path, so
  every generation gets it. oku moves the old build aside first, and puts it
  back when the new build fails. When oku is killed during the build, the
  next `sync` puts it back. `oku gc` keeps the old build until then.
- While the build runs, the package's programs do not work.
- The lock still applies. A build that vendors other packages than `oku.lock`
  pins stops, and the old build stays.
- It does not rebuild deps, and it refuses a package that is a download on
  this machine.
- A service of the package keeps the old program until
  `oku service restart <name>`.
- oku prints `eza 0.23.5, built again` for each one.

Use it for a build from an older oku that has no `vendor_sha256` in the lock.
Use it also after something changed that the build depends on, such as the
compiler on the machine.

`sync` and `update` install 16 packages at once.
[`OKU_PARALLEL`](paths.md#environment-variables) sets another number. Builds from source run one at a time. Packages that need the same
file, such as `go` as a package and as the runtime of a `go:` package, share
one download of it. A package that the
store holds at the locked version needs no request to its server, so a sync
with nothing to do works offline.

When any package fails, `sync` leaves the profile unchanged, and oku takes back
any app, font or service it had changed.

Output, after one line per file, secret, setting, app, font or service it
placed, changed or removed:

```
wrote ~/.config/nvim
changed ~/.ssh/config
set com.apple.dock tilesize
set com.apple.dock orientation again, because it changed outside oku
restored com.apple.dock autohide
removed the app ~/Applications/Foo.app
profile now holds 12 packages, 8 files, 20 settings, generation 7, 12s
```

- `already in sync` when nothing changed, and `back in sync` when oku only
  wrote [settings that changed outside oku](../guides/os-settings.md#keep-a-setting-at-the-value-of-your-list)
  again.
- One line per package that changed: a fresh install, `ripgrep 14.1.1 ->
  15.2.0` for a new version, or a note for a rebuild, a manifest or checksum
  change, a pin for another platform, or a package that left the list.
- Packages whose manifests oku inferred share one note, such as `4 packages
  have no manifest, so oku inferred one for each from its newest release: fzf,
  gofumpt, jq, just`.
- A first sync of an empty list writes no generation and says `nothing to
  sync`.

#### A dry run

`oku sync --dry-run` and `oku update --dry-run` run every check of the real
command and then stop. They resolve, download, verify and build, render every
template, decrypt every secret in memory, and look for files that oku did not
write.

```
$ oku sync --dry-run
~ would remove the package fd
~ would install ripgrep 15.2.0
~ would change the content of /home/you/.config/ghostty/config
~ would write the file /home/you/.config/git/config
~ would write the setting com.apple.dock tilesize
dry run: nothing was changed
```

- It fails with the error the real command would give.
- It writes no generation, no `oku.lock`, no file, no service and no setting.
- A setting that changed outside oku reads
  `would change the setting com.apple.dock tilesize`.
- Downloads and builds stay in the store and the cache, where the real command
  finds them. `oku gc` deletes the unused ones.
- A [source](security.md#trusted-sources) you trust at its question stays
  trusted.
- When an earlier change did not finish, it stops and says to run `oku sync`
  first.
- A package, a dep or an included list that would change only in `oku.lock`
  gets a line too, such as a new version for another platform. The line says
  what [`oku diff`](#oku-diff) says about that change:

  ```
  $ oku update --dry-run
  ~ would change fd in oku.lock, 10.3.0 -> 10.5.0, on linux-amd64-glibc
  ~ would change jq in oku.lock, 1.8.1, repinned, new checksum on linux-amd64-glibc
  dry run: nothing was changed
  ```
- With nothing to change, on the machine or in `oku.lock`, it prints
  `dry run: already in sync`.
- A file with secrets that oku writes again reads as one line, such as
  `would change the secret /home/you/.config/gh/hosts.yml`.

`--diff` prints the lines that change under each file oku would write. Two
unchanged lines surround each change, and `...` marks the lines it skips:

```
$ oku sync --dry-run --diff
~ would change the content of /home/you/.gitconfig
     email = you@example.com
     [core]
    -editor = nvim
    +editor = hx
     [pull]
     rebase = true
dry run: nothing was changed
```

- A new file prints all its lines with `+`.
- A secret prints as `{{secret.<name>}}`, or `{{secret}}` for a file that is
  one secret, and never as its value. A file whose secret alone changed
  prints no lines.
- A link prints no lines, since oku does not write its content.
- `--diff` goes with `--dry-run`, on `sync`, `update`, `remove` and
  `rollback`.

#### Adopt a published list

```
oku sync github:you/machines
```

With a ref to a list, `sync` sets the machine up from that list, then syncs.
See [New machine](../guides/new-machine.md) for when to use it.

1. Reads the list, and the lock beside it at the same commit. The lock's name
   is the list's name with `.lock`, so `oku.toml` pairs with `oku.lock` and
   `base.toml` with `base.lock`.
2. Writes a global `oku.toml` that holds only `include = ["<ref>"]`.
3. Writes a global `oku.lock` that starts from the published lock and pins the
   list itself. A relative path in the published lock, such as
   `./packages/node.toml`, becomes that file of the repo at the list's commit.

```
$ oku sync github:you/machines
✓ adopted github:you/machines with 23 locked packages
profile now holds 23 packages, generation 1, 41s
```

- Without a lock beside the list, oku prints a notice and resolves every
  package fresh.
- It works only when the global `oku.toml` is missing or holds nothing, not
  even `[vars]`, `[files]` or a setting. Otherwise oku refuses and tells you to
  add the ref to your `include` array. Inside a
  project it refuses too.
- A list ref takes no `@version`.
- When the install fails, oku removes the two files again.

#### A lock with merge conflicts

When `git merge`, `git rebase` or `git pull` leaves conflicts in `oku.lock`,
`oku sync` merges them. It reads each side whole from git's index, merges the
two locks, writes the result and then syncs as usual, which checks every pin.

```
$ oku sync
~/.config/oku/oku.lock has git merge conflicts, so oku merged HEAD and feature, and the sync checks the result
  fd: took 10.5.0 from feature over 10.3.0
```

- A package on one side only stays.
- A package on both sides takes the side with the newer version. At the same
  version it takes the platforms and deps that either side pins.
- An included list on both sides keeps the commit of the first side, since
  two commits have no order. `oku update` reads the newest.
- Packages that `oku.toml` no longer names leave the lock as in any sync, and
  a version that `oku.toml` leaves out resolves again.
- `--dry-run` shows the sync of the merged lock and then puts the conflicts
  back. A failed sync puts them back too.
- `--locked` refuses to merge.
- Once git no longer holds the two sides, such as after `git add oku.lock`,
  oku refuses and asks you to resolve the conflicts by hand. It does not
  rebuild the sides from the markers, because the lines between them are
  already a line merge of both.
- Every other command that reads the lock stops and says to run `oku sync`.
- Resolve conflicts in `oku.toml` by hand first, since oku cannot tell which
  side of a list you want.

### oku service

```
oku service list
oku service start|stop|restart|logs <name> [--system]
oku service status <name>
```

`list` also runs as `ls`.

Controls the services of installed packages through launchd, systemd or Task
Scheduler. See [Services](../guides/services.md).

| Subcommand | Effect |
|---|---|
| `list` | Every service of your installed packages, the package it belongs to, and its state. |
| `start <name>` | Starts it. For a service that is not enabled, this lasts until you log out. |
| `stop <name>` | Stops it. An enabled service starts again at the next login. |
| `restart <name>` | Stops it and starts it again. |
| `status <name>` | Whether it is running and whether it starts at login. It never fails for a stopped service. |
| `logs <name>` | The last 50 lines it printed. |

| Flag | Effect |
|---|---|
| `--system` | On `start`, `stop`, `restart` and `logs`: acts on a service in system scope, with administrator rights. `start`, `stop` and `restart` of such a service fail without it. On Linux, `logs --system` reads the system journal through `sudo`. |

```
$ oku service list
postgres  postgres  running, starts at login, pid 9449
$ oku service stop postgres
postgres: stopped
```

- An unknown name fails and lists the services you have.
- `start` and `restart` look again one second later. When the program has
  exited by then, the command fails and says where to look, such as
  `oku: atuin started and then exited, look at ~/.local/share/oku/logs/atuin.log`.
  On Linux the hint is a `journalctl` command.
- A [scheduled job](manifest.md#scheduled-jobs) is `idle` between its runs,
  and an enabled one says when it runs, as in `backup: idle, runs every 1h`.
  `start` runs it once now and `stop` ends a run, and neither changes its
  schedule. `start` does not report a job that ends, since a job ends on its
  own. `list --json` gives its `schedule`.
- `list` and `status` mark a system service with `system scope`.

### oku setup

```
oku setup --system [--yes]
oku setup --sandbox [--yes]
```

Sets up what needs administrator rights once. Pass one of the two flags.

`--system` moves the store to a shared root that is the same path on every
machine, so builds from source can be shared. See
[Build caches](../guides/build-caches.md).

| Flag | Effect |
|---|---|
| `--system` | Moves the store to the shared root. |
| `--sandbox` | Lets oku run builds in its [sandbox](sandbox.md#linux) on Ubuntu 24.04 and later. |
| `--yes`, `-y` | Does not ask. |

```
$ oku setup --system
this creates, with administrator rights:
  /opt/oku  owned by you
✓ continue? yes
✓ the store root is now /opt/oku
run oku sync to install your packages there, then oku gc to delete the old copies
```

- The root is `/opt/oku`, and `%ProgramData%\oku` on Windows.
- `oku setup` is the one command that asks for administrator rights for itself.
  `--system` runs one command through `sudo`, or through the consent prompt on
  Windows. Run as root, it does not call `sudo`.
- The directory belongs to your user, so nothing after this needs `sudo`.
- oku writes `store_root` to [`config.toml`](oku-toml.md#configtoml).
- Packages stay in the old store until `oku sync` installs them under the new
  root. Older generations still point at the old store, so rollback works, and
  `oku gc` covers both stores.
- Profiles, the ledger and approvals stay in the data directory.

`--sandbox` is for a Linux host whose AppArmor policy blocks the sandbox:

```
$ oku setup --sandbox
this creates and loads, with administrator rights:
  /etc/apparmor.d/oku  lets /home/you/.local/bin/oku create user namespaces
✓ continue? yes
✓ builds from source now run in a sandbox
```

- The restriction stays on for every other program.
- The profile names the path of the oku binary. `oku self update` keeps that
  path. After you move the binary, run the command again.
- A program that oku starts, such as in `oku run` or `oku shell`, can create user
  namespaces too. So can a program that replaces the oku binary, which your user
  owns.
- `oku self uninstall` removes the profile.
- On a host where AppArmor does not block the sandbox, the command changes
  nothing. It says that the sandbox works already, or why it does not start.

## History

### oku generations

```
oku generations
```

Lists the profile's [generations](../how-oku-works.md#generation), oldest
first. oku marks the active one `*`, or `●` on a terminal.

```
  1  2026-09-20 14:02  1 package                        + ripgrep 14.1.1
  2  2026-09-20 14:10  1 package                        ripgrep 14.1.1 -> 15.2.0
  3  2026-09-20 14:31  2 packages                       + hello 1.0.0
* 4  2026-09-20 14:40  2 packages, 3 files, 1 setting   + ~/.config/nvim, + ~/.gitconfig, + ~/.ssh/config, + com.apple.dock tilesize
```

Each line has the time, what the generation holds, and what changed from the
generation it replaced.

| Mark | Meaning |
|---|---|
| `+` | A package, file or setting that came. |
| `-` | One that went. |
| `->` | Between two versions. |
| `rebuilt` | A new build of the same version. |
| `~` | A file with other bytes, or a setting with another value. |
| `and N more` | The rest of a change with more than six parts. |
| `empty` | A first generation that holds nothing. |
| `from N, ...` | The generation after a rollback, which replaced generation N. |
| `replaced N, which is deleted` | A generation whose replaced generation `oku gc --keep` deleted. |

Generations from an older oku do not record what they replaced, so they
compare with the one numbered before.

### oku diff

```
oku diff [<from> [<to>]] [--markdown]
```

Shows every difference between two generations or two `oku.lock` files. A
number names a generation. Anything else is a lock file, or a directory that
holds `oku.lock`. Both arguments must be the same kind.

| Command | Compares |
|---|---|
| `oku diff` | The active generation with the one it replaced, as `oku generations` shows it. |
| `oku diff 4` | Generation 4 with the active one. |
| `oku diff 4 7` | Generation 4 with generation 7. |
| `oku diff old.lock` | `old.lock` with the list's `oku.lock`. |
| `oku diff a.lock b.lock` | `a.lock` with `b.lock`. |

```
$ oku diff
~  package  fd  10.3.0 -> 10.5.0
```

Each row has a mark, a kind, a name and the change. The marks are those of
[`oku generations`](#oku-generations).

| Kind | Rows |
|---|---|
| `package` | A package that came or went, or changed version. A rebuild of the same version reads `rebuilt`. A changed ref shows the old and the new one. In a lock, when the version moved on some platforms and not others, each of those platforms gets a row, such as `1.0.0 -> 1.1.0, on linux-amd64-glibc`. A new manifest, download or tag at the same version reads `repinned`, with the platforms whose checksum changed, such as `repinned, new checksum on linux-amd64-glibc`. |
| `dep` | A dep of a package in a lock, or a dep of such a dep, by the package's name and the dep's ref. It gets one row for each package. A dep pinned at several versions lists each. A dep with a new checksum at the same version reads `repinned`, as a package does. |
| `file` | A file that came or went, a link with another target, or a file with other `content` or another `mode`. |
| `setting` | A setting that came or went, or its value before and after. |
| `list` | An included list in a lock that came or went, or the commit it moved from and to. A list at a URL, which has no commit, reads `content`. |

`--markdown` prints a table to paste in a pull request, such as one that a
bot opens after `oku update`:

```
$ git show main:oku.lock > /tmp/main.lock
$ oku diff /tmp/main.lock --markdown
| Change | Kind | Name | Before | After |
|---|---|---|---|---|
| changed | package | `fd` | 10.3.0 | 10.5.0 |
```

With no difference, it prints `no change`, or `No changes.` with
`--markdown`. `--json` prints the rows, see [JSON output](#json-output).

### oku rollback

```
oku rollback [generation] [--dry-run] [--system] [--yes]
```

`--dry-run`, `--system` and `--yes` work as in [`oku remove`](#oku-remove).

Switches the profile and `oku.lock` back to an earlier generation. Without a
number it goes to the generation the active one replaced. After a rollback,
`oku generations` shows that one as `from <n>`. When `oku gc` deleted it,
rollback goes to the one numbered before.

```
$ oku rollback
generation 1 is active, 1 package: - fd
~/.config/oku/oku.toml still lists fd, so `oku sync` will install it again. Run `oku remove fd` to drop it.
```

- It downloads nothing, because every generation's packages are still in the
  store.
- It points `current` at that generation, and replaces `oku.lock` with the
  copy saved in it, so a later `oku sync` keeps those versions.
- It puts files, settings, apps, fonts and services back as that generation
  had them, and names each one it changed. A setting that changed outside oku
  gets the value of that generation too.
- It does not change `oku.toml`. A package the list names and the generation
  lacks gets the notice above. A package the generation holds and the list no
  longer names gets the other notice, unless the list includes other lists:
  ``~/.config/oku/oku.toml does not list fzf, so `oku sync` will remove it
  again. Run `oku add github:junegunn/fzf@0.56.3` to keep it.`` The version is
  the one the generation held. When the list's `version` for a package leaves
  out the version the generation holds, oku says that `oku sync` moves it
  again and which `version` keeps it.
- It writes no new generation. After `oku rollback 1`, `oku rollback 3` goes
  forward again. The next command that changes something builds on
  generation 1 and writes the number after the highest, and 2 and 3 stay.
- It lasts until the next `oku sync`, which applies the list again. To undo a
  change for good, undo it in the list, see
  [Rollback or git](../guides/undo-and-clean-up.md#rollback-or-git).

It fails for a number that does not exist, for the active generation, and
with no number when the oldest is active. It also fails, before it changes
anything, when an app or a font of that generation would overwrite a file
that oku did not write.

### oku gc

```
oku gc [--keep N] [--older-than AGE] [--cache] [--cache-older-than AGE] [--dry-run]
```

Deletes store paths that nothing uses, and what a killed oku process left in
the system's temporary directory. A store path is in use when:

- a generation of any profile holds it
- an app, font, service or launcher that oku placed runs from it
- an `oku shell` or `oku run` that has not ended started from it

So a service that a declined `--system` change left in place keeps its package
and its deps. It also shares the
identical files of store paths that an older oku installed, see
[the store](paths.md#the-store).

| Flag | Effect |
|---|---|
| `--keep N` | First deletes all generations of each profile except the newest N. The active generation always stays. N is at least 1. |
| `--older-than AGE` | First deletes the generations of each profile older than AGE, a number of hours, days or weeks such as `12h`, `30d` or `2w`, the same ages that `--min-release-age` takes. It keeps the newest generation older than AGE, which was active then, so you can still roll back to how things were AGE ago. With `--keep`, a generation stays when either flag keeps it. With `--cache` and no `--cache-older-than`, it also sets how long a download and an API answer stay. |
| `--cache` | Also deletes downloads and API answers from the cache: the downloads that no kept store path was made from, those that no install has used for two days, and the API answers that no command has read for 30 days. See below. |
| `--cache-older-than AGE` | Sets how long a download and an API answer stay without being read, and turns on `--cache`. It takes the same ages as `--older-than`, and oku uses it instead of `--older-than` for the cache. By itself it deletes no generation. |
| `--dry-run` | Prints what would be deleted and deletes nothing. |

```
$ oku gc --keep 2
- removed generation 1
- removed ripgrep-14.0.3-4c8fe21b8d1d13c4 (4.6 MiB)
✓ freed 4.6 MiB from 1 store path
```

- `[gc]` in [`config.toml`](oku-toml.md#configtoml) sets `keep` and
  `older_than` for every `oku gc` that has neither `--keep` nor `--older-than`.
  With one of those flags, oku ignores `[gc]`. gc prints a line before it
  deletes a generation because of `[gc]`:

  ```
  $ oku gc
  [gc] in config.toml keeps the generations of the last 30d
  - removed generation 1
  ```
- `[gc]` does not change how long `--cache` keeps a download or an API answer.
- Without `[gc]`, a plain `oku gc` keeps every generation and its packages, so
  it usually finds little. With nothing to delete it prints `nothing to delete,
  every store path is in use`. When `--keep` deleted generations and no store path became
  unused, it prints `every store path is still in use`. With `--cache` either
  message ends with `, and every cached download belongs to one`.
- It removes the profile of a project that is gone, whose folder no longer
  exists or no longer holds an `oku.toml`. That frees the packages only that
  project used, and it forgets the project's `oku allow`.
- A project that moved counts as gone, since the new folder gets a profile of
  its own. `--dry-run` names such projects and removes nothing.

  ```
  - removed project ~/Dev/old-thing, its folder is gone (3 generations)
  ```
- It keeps a project on a drive that is not mounted, such as one under
  `/Volumes`, `/media` or `/mnt`, or on a missing Windows drive, and says so.
- It keeps a project whose folder it cannot read, and says so.
- It keeps a project profile whose folder it does not know, and says how many.
  Such a profile is from before oku recorded each project's folder, for a
  project that `oku allow` never named either. Running any oku command in that
  project records its folder.
- The size of a store path is what deleting it frees. A file that a kept
  store path shares counts as nothing, and a file that several deleted store
  paths share counts once.
- The first `oku gc` after an upgrade shares the files of older store paths,
  which reads each file once. That includes store paths where an older oku on
  macOS shared nothing. gc says how many store paths it shared and what that
  saved, and `--dry-run` says how many it would share:

  ```
  $ oku gc
  shared the identical files of 109 store paths (728.4 MiB)
  ✓ freed 728.4 MiB from identical files
  ```
- Windows refuses to delete a program that runs. When a program of an old
  generation or of an unused store path still runs, gc moves its files into a
  `trash` folder beside the profiles or the store. A later gc deletes them once
  the program has ended.
- The kept generations keep their numbers, and no number is used twice.
- A dep counts as used while any generation holds a package that depends on
  it.
- After `oku setup --system` it checks the shared store and the old one.
- In the system's temporary directory it deletes the entries an oku process
  made, named `oku-<kind>-<pid>-<number>`, whose process has ended, such as a
  half-done build. On macOS it first detaches a disk image that such a
  process left mounted. It skips the entries of a process that still runs,
  those of another user, and any other name that starts with `oku-`.
- Without `--cache` it does not touch the cache directory. It never touches
  `oku.toml` or `oku.lock`.
- With `--cache` it deletes the index of downloads by url, and the downloads
  that no kept store path was made from, such as old versions and the downloads
  of other lock platforms. It skips a file less than a day old, which a run that
  has not written its lock yet may need. It leaves `git/` alone.
- It also deletes a download that no install has used for two days, even when a
  kept store path was made from it, and `--cache-older-than` or `--older-than`
  sets that age. The package still runs, because its store path holds the
  unpacked content. oku downloads the file again when it has to unpack or build
  it once more. An install that reads a download sets the time on its file, so a
  download in use stays.
- With `--cache` it also deletes each answer in `api/` that no command has read
  for 30 days, and `--cache-older-than` or `--older-than` sets that age. Reading
  an answer sets the time on its file, so an answer that a lookup still uses
  stays. Deleting one costs a single request the next time.

```
$ oku gc --keep 1 --cache
- removed generation 1
- removed ripgrep-14.0.3-4c8fe21b8d1d13c4 (4.6 MiB)
- removed 38 files from the download cache (1.9 GiB)
- removed 12 answers from the API cache (3.1 MiB)
✓ freed 1.9 GiB from 1 store path, 38 cached files and 12 kept answers
```
- It refuses to run while an unfinished change waits to be put back.
- You cannot roll back to a deleted generation.

### oku du

```
oku du [--packages]
```

Shows how much disk oku uses and where. It reads and changes nothing.

```
$ oku du
store      ~/.local/share/oku/store     6.2 GiB    142 paths, 1.2 GiB unused, 2.9 GiB only in old generations
profiles   ~/.local/share/oku/profiles  8.1 MiB    3 profiles, 41 generations
cache      ~/.cache/oku                 3.4 GiB    downloads 3.3 GiB, api 52.0 MiB
apps       ~/Applications               1.9 GiB    4 apps
fonts      ~/Library/Fonts              31.5 MiB   12 fonts
other      ~/.local/share/oku           1.2 MiB    logs, secrets, trust
total                                   11.5 GiB
an app or a font that oku cloned shares its blocks with the store, so it takes less disk than its size above
`oku gc` frees 1.2 GiB, and `oku gc --cache` frees 2.8 GiB
`oku gc --older-than 30d` also deletes the generations from before the last 30 days, and the packages that only they use
```

One line says what `oku gc` frees, and what `oku gc --cache` frees, which
includes it. Both count the generations that `[gc]` in
[`config.toml`](oku-toml.md#configtoml) deletes. The last line appears when only
old generations hold a store path and `config.toml` has no `[gc]`. The line
about apps and fonts appears on a filesystem that clones. An app or a font that
oku placed there shares its blocks with the file in the store. No filesystem
says how many, so the size in its row is an upper bound.

| Area | What it holds |
|---|---|
| `store` | Every store path, with a file that store paths share counted once. `unused` is what `oku gc` frees. `only in old generations` is what `oku gc --keep` or `--older-than` can free once those generations go. After `oku setup --system` there is a row for the shared store and one for the old store. |
| `profiles` | The generations of every profile. |
| `cache` | Downloads, `git+` clones and API answers. |
| `apps`, `fonts` | The copies oku placed outside the store, from the ledger, each by its size. Absent when there are none. |
| `other` | The rest of the data directory, such as secrets, services and logs. |
| `temporary` | What killed oku processes left in the system's temporary directory, which `oku gc` also deletes. Absent when there is none. |

A file with more than one hard link counts once, so the links of a Windows
generation count in the store.

| Flag | Effect |
|---|---|
| `--packages` | Lists each store path instead, largest first, with its size and what keeps it. |

```
$ oku du --packages
firefox-156.0-724bce82a5308f1f        506.6 MiB  global
firefox-155.0.2-f70cc181a8c66932      498.3 MiB  old: global
rust-1.98.1-53fb62887997e999          434.9 MiB  dep of eza, pngquant
gopls-0.23.0-8a1c3e2f40b9d7a6         39.1 MiB   ~/code/api, ~/code/web
fd-10.4.0-4c8fe21b8d1d13c4            3.1 MiB    unused
```

The last column names the profiles whose generations hold the path, and the
packages that depend on it. A project shows as its directory once you have
[allowed](#oku-allow-oku-deny) it, and as `project-<hash>` before. `old:`
marks a path that only generations other than the active ones hold, and
`unused` one that no generation holds.

## Projects

### oku allow, oku deny

```
oku allow [dir]
oku deny [dir]
```

`allow` lets the shell hook apply a project's environment, and trusts the
sources that the project's `oku.toml` installs from. `deny` takes back the
allow, and keeps the sources trusted.

- An allow belongs to the project's `oku.toml` as it is now, and to each
  [`.env` file](oku-toml.md#envfile) and
  [`oku.<env>.toml` or `oku.local.toml`](oku-toml.md#okuenvtoml-and-okulocaltoml)
  that git tracks. Any later edit, such as a `git pull` that changes one of
  them, needs a new `oku allow`.
- A file of these that git does not track is yours, and you change it without a
  new allow. `oku allow` names each file and says which kind it is.
- Both default to the project you are in, and fail when there is no
  `oku.toml` in the directory or above it.

- It trusts each source of the project's packages, includes and runtimes
  that you have not trusted yet, and names it. See
  [Trusted sources](security.md#trusted-sources).

```
$ oku allow
✓ allowed /home/you/work/api
✓ trusted github:acme
```

### oku hook

```
oku hook <bash|zsh|fish|pwsh>
```

Prints the shell code that sets oku up in a shell. You load it with one line
in your shell's startup file, which `oku hook --help` prints for each shell.
oku never edits that file. PowerShell is `pwsh` or `powershell` here, in
`oku env --shell` and in `oku completion`.

The code:

- puts the global profile's `bin` and the directory of `oku` first on `PATH`,
  and moves them to the front when they are there already
- loads the completions of your installed programs and of `oku`
- runs `oku env` before each prompt, which applies an allowed project's
  environment
- in bash and zsh, clears the paths the shell remembers for programs before
  each prompt. In a shell that was open already, a program you add runs from
  the profile, and one you remove runs from the next directory on `PATH`
- in PowerShell, wraps your `prompt` function and keeps `$LASTEXITCODE`

Completions come from the profile's `share/completions`.

| Shell | How it loads them |
|---|---|
| bash | Sources a file when you first complete a program of its package. |
| zsh | Puts the directory on `fpath` and registers each file once `compinit` has run, so the hook line may come before or after `compinit`. |
| fish | Adds the directory to `fish_complete_path`, and reads a file when you first complete that program. |
| PowerShell | Dot-sources a `.ps1` file each time you complete a program of its package. |

### oku env

```
oku env [--shell bash|zsh|fish|pwsh] [--json | --dotenv]
```

Prints the environment changes for the current directory. This is what the
hook runs before each prompt, and what an `.envrc` of direnv can `eval`.

| Flag | Effect |
|---|---|
| `--shell` | The shell to write for. Default `bash`. |
| `--json` | Print every variable the directory sets as JSON, with `null` for one it unsets. |
| `--dotenv` | Print every variable the directory sets as a `.env` file. A variable it unsets is left out. |

- Outside a project it exports the `[env]` of your global packages and of your
  global `oku.toml`.
- Inside an allowed project whose profile matches its lock, it also puts the
  project's `bin` first and exports the `[env]` of its packages and of its
  `oku.toml`. See [\[env\]](oku-toml.md#env).
- Otherwise it prints a one-line hint that names `oku allow` or `oku sync`.
- Inside a project that applies, it sets `OKU_PROJECT` to the project's
  directory. Everywhere else it removes `OKU_PROJECT`.
- When a variable that an `[env]` requires is not set, it prints a one-line
  hint that names the variable.
- It also prints the commands that undo what the last run applied, and gives
  each variable back the value it had before.
- `--json` and `--dotenv` print the variables after the hook's changes, with
  `PATH` in full, and the hints on stderr.
- It reads local files only, uses no network, runs nothing from a manifest,
  and takes a few milliseconds.

### oku exec

```
oku exec <command> [args...]
```

Runs a command with the programs of the current directory on `PATH`, for an
editor or a script that does not run the shell hook.

```
$ oku exec gopls version
golang.org/x/tools/gopls v0.22.0
```

- It puts the global `bin` on `PATH` and sets the `[env]` of the global
  packages and the global `oku.toml`. Inside a project it puts the project's
  `bin` first and sets the `[env]` of its packages and its `oku.toml` too.
- It refuses to run while a variable that an `[env]` requires is not set, and
  names it.
- Flags after the command go to the command.
- It exits with the command's exit code.
- In a project, as for the shell hook, you must have run `oku allow`, and its
  profile must match its `oku.lock`. Otherwise `exec` fails and names what to
  run. An editor that runs `oku exec gopls` when you open a folder therefore
  runs no program that a cloned repo put first on `PATH`.
- `--global` leaves the project out.
- For a program of a package you have not installed, use
  [oku run](#oku-run).

## Manifests

These commands are for people who publish a manifest. See
[Publish a manifest](../guides/publish-a-manifest.md) and the
[manifest reference](manifest.md).

### oku manifest init

```
oku manifest init --from <owner/repo | ref> [-o file] [--force]
```

Writes the manifest that oku infers from a repo's newest release, or from a
registry package.

| Flag | Effect |
|---|---|
| `--from` | Required. `owner/repo` on GitHub, or a ref such as `codeberg:owner/repo`, `gitlab:group/project`, `npm:@scope/name`, `pypi:name`, `go:host/path`, `cargo:name`, or a recipe ref such as `cask:name`, `scoop:name`, `aqua:owner/repo` or `winget:Id`. It takes no `#name` and no `@version`. |
| `-o`, `--output` | The file to write. Default `oku.pkg.toml`. `-` prints to stdout. |
| `--force` | Replaces the output file when it exists. |

It prints `wrote oku.pkg.toml`. An existing file fails with `oku.pkg.toml
already exists, pass --force to replace it`. Inference opens the asset for the
machine it runs on, so run it on a platform the project releases for. When
other assets fit that machine as well, it lists them on stderr. Edit the
artifact's `url` to use one of them.

### oku manifest lint

```
oku manifest lint [file...]
```

Checks manifests before you publish them. Without a file it checks
`oku.pkg.toml`.

```
$ oku manifest lint
oku.pkg.toml: error: line 4: unknown key package.relocateable
oku.pkg.toml: warning: artifact[0]: no sha256 or sha256_url, so users trust the first download
oku: 1 of 1 manifests have errors
```

It prints one line per problem, then `<file>: ok` for each file with no
errors. On a terminal an error starts with a red `✗`, a warning with a yellow
`!` and a file with no errors with a green `✓`. It exits with `1` when any file has an error. `oku add` ignores keys
it does not know, so an older oku still installs a newer manifest. Lint knows
the whole schema.

| Level | Finding |
|---|---|
| error | A key that is not in the schema, with its line. |
| error | Everything `oku add` rejects, such as a bad name, `value` together with `from`, or an artifact with none of `bin`, `man` and `completions`. |
| error | A template variable that does not exist. |
| error | A build step with no type key, or with more than one. |
| error | A `run` step that can run on Windows and sets no `shell`, or sets `sh` or `bash`. A step can run on Windows unless its `when`, or the `[build]`'s, names another `os`. |
| error | A `run` step with `shell = "cmd"` that can run on macOS or Linux. |
| error | A `fetch` step without `sha256`. |
| error | A `bin` table with both `path` and `run`. |
| error | An artifact at an `http://` URL without `sha256` or `signing_key`, or a build source at one without `sha256`. |
| error | A `[host]` entry oku cannot read. |
| warning | An artifact with neither `sha256` nor `sha256_url`. |
| warning | An empty `description`. |

### oku manifest test

```
oku manifest test [file] [flags]
```

Installs a manifest into a throwaway store, to show that it works on this
machine. Without a file it tests `oku.pkg.toml`.

| Flag | Effect |
|---|---|
| `--yes`, `-y` | Approves a manifest's commands and `[env]` without asking. |
| `--verbose`, `-v` | Shows the output of build commands as they run, and a manifest that oku inferred. |
| `--keep` | Keeps the throwaway store and prints the package's path. |
| `--accept-key` | Accepts a signing key or signer workflow that differs from the one in `oku.lock`. |
| `--accept-weaker-check` | As in `oku add`. |
| `--min-release-age AGE` | As in `oku add`. |
| `--accept-unknown-age` | As in `oku add`. |
| `--accept-unverified` | As in `oku add`. |

```
$ oku manifest test
[1/3] vendor   ok
[2/3] run      ok
[3/3] install  ok
hey 0.1.5 works on darwin-arm64 (build)
  bin/hey
```

- A manifest with a `[build]` builds from source, deps included, in the same
  sandbox a user gets. One with only artifacts installs the one for this
  machine.
- It takes the version that `oku add --global` would take. The minimum release
  age, `unknown_release_age` and `unverified` of your global `oku.toml` apply.
  A manifest that `oku add` stops on without a terminal, as in CI, stops here
  too.
- It ends with the files a profile would link.
- A failing step prints `FAILED`, the build error with the end of the step's
  output, and exits with `1`.
- It does not touch your store, profile, `oku.toml` or `oku.lock`. Downloads
  go to your normal cache.
- It tests the platform you run it on and no other.

### oku manifest bump

```
oku manifest bump [file] [--to version] [--repo ref] [--strip-prefix text]
```

Moves a manifest with a fixed `version.value` to the newest upstream release.
Without a file it bumps `oku.pkg.toml`.

| Flag | Effect |
|---|---|
| `--to` | The version to move to. Default the newest release. |
| `--repo` | The repo to read releases from: `owner/repo` on GitHub, or a ref such as `gitlab:group/project`, `codeberg:owner/repo`, `gitea:host/owner/repo` or `github:host/owner/repo`. `npm:@scope/name` reads the npm registry. Default the repo in the first release URL on github.com, codeberg.org, gitlab.com or registry.npmjs.org. A URL on any other host needs `--repo`. |
| `--strip-prefix` | Text before the version in a tag. Default `v` when a URL holds `/releases/download/v` or `/-/releases/v`, else nothing. |

```
$ oku manifest bump
ripgrep 14.1.0 -> 15.2.0, 2 checksums updated in oku.pkg.toml
```

It edits the file as text, so comments and layout stay:

- `version.value` becomes the new version.
- A `url` or `sha256_url` that spells out the old version, without
  `{{version}}`, gets the new one.
- Every inline `sha256` is replaced. oku downloads each artifact, for every
  platform, to compute it.

At the newest version it prints `<name> is already at <version>`. A manifest
that uses `version.from` needs no bump, and bump says so.

### oku manifest hash

```
oku manifest hash <url | file>
```

Downloads a file and prints its checksums as the two lines a manifest can
hold.

```
$ oku manifest hash https://registry.npmjs.org/@actions/languageserver/-/languageserver-0.3.61.tgz
sha256 = "d152725064c64f862da5158cd630d4c67973edfb58bdabaa44054ffef03b9d03"
integrity = "sha512-L5Vf3zc3yD11xUSM8zMxrNwYLZpiUNG6U8kFK2BsxVyRKhU8gQEt02ydR+FZgidkrHSQO/2P7eU9vHPcOwwsOQ=="
```

It trusts the download it gets, as a first `oku add` would. Compare the
output with a checksum the project publishes. The download stays in the
cache, so a following `oku add` does not fetch it again.

## Sources, caches and keys

### oku source

```
oku source add <alias> <ref>
oku source remove <alias>
oku source list
```

`remove` also runs as `rm`, and `list` as `ls`.

Names the manifest collections you install from, so `core/ripgrep` stands for
a full ref. See [Sources](refs.md#sources-and-aliases).

```
$ oku source add core github:you/recipes
✓ core is github:you/recipes
$ oku source list
core  github:you/recipes
```

- `add` takes a ref to a whole collection, so it refuses a `#name` or an
  `@version`.
- An alias is lowercase letters, digits, `_` or `-`. Adding an alias that
  exists replaces it.
- `remove` prints `removed <alias>`, and fails for an alias that is not
  defined.
- `list` with no sources says ``no sources, add one with `oku source add <alias> <ref>` ``.

### oku search

```
oku search <term>
```

Prints the packages in your sources whose name or description contains the
term. Case does not matter.

```
$ oku search grep
core/ripgrep  Recursively search directories for a regex pattern
```

- Each line starts with what to pass to `oku add`.
- With no match it prints `nothing in your sources matches "<term>"`. With no
  sources it fails and says how to add one.
- oku skips a source it cannot list, such as a URL, and prints a notice.
- oku ignores TOML files in a collection that are not manifests.
- A `github:` source costs one request, which downloads the whole collection.
  A repo too large to download in one answer is read one manifest at a time.

### oku cache

```
oku cache add <directory-or-url>
oku cache remove <directory-or-url>
oku cache list
oku cache push <directory> [name...]
```

`remove` also runs as `rm`, and `list` as `ls`.

Uses and fills caches of built packages. See
[Build caches](../guides/build-caches.md).

| Subcommand | Effect |
|---|---|
| `add` | Looks in this cache before building. The location is an http(s) URL or a directory that exists, and anything else fails. Prints `added cache <location>`. |
| `remove` | Stops looking in it. |
| `list` | Lists your caches, in the order oku tries them. |
| `push` | Writes `<store path>.tar.zst` and `<store path>.tar.zst.minisig` into the directory, for each named package of your global profile and each of its deps. Without names it takes every package. |

`push` rules:

- It skips packages that are plain downloads.
- It refuses a package whose build asked for network access (`network = true`
  on a `run` step). It takes a build that ran without the sandbox.
- It signs with `signing.key`, so it needs `oku key generate` first.
- It uploads nothing. Copy the directory to any static web host.

```
$ oku cache push ./oku-cache jq
pushed jq-1.7.1-0c1d5a3f9e2b7a41
pushed oniguruma-6.9.9-5e8b1f60a2c4d913
```

### oku key

```
oku key generate
oku key trust <public-key>
oku key revoke <public-key>
oku key list
```

`list` also runs as `ls`.

Manages the minisign keys that sign and verify cache entries. See
[signed caches](security.md#signed-caches).

| Subcommand | Effect |
|---|---|
| `generate` | Creates `signing.key` in the config directory, with no password, and prints the `oku key trust` line for your users. |
| `trust` | Accepts cache entries that this key signed. |
| `revoke` | Stops accepting them. Packages already installed stay. |
| `list` | Lists the trusted keys, and your own public key when you have one. |

```
$ oku key generate
✓ wrote the secret key to ~/.config/oku/signing.key
! the key has no password, so keep the file private
people who use your cache run:
  oku key trust RWRICenwB0kA6NZY/uo0EqhV0q1L4PIRu5svVTC7aZKX8n3URx0QbjmF
```

## Self and diagnostics

### oku doctor

```
oku doctor
```

Checks this machine's setup and says what to fix. It reads local files only,
and writes test files in the store that it deletes again. It prints one line per
check, and exits with `1` when it found a problem. With none it ends with
`no problems found`.

```
$ oku doctor
ok       the store is /home/you/.local/share/oku/store, in your data directory
ok       builds from source run in a sandbox
ok       the shell hook line is in /home/you/.zshrc: [ -x "$HOME/.local/bin/oku" ] && eval "$("$HOME/.local/bin/oku" hook zsh)"
ok       /home/you/.local/share/oku/profiles/global/current/bin is on PATH
problem  /usr/bin/rg runs in place of oku's rg, because /usr/bin is earlier on PATH. Put /home/you/.local/share/oku/profiles/global/current/bin before it, or remove the other copy
ok       every link in 3 profiles points at a file in the store
ok       packages share their identical files
oku: doctor found 1 problem
```

| Check | `problem` when |
|---|---|
| Store | oku cannot write to the store root. The line says whether the root is the shared one. |
| Sandbox | Never. A host without a sandbox gets a `note` with the reason. |
| Shell hook | Never. Without a hook line in a startup file you get a `note` with the line to add. |
| `PATH` | The global profile's `bin` is not on `PATH`, or a program earlier on `PATH` has the name of an oku program. Several hidden programs are one line, because the fix is one change to `PATH`. |
| Profiles | A package's store path is missing, or a link in a profile's `bin` points at nothing. `oku sync` installs a missing package again. |
| Shared files | Never. You get a `note` when two identical test files in the store do not end up as [one copy on disk](paths.md#the-store). You also get one when store paths from an older oku still wait for `oku gc` to share their files. |
| Old store paths | Never. You get a `note` when 50 store paths or more, and over half of all, are ones that `oku gc` deletes. You also get one when only old generations use that many and [`config.toml`](oku-toml.md#configtoml) has no `[gc]`. |
| Secrets | The list has secrets and the age key file is missing, or a secret is a sops file and `sops` is neither in the list nor on `PATH`. |
| Unfinished change | A change stopped halfway and oku has not put the machine back. `oku sync` does that first. |
| Host requirements | The machine lacks an entry of [`[host]`](oku-toml.md#host) in the active generation. An entry oku cannot check here is a `note`. |

### oku verify

```
oku verify [--repair] [--record]
```

Checks that the installed packages of the list in use, and their deps, still
hold the files that oku put there. When oku makes a store path it records the
sha256 of every file and the target of every link in `oku-tree.txt` inside
it. `verify` hashes the files again and names each one that changed, appeared
or went away. It exits with `1` when one did.

```
$ oku verify
ok fd 10.5.0
✗ tool 1.2.3
    changed pkg/doc/readme
    added pkg/extra
ok python 3.13.15
oku: the files of 1 package changed since oku installed them
run `oku verify --repair`, then `oku sync`, which downloads them again and checks them against oku.lock
```

| Flag | Effect |
|---|---|
| `--repair` | Removes the packages that changed from the store. The next `oku sync` installs them again, checked against the pins of `oku.lock`. |
| `--record` | Records the files of each package that has no record, as they are now, so that later runs check it. It never replaces a record. |
| `--json` | A list of `name`, `version`, `path`, `status` (`ok`, `changed`, `unrecorded` or `recorded`) and `changes`, each a `path` and a `kind`. |

- An older oku installed packages without a record. `verify` notes such a
  package and does not check it. Its next version gets a record, and
  `--record` writes one now. Run `--record` on a machine you trust, since it
  takes the files as they are.
- `verify` leaves out `__pycache__` folders. Python writes its bytecode there,
  beside the code it runs. It can still do so in a package installed before
  oku made store paths read-only, and in any package on Windows.
- The record lives beside the files, so a program that runs as you could
  change both. `verify` catches a disk that corrupted a file and an edit by
  mistake, not malware on your account.

### oku self update

```
oku self update [--check] [--nightly | --release | --to <tag>] [--min-release-age AGE]
```

Alias: `oku self upgrade`.

Replaces the `oku` binary with the newest release from
`github.com/y3owk1n/oku`, after it checks the signature. See
[self update signatures](security.md#self-update-signatures).

| Flag | Effect |
|---|---|
| `--check` | Says whether a newer release exists, and changes nothing. |
| `--exit-code` | With `--check`, exits with `2` when a newer release exists. |
| `--nightly` | Takes the build of the newest commit on `main`, the prerelease `nightly`. |
| `--release` | Goes from a nightly build back to the newest release. |
| `--to <tag>` | Takes the release with that tag, such as `v0.4.0`, older or newer. |
| `--min-release-age AGE` | Takes only a release made at least AGE ago, in place of the global list's. `0` takes the newest. |

```
$ oku self update
updated oku from 0.4.0 to 0.5.0
what changed: https://github.com/y3owk1n/oku/releases/tag/v0.5.0
```

- A release made less than the [minimum release age](security.md#minimum-release-age)
  ago waits, as a package's version does. The age is `[lock]`
  `min_release_age` in the global `oku.toml`, 1 day unless it says otherwise.
- oku says which release waits and until when. It takes the newest release
  that is old enough and newer than the one that runs, and otherwise prints
  `oku <version> is the newest release that is old enough`. `--to` and
  `--nightly` skip the age.
- `--check` prints `oku <newest> is available, this is <running>`, and the
  `oku self update` command, with the same flags, that takes it.
- At the newest release it prints `oku <version> is the newest release`.
- On a nightly build, `oku self update` without a flag refuses, because the
  newest release is older than the build. `--release` goes back.
- When the running binary is the newest nightly, `--nightly` prints
  `oku nightly <commit> is the newest nightly build`.
- A binary you built from source has the release key too, so `self update`
  replaces it with the newest release.
- On macOS and Linux the new binary then writes its man pages, as
  [`oku self man`](#oku-self-man) does, so they describe the version you have.
  When it cannot, the update still replaces oku and says why.
- On Windows oku first renames the running `oku.exe` aside, because Windows
  does not let anything replace a program while it runs.

### oku self man

```
oku self man [--dir <directory>]
```

Writes a man page for each command into `share/man/man1` beside the `bin`
directory that holds `oku`. For `~/.local/bin/oku` that is
`~/.local/share/man/man1`. `man` looks there for the pages of every program on
`PATH`, so `man oku` and `man oku-add` work without `MANPATH`. The install
script and `oku self update` run it for you.

| Flag | Effect |
|---|---|
| `--dir <directory>` | Writes the pages into `man1` under this directory instead. |

```
$ oku self man
✓ wrote 62 man pages to ~/.local/share/man/man1
```

- A page holds what `--help` prints for that command: the description, its
  commands, its flags and the pages to see next.
- It first removes the pages it wrote before, so no page stays for a command
  that oku no longer has. A page of another program stays, even one whose name
  starts with `oku-`.

### oku self uninstall

```
oku self uninstall [--keep-list] [--yes] [--system]
```

Lists what it will delete, asks once, then removes oku and everything it
installed.

| Flag | Effect |
|---|---|
| `--keep-list` | Keeps the global `oku.toml` and `oku.lock`, and prints where they are. |
| `--yes`, `-y` | Does not ask. |
| `--system` | With `--yes`, also removes what needs administrator rights: the shared store root and everything in system scope. `--yes` alone counts as no for that part. |

It removes:

- every app, font, service and file that oku set up outside its directories,
  each listed by path. Services stop first.
- every setting oku wrote, which gets back the value it had before
- the data directory, with the store and every profile, project profiles too
- the cache directory
- `oku.toml`, `oku.lock`, `config.toml` and `signing.key` in the config
  directory
- the `oku` binary, and the man pages of [`oku self man`](#oku-self-man)

It refuses, before it removes anything, while a system-scope app has its macOS
system extension on. Turn the extension off from the app first.

On Windows a program that oku installed may still run. Its files move to an
`oku-uninstalled` folder beside the data directory or the shared store root, and
uninstall says so. A background `cmd` deletes the folder once the program has
ended.

Anything else in the config directory is yours, such as the sources of
`[files]`, your own manifests or a `.git` directory. It stays, and uninstall
lists it. A project's `oku.toml` and `oku.lock` stay too.

Any answer other than yes cancels and removes nothing. When some items
need administrator rights, a second question asks about them:

```
  shared store root   /opt/oku (needs administrator rights)
✓ continue? yes
✗ remove what needs administrator rights? no
✓ oku is uninstalled
! left in place, empty:
  /opt/oku
remove it with:
  sudo rmdir /opt/oku
```

Answering no still empties `/opt/oku`, because your user owns it, and prints
the commands for what stays. uninstall ends by printing what you delete
yourself: the hook line, with the startup file it found it in, and the
profile `bin` entry when that is on `PATH`. On Windows the binary goes in two
steps, see [Windows](../guides/windows.md).

### oku --version, oku --help, oku completion

```
oku --version
oku <command> --help
oku completion <bash|zsh|fish|pwsh>
```

`oku --version`, or `oku -v` on its own, prints `oku version <version>`, such as
`oku version 0.6.1` or `oku version nightly-20260921101500-a1b2c3d`. Before a
command, `-v` is that command's `--verbose`, so `oku -v sync` is `oku sync -v`.
`--help` works on every command and sorts the commands into sections.
`completion` prints a completion script. The hook loads the completions of
`oku` already.

The completions read only files on this machine, so a tab press never waits on
the network:

| Where | Completes |
|---|---|
| `remove`, `update`, `info`, `why`, `sync --rebuild` | The packages in `oku.lock` |
| `rollback`, `diff` | The generations other than the active one, newest first, with the date of each |
| `service start`, `stop`, `restart`, `status`, `logs` | The services of installed packages |
| `source remove`, `cache remove`, `key revoke` | The sources, caches and keys in `config.toml` |
| `hook`, `env --shell` | The shells oku writes code for |
| `add`, `run`, `shell` | The ref schemes, such as `github:`, and `alias/` for each source, or a path |

## JSON output

The commands in this table take `--json` and then print JSON on stdout in
place of text. Messages and errors still go to stderr as text. Any other
command fails with `oku <command> has no --json output` and does nothing.
`oku add`, `sync`, `update`, `remove`, `rollback` and `gc` take `--json` only
with `--dry-run`, and `self update` only with `--check`, since without those
flags they change the machine.

| Command | JSON |
|---|---|
| `oku list` | A list of `name`, `version`, `ref`, `store_path`, `service`, `system`. |
| `oku list --files` | A list of `target`, `kind`, `source`, `list`. |
| `oku list --settings` | A list of `domain`, `key`, `value`, `prior`, `had_prior`. |
| `oku info <name>` | One object: `name`, `version`, `ref`, `commit`, `installed`, `store_path`, `inferred`, `impure`, `verified`, `vendor_sha256`, `signing_key`, `signer_workflow`. |
| `oku why <name>` | `name`, `version`, `in_list` (the listed ref, or empty for a package that is only a dep), and `needed_by`, a list of `name`, `version`, `dep_versions`. |
| `oku which <program>` | `program`, `package`, `version`, `path`, `shadowed_by`. |
| `oku generations` | A list of `number`, `from`, `current`, `created`, `packages` (`name`, `version`), `files` (`target`, `link`) and `settings` (`domain`, `key`, `value`). |
| `oku diff` | A list of `kind`, `name`, `change` (`added`, `removed` or `changed`), and `before`, `after` and `note` where the row has them. |
| `oku outdated` | A list of `name`, `version`, `newest`, `latest`, `ref`, for each package with a newer version, and `waiting` and `waits_until` for one whose newer version waits for the minimum release age. |
| `oku search <term>` | A list of `ref`, `description`. |
| `oku source list` | A list of `alias`, `ref`. |
| `oku cache list` | A list of locations. |
| `oku key list` | `yours` and `trusted`. |
| `oku service list` | A list of `name`, `package`, `installed`, `enabled`, `running`, `system`, `detail`, and `schedule` for a job. |
| `oku service status <name>` | One such object. `start`, `stop` and `restart` print it too. |
| `oku verify` | A list of `name`, `version`, `path`, `status` and `changes`. |
| `oku add --dry-run` | A list with one object per ref, with fields such as `ref`, `name`, `version`, `inferred`, `asset`, `install`, `platform`, `commands`, `needs`, `deps` and `build_deps`. |
| `oku sync --dry-run`, `oku update --dry-run`, `oku remove --dry-run`, `oku rollback --dry-run` | A list of the changes, each with `would` (`install`, `remove`, `change`, `write`, or `leave` for a file of yours that replaced oku's link) and `package`, `from` and `to` for a package, or `kind` and `target` for a file, setting, app, font or service. A change of `oku.lock` alone has the `kind` `lock`, and `lock` holds its row as `oku diff --json` prints it. With `--diff`, a file has `diff`, its lines as `--diff` prints them. An empty list means nothing would change. |
| `oku self update --check` | `running`, `newest` and `available`. |
| `oku gc --dry-run` | `projects`, `generations` with each `profile` and `number`, `store_paths` and `temporary` with each `path` and `bytes`, and `downloads` and `answers` with their `files` and `bytes`, which `--cache` fills. Then `shared`, the number of store paths whose identical files gc would share, and `bytes`, all it would free. |
| `oku env` | Every variable the directory sets, with `null` for one it unsets. |
| `oku manifest lint` | A list of `file`, `errors`, `warnings`. It still exits with `1` when a file has an error. |
| `oku doctor` | `problems`, and `checks`, a list of `status` and `message`. |
| `oku du` | `areas`, a list of `area`, `paths`, `bytes`, then `total`, `gc_frees` and `gc_cache_frees`, all in bytes. |
| `oku du --packages` | A list of `name`, `version`, `path`, `bytes`, `profiles`, `dep_of`, `old`, `unused`. |

- A result with nothing in it prints `[]`, never `null`.
- `created` is an RFC 3339 time in UTC.
- `commit`, `verified`, `vendor_sha256`, `signing_key`, `signer_workflow`,
  `shadowed_by`, `from`, `link`, `source`, `prior`, `detail` and the `version`
  of `du --packages` are absent when empty.
- `--json` always has the full values, never a cut column.

```
$ oku list --json | jq -r '.[] | "\(.name) \(.version)"'
fd 10.5.0
ripgrep 14.1.1
```

## Error messages

Common messages of `add`, `sync` and `update`. For what to do about each stop
message, see [Troubleshooting](../troubleshooting.md).

| Message | Meaning |
|---|---|
| `<name> has no artifact for darwin-arm64` | No `[[artifact]]` matches this machine, and there is no `[build]`. |
| `no release asset fits this machine` | The repo has no manifest, and no release asset names this OS and arch. The asset names follow. Pass one to `--asset`. For a `[lock]` platform the message names the platform in place of this machine. |
| `cannot tell which file is the program` | The inferred asset holds several executables and none is named after the repo. Pass one to `--bin`. |
| `it chose the asset <name> for this machine` | An install from an inferred manifest failed. The lines after it list the other assets that fit and the `--asset` command that picks one. `--verbose` adds the manifest. |
| `--asset and --bin apply when oku infers a manifest` | The ref has a manifest. |
| `<name> has no [build], so it cannot be built from source` | `--from-source` on a manifest with artifacts only. |
| `response is larger than the limit of <n> bytes` | An answer from a registry or a forge, or a checksum or signature file, is over the size oku reads. The limit is 128 MiB for npm and 1 MiB for a checksum file. oku reads none of it. |
| `the build needs "<tool>", which is not on PATH` | Install that tool yourself. oku does not install `needs`. |
| `<name> <version> needs approval to <what>, and this is not a terminal` | The manifest runs commands or sets `[env]` variables, and stdin is not a terminal. `<what>` is `run them`, `run it`, `set its variables`, or one of the first two with `and set its variables`. The next line says `pass --yes to approve`. Pass `--yes` after reading them. |
| `dep <ref>: no version satisfies ">=9"` | A dep's version constraint matches nothing upstream. The versions found follow. |
| `dependency cycle: a -> b -> a` | Two manifests depend on each other. |
| `the vendored packages changed: oku.lock pinned ...` | A build's vendor steps downloaded something other than the lock pinned. oku installed nothing. `oku update <name>` accepts it. |
| `build.step[N] (run) failed` | A build step failed. The last 40 lines of its output follow. |
| `<entry> is missing` | Ends a failed build, once for each [`[host]`](oku-toml.md#host) entry of the package that the machine lacks, with the package manager's command or the entry's `install` text. |
| `checksum mismatch for <url>` | The download differs from the expected sha256. oku installed nothing. |
| `<alias> is not a source and <arg> is not a file` | The argument looks like `alias/name`, but no such source exists. The next line gives the `github:` ref of the repo it may name. |
| `<path> already exists and oku did not put it there` | A package's app or font, or a `[files]` entry, would overwrite a file of yours. Move it away. |
| `<a> and <b> both provide bin/<x>` | Two packages ship a file of the same name. oku refuses the second install. |
| `the manifest provides version X, not Y` | The `@version` does not match a manifest with a fixed version. |
| `... has no version X, the newest are ...` | The `@version` names a release that upstream does not have. |
| `<name>: the manifest changed since oku.lock was written` | A file or URL manifest has other bytes than the lock pinned. `oku update <name>` accepts it. |
| `<name>: checksum changed: upstream publishes sha256 <new>, oku.lock pinned <old>` | The checksum file now holds another digest. `oku update <name>` accepts it. |
| `<name>: oku.lock pinned the signing key ..., and the manifest now has the signing key ...` | The manifest's `signing_key` changed. `--accept-key` accepts it. |
| `<name>: oku.lock pinned the signer workflow ..., and the manifest now has ...` | The manifest's `signer_workflow` changed. `--accept-key` accepts it. |
| `<ref> <version>: OSV lists it as malicious in MAL-...` | The OpenSSF malicious packages list names that version. Add another version. See [Malicious packages](security.md#malicious-packages). |
| `<name>: oku.toml pins the signing key ..., and the manifest names ...` | The manifest names another signer than the one on the package's entry in `oku.toml`. See [Pin a signer yourself](security.md#pin-a-signer-yourself). |
| `<name>: oku.toml pins the signer workflow ..., and artifact[N] of the manifest names no signature for it to check` | The manifest keeps the pinned signer but names no signature on that artifact, so oku has nothing to check. Ask the developer, or remove the pin if the release is no longer signed. See [Pin a signer yourself](security.md#pin-a-signer-yourself). |
| `<name>: signature check failed: ... does not show that ...` | A Sigstore signature or the SLSA provenance came from another workflow, builder, repo or tag, or does not cover the file. See [Sigstore signatures](security.md#sigstore-signatures-of-a-manifest). |
| `<name>: oku.lock checked the download for <platform> against ...` | The new download has a weaker check than the one in the lock. `--accept-weaker-check` accepts it. See [weaker checks](security.md#weaker-checks). |
| `<app> has the system extension <id> turned on, and it keeps running when oku deletes the app` | `sync --system` or `self uninstall` would remove a system-scope app while macOS runs its extension. The next line says `turn the extension off from the app, then run this again`. |
| `<name> has no artifact or build for <platform>, so sync did not install it` | A package of the list has nothing for that platform. The next lines give the `when` to write. |

## Output

These rules apply to every command.

- **Streams.** stdout holds what a command reports, such as a table, a
  finished line or JSON. Waits, notes, approval texts and questions go to
  stderr, so a script that reads stdout gets no prompt in it.
- **Waits.** While oku waits, stderr says what for, with the package's name in
  front: reading a manifest, looking up versions, downloading, unpacking,
  cloning, asking a cache, or running a build step. On a terminal that is one
  line per package that is installing. A package's line appears once one of
  its waits has run for 0.2 seconds, so a lookup that the cache answers shows
  no line. Once it appears, the line stays until the package's last wait ends.
  A download shows how far it got, such
  as `1.4 MiB of 2.0 MiB, 70%`, with the time so far. After eight lines the
  last one counts the rest, and the lines go away when the waits end. While
  another oku changes the machine, a wait line says `waiting for oku process
  <pid> to finish`, and it goes away once the command goes on, see
  [one change at a time](paths.md#one-change-at-a-time).
- **Terminal.** On a terminal oku uses colour, glyphs, column headers and `~`
  for your home directory. A finished line starts with a green `✓`, a removal
  with a red `-`, a dry-run change with a yellow `~`, and a pin for another
  platform with a dim `·`. A note starts with a yellow `!`, and a problem of
  `doctor` or an error of `manifest lint` with a red `✗`. While `sync` or
  `update` runs, each package that is ready gets a row whose mark says what
  changes: a green `+` for a new package, a `↑` for a new version, a `~` for
  the same version changed, a red `-` for a package that left, and a dim `·`
  for a pin on another platform.
  Only the last line has a `✓`, so a run that fails shows none. The last line
  of a change says what it did, such as `✓ done in 3s` or `✓ freed 1.2 GiB
  from 14 store paths`. A command to type in a hint shows in colour, without
  its backticks.
- **Questions.** A yes or no question starts with `?` and ends with `y/N`,
  where no is the default. On a terminal one key answers it. `y` goes ahead,
  and `n`, Enter or Esc says no. The question then turns into one line with
  `✓` or `✗` and the answer. From a pipe oku reads a line, and only `y` or
  `yes` goes ahead.
- **Width.** A table fits the terminal. Its last column wraps under itself.
  oku cuts a column that must give room and ends it with `…`. Under 60
  columns, a table that does not fit prints each row as a block of label and
  value lines. A long note or error wraps under its text.
- **Pipes.** In a pipe, a CI log or with `TERM=dumb`, oku prints plain text
  with no header, no glyph and no cut, and each wait is one plain line. A
  script reads the same text wherever it runs.
- **Variables.** `NO_COLOR=1` turns colour off on a terminal and keeps the
  glyphs, headers, `~` paths and live wait lines. `FORCE_COLOR=1` styles
  output into a pipe, such as a pager, as if it were a terminal. `COLUMNS`
  then sets the width.

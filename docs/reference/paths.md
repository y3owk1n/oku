# Paths and environment

Where oku keeps its files, what it writes outside them, and the environment
variables it reads.

## The three directories

oku writes under three directories of its own, and needs no root.
[`oku du`](commands.md#oku-du) shows how much each one holds.

| Directory | macOS and Linux | With the variable set | Windows |
|---|---|---|---|
| Config | `~/.config/oku` | `$XDG_CONFIG_HOME/oku` | `%APPDATA%\oku` |
| Data | `~/.local/share/oku` | `$XDG_DATA_HOME/oku` | `%LOCALAPPDATA%\oku` |
| Cache | `~/.cache/oku` | `$XDG_CACHE_HOME/oku` | `%LOCALAPPDATA%\oku\cache` |

The XDG variables win on every OS, Windows included. Point them at a scratch
directory to try oku without touching your real setup:

```sh
export XDG_CONFIG_HOME=/tmp/oku-try/config
export XDG_DATA_HOME=/tmp/oku-try/data
export XDG_CACHE_HOME=/tmp/oku-try/cache
```

## Layout

```
<config>/oku/
  oku.toml                     your list, see oku-toml.md
  oku.lock                     what oku resolved, see lock.md
  config.toml                  sources, caches, trusted keys, runtimes, gc, store_root
  signing.key                  the secret key of "oku cache push", after "oku key generate"

<data>/oku/
  store/
    ripgrep-14.1.1-77da99cdceeb3140/
      pkg/                     the whole unpacked download
      bin/rg -> ../pkg/rg
      share/man/man1/rg.1 -> ../../../pkg/doc/rg.1
      oku-meta.toml            name, version, platform, url, sha256
    machines-5f3a9c1e2b7d-<hash>/  the files of a repo whose list holds [files], at one commit
  profiles/
    global/
      gen-1/                   one directory per profile change
      gen-2/
        bin -> ../trees/<hash>/bin
        share -> ../trees/<hash>/share
        oku-gen.toml           when it was written, its packages, and the store paths of their deps
        oku.lock               a copy of oku.lock as it was then
        files/                 the content of the text entries of [files]
      project                  the project's folder, in a project's profile, which gc checks
      trees/<hash>/            the links of one set of packages, which generations share
        bin/rg -> <store path>/bin/rg
        share/ghostscript -> <store path>/share/ghostscript
      current -> gen-2         the active generation
    project-2d27013d8c67/      one per project, same layout
  exposed.toml                 the ledger: every file and setting oku wrote outside these directories
  pending.toml                 exists only while oku applies a change
  sessions/<pid>               the store paths of a running oku shell or oku run, which gc keeps
  busy                         the pid of the oku that changes the machine now
  secrets/                     decrypted secrets, which only you can read
  services/                    service definitions that are not enabled (macOS), every definition (Windows)
  logs/                        output of services (macOS, Windows)
  shims/                       the copy of oku.exe that shims link to (Windows)
  trust/
    approvals.toml             manifests you allowed to run build commands or set [env]
    allow.toml                 projects the shell hook may apply
    sources.toml               owners, hosts and npm scopes you trusted to name what oku installs
    busy                       the lock that the shell hook and allow take to save allow.toml

<cache>/oku/
  downloads/<sha256>           verified downloads, reused on reinstall for two days
  downloads/by-url/<hash>      the digest each url gave in the last day, so a run that stopped early does not download again
  git/<hash>/                  clones for git+ refs
  git/<hash>.busy              the lock an oku process takes while it uses that clone
  api/<hash>                   answers of forge and registry APIs, asked again with their ETag. One line of JSON, then the answer packed with zstd
  api/path-<hash>              the path that held a #name manifest at a commit, such as packages/name.toml
```

## The store

A store path is named `<name>-<version>-<hash>`. The hash covers the manifest
content, the version, the platform and the artifact's sha256, so a changed
manifest gets a new path and never overwrites an old one. For a build it also
covers the deps, and the store root unless the manifest says
`relocatable = true`.

- oku unpacks a download in a temporary directory inside the store and renames
  it into place last. A failed install leaves no files in the store.
- oku flushes `oku-meta.toml`, a generation's state file and the switch of
  `current` to disk before it relies on them. It does not flush every file of
  a store path, since that would slow an install. `oku verify` finds a file
  that a power loss emptied.
- A build installs straight into its final store path, because build systems
  write that path into their files. oku writes `oku-meta.toml` last. A store
  path without it is a crashed build, and oku deletes it before it builds
  again. A build has no `pkg/`.
- Store paths keep one copy of a file they have in common. When oku adds a store
  path, it looks up each file of 8 KiB or more, by its bytes and exec bit, in
  `store/.links/`. On APFS, btrfs and XFS a match becomes a clone, which shares
  blocks on disk and keeps its own mode and time, so nothing about the file
  changes. On other filesystems, such as ext4 and NTFS, it becomes a hard link
  to one read-only file. That file has one mode and time for every store path
  that holds it, so no store path can change another's. `store/.links/paths/`
  records what each store path shares.
- oku leaves some files apart: the files of a repo that `[files]` links into,
  on Windows every program and library, and a file with extended attributes.
  oku ignores the attributes that the kernel sets, such as
  `com.apple.provenance` on macOS.
- On macOS and Linux a store path is read-only once oku has made it. Its files
  and directories lose their write bits, so a program cannot change its own
  package, such as by saving a cache beside itself. oku gives its directories
  the write bit back before gc, `oku verify --repair` or `oku self uninstall`
  delete it. To delete the store by hand, run `chmod -R u+w` on it first.
  Windows keeps the files as they are.
- `oku remove` leaves store paths in place, because older generations use
  them. [`oku gc`](commands.md#oku-gc) deletes the ones no generation uses.
- After [`oku setup --system`](commands.md#oku-setup) the store is
  `/opt/oku/store`, and `store_root` in `config.toml` says so. Everything else
  stays where it was.

## Profiles and generations

Each list has a profile: `profiles/global` for the global list, and
`profiles/project-<hash>` for a [project](../how-oku-works.md#project), named
after a hash of the project's path. Moving a project directory gives it a new
profile on the next `oku sync`.

Put `<data>/oku/profiles/global/current/bin` on `PATH`, which the shell hook
does. A change writes a new `gen-<n>` directory and then moves `current` to it
in one rename. Old generations stay until `oku gc --keep N` deletes them.

oku keeps the links into the store once per set of packages, in `trees/`, and
a generation's `bin` and `share` link there. A change that adds, removes or
updates no package, such as a new dotfile or setting, links to the same tree.
Its `oku.lock` and each file whose content did not change are hard links to
the copy in the generation it replaced. So such a generation takes a few KiB.
On macOS and Linux, when only one package has files in a folder under `bin`
or `share`, such as `share/ghostscript`, the tree links that whole folder once.
A folder that two packages add files to holds a link to each file instead.
`oku gc --keep N` deletes the trees that no generation uses.

On Windows a generation holds shims and hard links in place of symlinks, and
`current` is a directory junction, see [Windows](../guides/windows.md).

## Outside oku's directories

An app, a font or a service only works where the OS reads it, so oku copies or
writes those out of the store. Finder, Spotlight and the font services do not
treat a symlinked bundle or font as installed, so it has to be a copy. On APFS,
btrfs and XFS the copy is a clone of the file in the store and shares its blocks
on disk. An app then takes its size once, and the copy adds nothing. On other
filesystems, ext4 and NTFS among them, oku copies the bytes. The copy is yours
either way. Writing to it leaves the store path alone, and deleting the store
path leaves the copy whole.

| | macOS | Linux | Windows |
|---|---|---|---|
| Apps | `~/Applications/` | `<data home>/applications/oku-<name>.desktop` | `%APPDATA%\Microsoft\Windows\Start Menu\Programs\oku-<name>.lnk` |
| Fonts | `~/Library/Fonts/` | `<data home>/fonts/oku/` | `%LOCALAPPDATA%\Microsoft\Windows\Fonts\`, and a value under `HKCU\Software\Microsoft\Windows NT\CurrentVersion\Fonts` |
| Enabled services | `~/Library/LaunchAgents/dev.oku.<name>.plist` | `<config home>/systemd/user/oku-<name>.service`, and `oku-<name>.timer` for a job | a scheduled task `oku-<name>` |

`<data home>` is `$XDG_DATA_HOME`, else `~/.local/share`. `<config home>` is
`$XDG_CONFIG_HOME`, else `~/.config`.

With `system = true` they go to the machine-wide places:

| | macOS | Linux | Windows |
|---|---|---|---|
| Apps | `/Applications/` | `/usr/local/share/applications/oku-<name>.desktop` | `%ProgramData%\Microsoft\Windows\Start Menu\Programs\oku-<name>.lnk` |
| Fonts | `/Library/Fonts/` | `/usr/local/share/fonts/oku/` | `%SystemRoot%\Fonts\`, and a value under `HKLM\Software\Microsoft\Windows NT\CurrentVersion\Fonts` |
| Enabled services | `/Library/LaunchDaemons/dev.oku.<name>.plist` | `/etc/systemd/system/oku-<name>.service`, and `oku-<name>.timer` for a job | a scheduled task `oku-<name>` that runs as you, or as `SYSTEM` with `run_as = "root"` |
| Other service files | `/Library/Application Support/oku/services/`, `/Library/Logs/oku/<name>.log` | the system journal | `%ProgramData%\oku\services\`, `%ProgramData%\oku\logs\` |
| Shared store root | `/opt/oku` | `/opt/oku` | `%ProgramData%\oku` |

oku also writes:

- the paths of [`[files]`](oku-toml.md#files). A `link` points at your source.
  A `text` points at `<data>/oku/profiles/global/current/files/`, so moving
  `current` changes every such file in the same step. A `secret` points into
  `<data>/oku/secrets/`.
- the keys of the [settings tables](oku-toml.md#settings-tables)
- the keys that a [`merge`](oku-toml.md#merge-into-a-json-file) sets in a JSON
  file of an app

Before oku creates one of these, it records it in the ledger `exposed.toml`
with the package or list it came from. For a setting it also records the value
it had before. Only you can read the ledger, because such a value may come from
a private file.
`oku remove`, `oku rollback` and `oku sync` remove what the active generation
no longer has, and `oku self uninstall` removes everything in the ledger. oku
never overwrites a file that is not in its ledger.

The `oku` binary and its man pages are outside these directories too, and the
ledger does not record them. [`oku self man`](commands.md#oku-self-man) writes
the pages into `share/man/man1` beside the `bin` that holds `oku`, which is
`~/.local/share/man/man1` for `~/.local/bin/oku`. `man` looks there for the
pages of every program on `PATH`. `oku self uninstall` removes the binary and
the pages.

oku does not edit shell startup files, the system `PATH`, or anything else
outside these places.

## Environment variables

| Variable | Effect |
|---|---|
| `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_CACHE_HOME` | Move the three directories, see above. `XDG_CONFIG_HOME` also moves the age key file and `{{config}}`, and `XDG_DATA_HOME` moves `{{data}}`. |
| `APPDATA`, `LOCALAPPDATA` | The Windows defaults of the three directories, when the XDG variables are not set. |
| `HOME` | Your home directory, for the default directories and `{{home}}`. |
| `GITHUB_TOKEN`, `GH_ENTERPRISE_TOKEN`, `CODEBERG_TOKEN`, `GITEA_TOKEN`, `GITLAB_TOKEN`, `GITLAB_SERVER_TOKEN` | Tokens for forge APIs and downloads, each sent to its own host only. See [tokens per host](refs.md#tokens-per-host). |
| `SOPS_AGE_KEY_FILE` | The age key file for [secrets](oku-toml.md#secrets). Without it oku reads `sops/age/keys.txt` in your config directory: `~/.config/sops/age/keys.txt`, or `%APPDATA%\sops\age\keys.txt` on Windows. oku passes the same path to `sops`. |
| `OKU_PARALLEL` | How many packages `sync` and `update` install, and `outdated` looks up, at once. Default `16`. A number from 1 up, so `OKU_PARALLEL=1` installs one after another. |
| `OKU_HOST` | The host name that `when = { host = ... }` in a list matches, in place of the machine's own short host name. |
| `OKU_TRACE` | A file that oku appends a line to for each request and each wait, to show where a command spends its time. See [oku is slow](../troubleshooting.md#oku-is-slow). |
| `OKU_ENV` | Names the project's `oku.<env>.toml`, whose [`[env]`](oku-toml.md#okuenvtoml-and-okulocaltoml) the hook, `oku exec` and `oku env` apply over the `oku.toml`. |
| `NO_COLOR` | Any value turns colour off on a terminal. Glyphs, headers and wait lines stay. |
| `FORCE_COLOR` | Any value turns colour on for a pipe, such as a pager. |
| `COLUMNS` | The width under `FORCE_COLOR`. |
| `TERM` | `dumb` prints plain text, as in a pipe. |
| `SHELL` | The shell `oku shell` starts. |
| `PATH` | Where oku looks for `git`, `gh`, `sops` and build `needs`, and what `oku which` and `oku doctor` check. |
| `RUSTUP_HOME`, `RUSTUP_TOOLCHAIN` | Passed to a build that needs `cargo` or `rustc` from rustup. `RUSTUP_HOME` defaults to `~/.rustup`. |

oku sets these for others:

| Variable | Set in |
|---|---|
| `OKU_SHELL`, `OKU_SHELL_PATH` | The shell of `oku shell`, to the refs it holds and the directories it put on `PATH`. |
| `OKU_PREFIX`, `OKU_SRC`, `OKU_JOBS` | A build's steps, see the [manifest reference](manifest.md). |
| `GIT_TERMINAL_PROMPT=0` | Every `git` oku runs. |
| `GIT_SSH_COMMAND` | Every `git` oku runs, as your ssh command with `-o BatchMode=yes`, unless `GIT_SSH` is set or the command is not OpenSSH. |
| `OKU_PROJECT` | Your shell, by the hook, while a project applies, and the command of `oku exec` in a project. It holds the project's directory, for a prompt to show. |
| `OKU_HOOK_ADDED`, `OKU_HOOK_CHANGED`, `OKU_HOOK_HINT` | Your shell, by the hook, to undo what it applied. The old values stay in `_oku_hook_saved`, a shell variable the hook does not export. The hook removes `OKU_HOOK_SAVED`, `OKU_HOOK_PATH` and `OKU_HOOK_KEYS`, the state of an older oku. |

The install scripts read `OKU_INSTALL_DIR` and `OKU_VERSION`, see
[Getting started](../getting-started.md), and `OKU_REQUIRE_SIGNATURE`, see
[Self update signatures](security.md#self-update-signatures).

## How a change applies

`add`, `remove`, `sync`, `update` and `rollback` work in two parts.

1. oku checks everything it can before it moves `current` or sets up anything.
   It downloads, verifies and builds into the store, and builds the new
   generation beside the active one. It decrypts secrets in memory, and checks
   that no app, font or file would overwrite one that oku did not write. A
   failure here leaves the active generation, files and settings as they were.
2. oku writes `pending.toml`, moves `current`, sets up apps, fonts, services,
   files and settings, writes `oku.toml` and `oku.lock`, and deletes
   `pending.toml`. When a step fails, oku undoes the steps before it, deletes
   the new generation and prints the error of the step that failed.

`pending.toml` holds the two generation numbers and the text of `oku.toml` and
`oku.lock` from before. Ctrl-C during step 2 does not stop oku halfway. It
finishes or undoes the change first. When an oku process is killed halfway, the
next of these commands finds the file, puts the machine back first, and prints:

```
the last change did not finish, so oku put generation 4 back
```

When you edited `oku.toml` or `oku.lock` since, it leaves the file as it is and
says so. It restores the file only when oku was killed while it wrote it:

```
~/.config/oku/oku.toml changed since the last change started, so oku left it as it is
```

`oku gc` refuses to run until that has happened. When oku cannot undo a step,
for example because the service manager refuses, it says which one and keeps
`pending.toml`, and `oku doctor` reports it until a later command succeeds.

No OS offers one atomic step that covers files, services and the list
together, so oku does not promise one. It checks first and undoes on failure.

oku builds a generation under `.tmp-gen-<n>` and renames it when it is
complete. To delete a store path, a generation or the links of a set of
packages, oku first renames it to a `.tmp-` name. A killed oku therefore leaves
nothing half done under a name that oku would use. `oku gc` deletes what it
left. On Windows a running program can keep a store path from moving aside.
oku then deletes its `oku-meta.toml` first, and never uses a store path without
one.

## One change at a time

Only one oku process changes the machine at a time. Before it changes
anything, each of these commands takes a lock on `busy`:

- `add`, `remove`, `sync`, `update`, `rollback`, `gc` and `verify`
- `allow` and `deny`
- `source add`, `source remove`, `cache add`, `cache remove`, `cache push`,
  `key generate`, `key trust` and `key revoke`
- `self uninstall`, and `shell` and `run` while they install

A second command from that list waits for the first, and says which process it
waits for:

```
waiting for oku process 4312 to finish
```

Commands that only read, such as `list`, `generations` and `doctor`, never
wait. The OS releases the lock when the process ends, so a killed oku leaves no
stale lock.

## The cache

Deleting the cache directory is safe. oku downloads again when it needs to.
`oku gc` leaves the cache alone. `oku gc --cache` deletes the downloads that no
kept store path was made from and those that no install has used for two days.
It also deletes the API answers that no command has read for 30 days. See
[`oku gc`](commands.md#oku-gc).

An API answer holds the host's ETag, so the next lookup asks the host whether
anything changed, and downloads the whole list again only when it did. A
manifest at a full commit SHA cannot change, so oku reads it from the cache
and asks the host nothing. Reading
an answer sets the time on its file, which is the age `oku gc --cache` goes by.
An answer that an older oku kept in another format costs one request to fetch
again.

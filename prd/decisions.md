# Decisions

Each entry: the choice, then why. Reopen one only with new information.

## D1. No registry, no bundled sources

oku resolves refs the user supplies. Why: package ownership lives in userland.
A default source would become a registry.

## D2. TOML manifests, fixed step types, no scripting language

Why: nix-like capability without a DSL. A closed set of primitives can be
validated by a JSON Schema and behaves the same on every OS.

## D3. Private store plus profiles, per-user by default

The store root defaults to the user's data dir. `oku setup --system` creates a
shared root (`/opt/oku`, `%ProgramData%\oku`) once, with elevation. Why: no
root for the common case, never fights the native package manager, rollback is
a link flip. The shared root exists because non-relocatable builds embed store
paths, so only machines with the same root can share them (D12).

## D4. `run` is a shell string with an explicit shell on Windows

`run = "..."` executes under `sh` on unix. A `run` step reachable on Windows
must set `shell` (`pwsh`, `cmd`, `sh`) or lint fails. Why: shell strings are
what authors already write. An explicit Windows shell stops a unix one-liner
from silently misbehaving there.

## D5. One manifest covers many versions

URLs are templated on `{{version}}`. Versions come from `value` or discovery
(`github-releases`, `git-tags`). Checksums come from inline `sha256`, from
`sha256_url`, or are trusted on first use and pinned in the lock. The same
holds for the source archive of a build, so a source build follows upstream
like an artifact does. Why: one file per version puts a nixpkgs-sized burden on
owners. The lock carries the strictness instead.

## D6. Deps form a closure of store paths, so no solver exists

A dep is a ref with an optional version constraint. Each package resolves its
own deps and the lock pins the whole closure. Dependents reference deps by
store path and deps are never linked into a profile. Two packages may
therefore use different versions of the same dep. Why: version conflicts only
exist when everything shares one prefix. Without a shared prefix there is
nothing to solve, which is how nix avoids a solver too.

## D7. oku owns the link environment

For each dep, oku sets `PKG_CONFIG_PATH`, `CPATH`, `LIBRARY_PATH`,
`CMAKE_PREFIX_PATH` and rpath linker flags pointing at the dep's store path.
On Windows, shims prepend dep `bin` dirs to the process PATH for DLL lookup.
oku never rewrites binaries after the build. A package whose output embeds no
store path declares `relocatable = true`. Why: this is the part every manifest
would otherwise reinvent badly, and it is what makes source builds with
shared libraries work at all.

## D8. Global and per-project lists

The nearest `oku.toml` walking up from the working directory is the project
list. `<config>/oku/oku.toml` is the global list. Project profiles activate
through `oku hook <shell>`. `oku env` prints the same exports for direnv
users. Why: the store makes per-project profiles nearly free.

## D9. Activation never installs and never runs untrusted input

The hook only edits the environment, and only for an allowed `oku.toml` whose
profile matches its lock. Anything else prints a one-line hint. Why: a `cd`
must not download or execute code. This is direnv's trust model.

## D10. Trust is pinned by hash and by key

The lock pins manifest hash, git commit and artifact checksums. `sync` stops
on a mismatch until `update`. A manifest may declare a signing key. The lock
pins that key on first use, and a key change needs explicit approval.
Manifests with `run` steps need approval once per manifest hash. Why: with no
registry to vouch for content, the lock and the user's approval are the only
trust roots.

## D11. Builds are sandboxed, network only where output is hashed

Build steps run with no network and see only the source, deps, `needs` tools
and `{{prefix}}`. Network is available to `fetch` steps (sha256 required) and
`vendor` steps (output hash pinned in the lock). `network = true` on a `run`
step is an escape hatch that marks the package impure: shown in the approval
prompt and never pushed to a cache. Mechanism: user namespaces on Linux,
sandbox-exec on macOS. Windows has no equivalent, so it gets the scrubbed
environment only and `oku doctor` says so. Why: "same input, same machine" is
false if a build can read the host or the network at will.

## D12. Build cache is decentralized and signed

A cache is any static HTTP host or local directory the user lists. Entries are
keyed by store hash and signed. oku substitutes from a cache only when the
signer is in the user's trusted keys. Relocatable packages are shareable by
anyone. Non-relocatable ones are keyed with the store root. oku runs no cache
of its own. Why: source builds are slow, and a team or a developer should be
able to serve prebuilt results without oku becoming a registry.

## D13. Inferred manifests

`oku add github:owner/repo` with no manifest in the repo infers one from
release assets by matching os, arch and libc in asset names. oku prints the
inferred manifest, and the lock pins it. `oku manifest init --from` writes the
same inference to a file for the developer to commit. Why: the strongest form
of "publish once" is "publish nothing new".

When several assets fit one platform, oku takes the command line build. It
skips a name with `desktop`, `app`, `gui`, `dmg`, `installer`, `setup` or
`.app.`, prefers a tar archive over a zip, then the smaller asset when the
host reports sizes, then the shorter name. For the checksum file it takes
`<asset>.sha256`, else the shared file that names the asset's OS and arch,
then one that names its OS or arch alone, then a generic file such as
`checksums.txt`, and never one that names another platform. Why: a repo that
ships a desktop app beside its CLI (sst/opencode) or one checksum file per OS
(stripe/stripe-cli) is common, and a wrong pick fails at install with a
checksum that lists no such file or an archive with no program in it. When an
install from a manifest inferred in the same run fails, the error ends with
that manifest, because the user never saw it and cannot tell what oku tried
otherwise.

## D14. Output kinds beyond bin

`app`, `font`, `service` and `[env]` are first-class. Apps and fonts are
exposed in the OS's per-user locations and tracked per generation. Services
map one definition onto launchd, systemd and the Windows task scheduler, user
scope by default. System scope needs `--system` and an explicit elevation
prompt. Why: these are the reasons people still need casks, font taps and
`brew services`.

## D15. Lists compose

`oku.toml` supports `include = [refs]` and a `when` selector on any entry. The
lock pins included lists by hash. `oku sync <ref>` bootstraps from a remote
list. Why: one personal repo can describe a mac laptop, a linux server and a
windows desktop, and a new machine is one command.

## D17. Everything oku writes is either in its own dirs or in a ledger

Files oku places outside its config, data, cache and shared-root directories
(apps, fonts, service units, launcher entries, the files of `[files]`) and the
settings it changes (D62) are recorded in `<data>/oku/exposed.toml` at the
moment they are written. oku writes only targets the list names. It never
edits a file it did not place, so it never edits a shell rc file or the system
PATH. The hook line is printed for the user to add. `oku self uninstall` replays the ledger in reverse, stops and
unregisters services, deletes oku's directories and then its own binary. Why:
uninstall is only easy if nothing was scattered in the first place. nix's
hard uninstall (volumes, daemon users, rc edits) is the counterexample. A
plain TOML ledger also means a person can finish the job by hand if the
binary is already gone.

## D18. A machine adopts a published list by including it

`oku sync <ref>` writes a global `oku.toml` that holds `include = ["<ref>"]`
and an `oku.lock` that starts from the lock beside the list. It does not copy
the list. It refuses when the global list already has content. Why: a copy
stops matching the repo as soon as either side changes. With an include, the
published list decides what every machine installs, and `oku update` picks up
what it gained or lost. Because the command refuses to overwrite, it cannot
delete a user's list.

Known limit: the published lock is read once, at adoption. A later `oku update`
on that machine resolves fresh and can install newer versions than the
published lock. Machines that must stay on one lock share the config directory
through git instead.

## D19. oku uses only the lock beside the user's own list

oku uses the `oku.lock` beside the user's own `oku.toml`. It pins every
included list from a URL or a repo by commit and sha256, and ignores a lock
beside an included list. oku does not pin a list that is a file on this
machine. It is the user's own file, like `oku.toml`, and a user who splits
their list into files must be able to edit one and sync. `oku update` with no names reads includes fresh. `oku update <name>`
keeps includes pinned. Why: one lock per machine records everything that
machine installed in one file. Updating a single package must not add or drop
other packages as a side effect.

## D20. oku.toml is edited as text, oku.lock is rewritten whole

`add` and `remove` change one line of `oku.toml` and leave comments, ordering
and other tables unchanged. `oku.lock` is regenerated with packages sorted by
name. Why: the user writes the list and oku writes the lock. Stable lock bytes
keep diffs small. A package written as a `[packages.<name>]` table is read but
never edited.

## D21. github refs use https, git+ refs use git

A `github:` ref resolves the default branch to a commit through the GitHub API
and reads files at that commit from raw.githubusercontent.com. A `git+` ref
shells out to `git` for a depth-1 fetch. Why: a fresh machine may have no git,
and `github:` is the common case. Other hosts share no HTTP API, so `git` is
the only portable way to read them.

Revisited 2026-10-05. `codeberg:`, `gitea:` and `gitlab:` refs came later and
read their hosts through each forge's own API, as `github:` does, and D102 does
the same for a git version source on a host oku knows. `git+` refs still run
`git` for any other host.

## D22. Rollback restores the lock and never edits the list

Each generation stores a copy of `oku.lock`. `oku rollback` switches the
`current` link and writes that copy back. It writes no new generation, so
later generations stay reachable by number. It does not edit `oku.toml`, and
it prints a notice when the list names a package the generation lacks. Why: a
rollback that only switched the profile would be undone by the next `sync`,
because the lock would still hold the newer versions. The list is the user's
file, so oku reports the disagreement and leaves the edit to them.

Revisited 2026-09-25, and kept. Rollback is the machine's emergency undo. It
needs no list and no network, and it lasts until the next `sync`. Git undoes
the list. We weighed two other designs and dropped both. The first saved
`oku.toml` in each generation and wrote it back on rollback. Most users keep
the list in git, some share it with other machines, and git already undoes it,
so oku should not edit it. The second made `sync` ask before it goes past a
rollback. That is one more state for the user to learn, and `git revert` then
`sync` already does the job. A change after a rollback builds on the active
generation, `from <n>` shows the fork, and generation numbers only go up, as
in Nix.

Revisited 2026-10-10. A plain rollback goes to the generation the active one
replaced, and to the one numbered before only when gc deleted it. Why: after a
fork the generation numbered before belongs to the line the user left, so
undoing one change also undid or redid others.

## D23. gc deletes only unused store paths, and only --keep deletes generations

`oku gc` deletes only store paths that no generation uses. Generations are
deleted only by `--keep N`, which keeps the newest N and the active one. Why:
every generation stays a working rollback target until the user says
otherwise. A gc that deleted generations by default would remove rollback
targets without the user asking.

Revisited 2026-10-05. `--older-than` is a second way to ask. It deletes the
generations older than an age, and keeps the one that was active then. D100
removes the profile of a project that is gone. Plain `gc` still deletes no
generation.

Revisited 2026-12-24. `[gc]` in `config.toml` is a third way to ask, with
`keep` and `older_than`. On one machine, 82 of 97 GiB belonged only to old
generations. oku has no default for either key, so a plain `gc` without `[gc]`
still deletes no generation. The keys are in `config.toml` and not in `oku.toml`,
since gc covers every profile of the machine, and the list of a project must not
delete the generations of another. A flag replaces both keys, so `--keep 2`
keeps two generations whatever the file says.

## D24. Versions are ordered by their numbers, and the tag is kept

Discovered tags become versions by cutting `strip_prefix`. A tag that then
does not start with a digit is ignored. Versions compare by dot-separated
numbers, and a `-` suffix sorts before the same version without one. Two
suffixes compare piece by piece, with a number as a number, because some
projects count their releases there, such as ImageMagick 7.1.2-31. GitHub
drafts and prereleases are skipped. A version with a prerelease word in it, such
as Go's 1.27rc1, sorts behind every release, because a tag list has no
prerelease flag. The lock stores the tag beside the version,
and `{{tag}}` expands to it. Why: many upstream tags are not valid semver, so a
strict parser would reject real projects. Release URLs often contain the tag
and the version in different places, and keeping the tag in the lock lets
`sync` build the URL without asking upstream again.

## D25. An inferred manifest is announced, installed without a prompt, and stored

`oku add github:owner/repo` on a repo with no manifest says that it inferred
one and installs from it without asking. `--verbose` prints the manifest. The
lock stores the full manifest text. `sync` installs from that text and never
infers. Only `update` infers again. Why: a prompt would break scripted
installs. The manifest is long and most users never read it, so one line says
it exists, and `--verbose` or `oku.lock` shows it. Inference is a heuristic
that will change between oku versions, so re-running it on another machine
could give a different manifest for the same lock. Storing the text keeps
"same input, same machine" true.

## D26. An alias expands before it reaches a list

`oku add core/ripgrep` writes the full ref to `oku.toml` and `oku.lock`. Lists
never hold aliases. A path that exists is used before an alias. Why: aliases
live in one user's `config.toml`. A published list that held them would fail on
every machine that lacks the same alias, which breaks `oku sync <list-ref>`.

## D27. add is lenient about keys, lint is strict

`oku add` ignores manifest keys it does not know. `oku manifest lint` decodes
against the whole schema and rejects them. Why: a manifest written for a newer
oku must still install on an older one. The author is the person who can fix a
misspelt key, so the strict check is a command the author runs. The install
warns of each key it left out, so a user sees the typo too (B525).

## D28. A build installs straight into its final store path

`{{prefix}}` is the final store path, and a build writes into it directly. The
source is unpacked in a temporary directory outside the store. oku writes
`oku-meta.toml` last, and a store path without it is a crashed build that oku
deletes before it builds again. Why: build systems write the install prefix
into the files they produce, so building elsewhere and renaming would leave
wrong paths inside the package. Artifacts keep the unpack-then-rename install,
because no file inside them contains its path.

## D29. Approval is per manifest hash and per machine

Before the first build of a manifest with `run` steps for the host, oku shows
the commands and asks. The answer is stored by manifest sha256 in
`<data>/oku/trust/approvals.toml`. Without a terminal oku refuses unless `--yes`
is passed. A dep that builds asks for itself. `sync` on a new machine asks
again. Why: a changed manifest is different code, so it needs a new answer. An
approval stored in a published lock would let one person approve commands for
everyone who adopts the list. The executor and the prompt were merged in one
change so that no commit on main runs manifest commands unasked.

## D30. Each package pins its own deps, nested in the lock

The lock stores deps as `[[package.dep]]` under the package that needs them,
recursively. Generations record each package's closure of store paths, and gc
treats those as used. Why: D6 lets two packages use different versions of one
dep, so a flat list keyed by name cannot hold them. Nesting also makes
`oku update <name>` re-resolve exactly that package's deps and nothing else.

## D31. Runtime library lookup comes from the linker, not from rewriting

On Linux oku sets `LD_RUN_PATH` to the deps' lib directories, and the GNU linker
records them in what it links. On macOS a shared library must record its own
absolute install name, which build systems do when given `{{prefix}}`. oku
never edits a binary after the build. Why: this refines D7. The linker reads
`LD_RUN_PATH` itself, while `LDFLAGS` only works when the build system passes
it on. Rewriting a binary after the build can corrupt it, and an absolute
install name is already what a correct macOS library has.

Known limit: the GNU linker ignores `LD_RUN_PATH` when the build passes its own
`-rpath`. Such a build adds the dep paths itself with `{{dep.<name>.prefix}}`.

macOS ships libraries such as zlib with headers and no pkg-config file. In a
build on macOS oku writes one for each of them, last on `PKG_CONFIG_PATH`, with
the version from the SDK on the machine. Why: the pkg-config file of libpng,
freetype or libtiff says `Requires: zlib`, and without a `zlib.pc` every
configure script that asks pkg-config for them reports them missing. A manifest
that wrote those files itself would carry the versions of one SDK.

## D32. The build environment is scrubbed before the sandbox exists

A `run` step gets `PATH` with the deps' `bin`, the directories of the `needs`
tools, then `/usr/bin` and `/bin`, a temporary `HOME` and `TMPDIR`, the link
environment, oku's variables and the step's `env`. Why: it makes a missing
`needs` entry fail on the author's machine instead of the user's. `/usr/bin`
and `/bin` stay because `sh`, `make` and the system compiler driver are there
on most hosts. Step 6 replaces this with the sandbox and revisits B54.

## D33. Manifest commands are sandboxed, and a host with no sandbox still builds

`run` and `vendor` steps run in the sandbox. `source`, `fetch` and artifact
downloads are made by oku itself, outside it, and checked against a digest.
macOS uses a `sandbox-exec` profile that denies the network, file contents and
directory listings under the home directory, and every write outside the
build's own directories. Linux uses user, mount and network namespaces, and a
hidden `oku sandbox-init` command that mounts a tmpfs over the home directory
and binds the store and tool directories back. The step runs as the real
user with no capabilities (D118). Where no sandbox exists, oku builds with the scrubbed
environment and prints a warning that names the reason. Why: the user already
approved the commands, so refusing to build would only make oku unusable in
containers and on Windows. The warning tells the user that the build had fewer
protections. This completes D11 and replaces the interim state in D32, except
that `/usr/bin` and `/bin` stay on `PATH`.

The Linux sandbox makes every mount read-only, then binds the build's own
directories back writable, with `mount_setattr` or, before Linux 5.12, one
remount per mount. It mounts empty tmpfs over `/run/user` and `/tmp/.X11-unix`
and gives the build its own `/dev/shm`. The macOS profile denies Apple Events,
LaunchServices and running `launchctl`. Why: a build that can write to the
store can change the programs of other packages, and a build that can reach
the user's D-Bus, X server or LaunchServices can start a program outside the
sandbox.

Known limit: the sandbox limits a malicious build and does not contain it. A
program that talks to launchd over XPC on macOS can still start a program
outside it. On Linux, the `/dev/null` mounts over the host's sockets and
Landlock now block those (B493).

## D34. Vendor output is pinned per platform and checked after the build

A `vendor` step runs the language's own tool with the network on, and oku
hashes the directory it fills. The lock pins one digest per platform. `sync`
runs the vendor steps again, and a different digest deletes the package and
fails. `update` accepts the new digest. A vendor step needs approval and does
not make the package impure. Why: what `pip` and `npm` download depends on the
platform. The check runs after the build because the vendored files decide what
was compiled, so a package built from other files must not be kept. Checked
output is what separates a vendor step from `network = true`, which oku cannot
check.

## D35. A build may read rustup files in the home directory, and nothing else

When a build needs `cargo` or `rustc` and a rustup directory exists, oku passes
`RUSTUP_HOME` and `RUSTUP_TOOLCHAIN` through and makes that directory readable
in the sandbox. `CARGO_HOME` stays in the build's temporary home. Why: rustup is
the installer the Rust project recommends. It makes `cargo` a proxy whose
toolchain is in `~/.rustup`, which the sandbox hides, so without this a Rust
build fails for those users. The general
answer is a toolchain package as a dep, and this exception exists until such
packages are common.

## D36. manifest test uses a throwaway store and the real cache

`oku manifest test` installs into a temporary data directory and deletes it
afterwards. It shares the user's download cache. It tests the platform it runs
on. Why: the author's store, profile, list and lock must not change. The cache
is content-addressed, so sharing it cannot change a result and saves downloads.

## D37. A project is the nearest oku.toml, and oku says when it uses one

Commands that read or change a list use the nearest `oku.toml` at or above the
working directory. The config directory holds the global list and is never a
project. `--global` overrides. A project profile is named from a hash of the
project's path, and the store, cache, sources and build approvals stay shared.
oku prints `project <dir>` on stderr whenever it acts on one.
`oku sync <list-ref>` is refused inside a project. Why: git and direnv find
their root the same way, so users already expect it. The stderr line exists
because the same command now changes different files depending on where it
runs, and a user must be able to see which. Adoption writes the global list,
so oku refuses it inside a project.

## D38. The hook keeps its own state and reads only the generation

The hook stores what it applied in `OKU_HOOK_PATH`, `OKU_HOOK_KEYS` and
`OKU_HOOK_HINT`, and each run undoes exactly that before it applies what holds
now. A hint is printed once per reason. Each package's expanded `[env]` is
stored in the generation, and "behind its lock" is a byte comparison between
`oku.lock` and the copy in the active generation. Why: D9 forbids the hook from
installing, using the network or running manifest code, so everything it needs
must already be on disk in a form it can read without a manifest. Keeping state
in the environment lets the hook undo exactly what it applied, including after
the project's packages changed while the user was inside it.

## D39. An allow belongs to one oku.toml content

`oku allow` records the project directory and the sha256 of its `oku.toml`. Any
edit, including one that arrives by `git pull`, stops the hook until the user
allows again. Why: the allow exists because a cloned repo could put its own
`make` or `git` ahead of the user's. An allow that stayed valid after edits
would let a later commit do that to someone who only approved the first
version.

## D40. A package's [env] cannot set variables that control other programs

`[env]` may not set `PATH`, `HOME`, `SHELL`, `USER`, `IFS`, `ENV`, `BASH_ENV`,
`PS1`, `PROMPT_COMMAND`, or any name that starts with `LD_`, `DYLD_` or `OKU_`.
When two packages set one variable, the package whose name sorts last is used,
and a project package is used over a global one. Why: installing a prebuilt
package needs no approval, so its `[env]` must not be a way to run code in every
shell the user opens.

## D16. Installers are unpacked, never executed

oku understands tar, zip, 7z, dmg, pkg, msi, deb, rpm and AppImage. It reads
7z, deb and rpm in Go, so they unpack on any OS. It reads dmg and pkg with
`hdiutil` and `pkgutil`, so those unpack on macOS only, and msi with `msiexec`
on Windows only (D52). Why: running a vendor installer writes outside the store,
needs root, and cannot be rolled back.

## D41. One ledger, made to match the active generation

Every file oku writes outside its directories is in `<data>/oku/exposed.toml`,
written before the file exists. The ledger is not part of a generation. A
generation records packages, and oku derives the wanted files from the active
one and syncs the ledger to it. Each kind has a handler: apps and fonts are
copies, a service goes through the service manager. Why: one file is what
`self uninstall` replays, and a derived ledger cannot disagree with the
generation after a crash. Only the global profile exposes anything, because an
app, a font, a service, a file in the home directory or a setting is visible
to the whole account, not to one directory. A project list that holds
`[files]` or a settings table is an error, because a cloned repo must not
write into the home directory.

oku copies apps and fonts. Finder, Spotlight and the font services do not treat
a symlink into the store as installed.

## D42. A service that is not enabled is installed and stopped

Installing a package never starts its service. `service = true` on the list
entry runs it now and at login. On macOS a service that is not enabled keeps its
plist in `<data>/oku/services`, because launchd loads everything in
`~/Library/LaunchAgents` at login. `oku service start` and `stop` last for the
session. Why: a user does not expect a daemon to start because a package
arrived as a dep, and the list is the one place that says what runs.

A service of the user gets the `bin` of the global profile first on its `PATH`,
and its `args` and `env` expand the locations of D60. Why: a service manager
starts a program with a bare `PATH`, and a manifest cannot know the user's home
directory. A hotkey daemon that calls another installed program by name would
otherwise need the full store path in its config.

## D43. System scope is in the list, and only a flag elevates

`system = true` on a list entry puts that package's apps, fonts and services in
system scope. `--system` on `add`, `sync`, `update` and the `oku service`
actions is the only thing that makes oku call `sudo`. Without it oku leaves
system scope unchanged and lists what is pending, also on `remove` and
`rollback`. Why: the list must describe the whole machine, and a sync from a
script must never stop at a password prompt.

oku elevates one file at a time by running the hidden `oku system-apply` through
`sudo`. That command refuses a target outside the system directories. Why: the
ledger records each file before it exists, and the part that runs as root stays
small. When oku runs as root it does not call `sudo`.

## D44. The shared root belongs to the user

`oku setup --system` creates `/opt/oku` with `sudo` and makes the current user
its owner. It is the only elevated step, and `store_root` in `config.toml`
records it. Profiles, the ledger and approvals stay in the data directory.
Packages already installed stay in the old store until `sync` installs them
under the new root, and `gc` covers both stores. Why: a root-owned store would
make every install need `sudo`, and D3 wants the shared root only for
equal store paths across machines, not for sharing between users.

## D45. Declining elevation on uninstall still removes user scope

`self uninstall` asks one second question for everything that needs `sudo`.
After a no it removes user scope, empties the shared root, which the user owns,
and prints the `sudo` commands for what is left. `--yes` alone counts as no.
Why: uninstall must not fail half way because the user cannot enter a password,
and oku is gone afterwards, so the printed commands are the only way left.

## D46. A cache entry is one signed archive named after the store path

An entry is `<store name>.tar.zst` beside `<store name>.tar.zst.minisig`, in a
directory or on a static http(s) host. The archive's top directory is the store
name, so a signed entry cannot be served under another package's name. Entries
carry no owner and no file times. Why: a cache must work from any file host
with no server code, and minisign signatures verify with a tool that already
exists.

`oku cache push` writes into a directory and never uploads. It skips packages
that are plain downloads and refuses impure ones. The secret key is
`<config>/oku/signing.key` and has no password. Why: upload differs per host,
and a push must run in CI without a prompt.

## D47. The store hash of a build is the same on every machine that can share it

A build's hash covers the manifest, version, platform and the store names of
its deps, not their absolute paths. It also covers the store root unless the
manifest says `relocatable = true`. Why: two machines must compute the same
store name before one can use the other's build, and a build that can contain
its own path must never match a machine with another root. B88 follows from
the hash and needs no check at substitution time.

## D48. A trusted cache entry needs no build approval

oku looks in the caches before it asks for approval, for the package and for
each dep. An entry from a trusted key installs without the approval prompt, and
the lock records it as a build. An entry that oku cannot trust is ignored with
a note, and the package builds locally. Why: approval protects against running
a manifest's commands, and substitution runs none. Trusting a key grants more
than an approval does, because oku installs whatever that key signed.

## D49. A signing key covers artifacts, and the lock pins the first one seen

The signature of an artifact is at its URL with `.minisig` appended. oku accepts
the hashed and the legacy kind of minisign signature. The lock pins the key at
the first install. After that oku refuses a manifest with another key, or with
none, on `add`, `sync` and `update` until `--accept-key`. A signed artifact
without a sha256 is not trust on first use. Why: with no registry, the first
install is the only point where oku can learn a developer's key, and after it a
changed key is what someone who took over the repo would publish. Build sources
are outside the key and rely on the sha256 of their `fetch` steps.

## D50. Windows is tested on a CI runner, with a live script

There is no Windows machine to test on, so `.github/scripts/live-windows.ps1`
runs the real `oku.exe` on a GitHub Actions `windows-latest` runner against real
GitHub releases. A pull request runs it only when it changes Windows code, and
every change runs it on `main` after the merge. It takes about ten minutes, and
on every pull request it held up each merge. The Go test suite skips on Windows, because its fixtures
are shell scripts. Why: code that only cross-compiles for
Windows has never run, and the first three runs each found a bug that no other
machine could show. The same CI found two bugs on Linux amd64 that an arm64 Mac
hid.

## D51. A Windows profile uses junctions, hard links and shims

A normal Windows user may create a symlink only in developer mode. So `current`
is a directory junction, a program in `bin` is a shim, and any other file is a
hard link, or a copy across volumes. A shim is a copy of `oku.exe` under the
program's name beside a `<name>.shim` file. oku checks for that file before
anything else, runs the program it names with the same arguments and stdio, puts
the `bin` of each dep at the front of `PATH` for DLL lookup (D7), and exits with
the program's code. Why: oku ships one binary and needs only a normal user's
rights. Scoop works the same way.

Shims are hard links to one copy of oku in `<data>\oku\shims`, not to `oku.exe`.
Why: Windows refuses to delete any link to a running program, and `gc` deletes
shims while oku runs. A junction cannot be replaced by a rename, so switching
generations on Windows has a moment without `current`. On unix it is one rename.

## D52. An .msi is unpacked with msiexec /a

oku recognises an `.msi` by its OLE header and runs the administrative install,
which copies the files out and skips the install sequence. It is Windows only,
as dmg and pkg are macOS only (D16). Why: a parser for the format in Go is a
large dependency for one OS, and `msiexec /a` is the tool Windows provides for
this. An `.msi` can define actions for the administrative install itself, and
those run. The docs say so.

## D53. Windows uninstall renames the running binary

Windows refuses to delete a running program but lets it be renamed. `self
uninstall` renames `oku.exe` to `oku.exe.uninstalled` and starts a detached
`cmd` that deletes it about four seconds later. B101 holds for the path of
`oku.exe` when the command returns, and for the last file a few seconds after.

## D54. A Windows service is a scheduled task with an oku wrapper

A user service is a task named `oku-<name>` that runs as the user with the least
rights. Enabled means a logon trigger. A task can neither set environment
variables nor redirect output, so it starts the hidden `oku service-run`, which
reads the stored definition, opens the log, and runs the program without a
window inside a job object with kill-on-close. Why: `schtasks /End` kills only
the task's own process, and without the job a stopped service keeps running.
The wrapper exits when the service's program exits, so D14's "no oku daemon"
still holds. Task Scheduler restarts only after a failure, so `always` behaves
like `on-failure`.

A system service is the same task, run as the `SYSTEM` account with a boot
trigger. D14 said "Windows service". A Windows service has to implement the
service control protocol, which a package's program does not, and a task from
boot with no user logged on gives the same result with the code that user
services already test. Windows has no `sudo`, so an elevated oku does the
privileged step directly, and otherwise starts it through the consent prompt.
The change goes through a file, because that prompt does not keep the quotes of
an argument.

## D55. The sandbox probe runs the real setup

The Linux sandbox probe created the namespaces and took that as a yes. Ubuntu
24.04 allows that and then denies every mount, so every build failed there. The
probe now runs the real sandbox setup with a command that does nothing. Why:
creating the namespaces succeeds on hosts where the setup then fails, so only
the setup itself shows whether a host can sandbox.

## D56. One hook line is the whole shell setup

`oku hook <shell>` puts the directory of `oku` and the global profile's `bin` on
`PATH`, loads the completions under the profile's `share/completions` and the
ones of `oku` itself, and applies projects. The line in the startup file names
`oku` by its full path, written with `$HOME`, and does nothing when that file is
gone. The installer, `oku add` and `oku doctor` print the line together with the
file it goes into, and the installer also prints a command that appends it. oku still
edits no startup file itself (B93). Why: the first install on a fresh Mac ended
with "add ~/.local/bin to PATH" and nothing more. The user then needed a second
`PATH` entry for installed programs and a third line for projects, and a line
that calls `oku` by name cannot work before `oku` is on `PATH`.

## D57. A moving tag is a version source, and each build is its own version

`[version] from = "github-releases"` takes `tag = "nightly"`. oku then reads
that one release instead of listing releases, and accepts it when it is a
prerelease. A draft fails. `tag` excludes `strip_prefix`, and `git-tags` does
not take it.

The version is `<date>-<commit>`, such as `2026.09.20-a73243f`. Both come from
the commit the tag points at, read from `GET /repos/<repo>/commits/<tag>`. The
date is its committer date in UTC, and the commit is the first seven characters
of its hash. One commit therefore has one version. The release's
`published_at` cannot give the date. `gh release edit` leaves it at the first
publish, and neru and oku update their nightly release with that command.
`{{tag}}` expands to `nightly` and `{{version}}` to the version. The lock
stores the full commit as `tag_commit`.

When the manifest gives no `sha256` and no `sha256_url`, oku uses the `digest`
that the GitHub API reports for the asset whose download URL equals the
artifact's `url`. An asset without a digest falls back to trust on first use.

`update` moves the package when the tag's commit differs from `tag_commit`. The
URL stays the same, and the old digest no longer applies because the version
changed. `sync` with a locked version asks upstream only when it has to
download, which is when the store path is missing or the platform has no lock
entry. It then fails when the tag's commit is not `tag_commit`, and names
`oku update <name>`.
`add <ref>@<version>` succeeds only while upstream is at that version. A
`[build]` whose `source.git` clones `{{tag}}` fails when the clone is not at
`tag_commit`.

Why: D24 drops `nightly` on purpose, because it is no version. But a nightly
under a fixed `value` has one version for ever, so the lock pins the first
digest and every later download fails, and `update` has nothing to move. Making
each build a version keeps the rest unchanged. The store path differs per
build, `rollback` returns to yesterday's build with no download, and `gc`
decides how long old builds stay. The date sorts builds for a dep constraint,
and the commit tells two builds of one day apart. The API digest gives a
checked download for projects like neovim that publish no checksum file.

Upstream deletes the old build when the tag moves, so a lock that pins a
moving tag restores on another machine only until then. A build cache does not help, because `cache push` skips plain downloads
(D46). oku fails there with the reason instead of installing a newer build
under the old version.

Out of scope: inferring a manifest for `github:owner/repo@nightly`, moving
tags on `git-tags`, and moving branches.

## D58. oku's own nightly is a signed prerelease that only a flag selects

Every push to `main` replaces the files of the prerelease `nightly` and then
moves the tag with that name. The files come first, so that the files a reader
gets are from the commit the tag points at. The release key signs them like a
release. The binaries report `nightly-<timestamp>-<commit>`.
`oku self update --nightly` reads that release and compares its commit with the end of the running version.
It refuses a release that upstream made from a branch, because oku cannot tell
from a branch name which commit the files are from.
`oku self update` without the flag takes the newest release, also from a
nightly binary. The install scripts need no change, because `OKU_VERSION`
already names any tag.

Why: testing a change on a real machine needed a release, and release-please
makes one only from a version bump. A prerelease stays out of
`releases/latest`, so no user gets a nightly without asking. `self update`
could not install an unsigned nightly, and a second key would be one more
secret to rotate. The cost is that the release key now signs every commit on
`main`. Before, it signed releases only.

## D59. oku checks a change first, and reverts it when it fails

`add`, `remove`, `sync`, `update` and `rollback` run in two parts. The plan
changes nothing a user can see. It resolves, downloads, verifies and builds
into the store, renders every template into the new generation, checks each
target for a file oku does not own, reads the current value of each setting
and checks its type. A failure there stops the command with the machine
unchanged. The store and the cache may have gained entries that nothing uses,
and `gc` deletes them.

The apply writes `<data>/oku/pending.toml` with the numbers of the active and
the new generation, switches `current`, makes the ledger match the new
generation, writes `oku.lock` and deletes `pending.toml`. `current` comes
first, because the target of a file with content points through it (D60). When
a step fails oku makes the ledger match the old generation again, deletes the
new one and leaves the lock as it was. It then reports the first error. A
command that finds `pending.toml` does that revert before anything else, and
says so. When a revert step fails too, oku stops, names what is left and keeps
`pending.toml`, and `oku doctor` reports it. `pending.toml` also holds the
lists as the change found them, and marks when oku begins to write them. A
revert by a later command leaves a list that no longer holds what the change
found, unless oku was writing it, since the user edited it after the crash.
oku holds Ctrl-C and SIGTERM from the switch of `current` until the change has
finished or been undone, so only a kill, not an interrupt, leaves
`pending.toml`.

`--dry-run` on `sync` and `update` runs the plan, prints what the apply would
do, and stops. It can still fill the store and the cache, like any plan. It does
not revert a change that did not finish, because that would change the machine,
and says to run `oku sync` first.

Why: after a half-applied change the machine matches neither the old list nor
the new one, and the user cannot tell which parts changed. Before this, a
failure while exposing left the new generation active beside the old lock.
Reverting is the ledger sync of D41 run toward the old generation, the same
code as `rollback`, so there is no second undo mechanism to keep correct. No
filesystem gives one atomic step over files, services and OS settings, so the
promise is check first and revert, not a true atomic commit.

## D60. The global list places files in the home directory

```toml
[files]
"{{home}}/.config/nvim" = { link = "./files/nvim" }
"{{home}}/.hushlogin" = { text = "", mode = "0600" }
"{{localappdata}}/nvim" = { link = "./files/nvim", when = { os = "windows" } }
```

The key is the target. It starts with a location variable: `{{home}}`,
`{{config}}`, `{{data}}`, and on Windows `{{appdata}}` and `{{localappdata}}`.
A variable this OS lacks is an error unless `when` excludes the entry. The
value holds exactly one of `link`, `text`, `render` (D61) and `secret` (D63),
and may hold `when` and `mode`. A source path starts at the directory of the
list that declares it. A link source may start with `{{pkg.<name>}}`, the
files of a package in the list.

`link` makes the target a symlink to the source, so an edit shows at once and
the user's own repo versions the content. `text` and `render` write the content
into the generation under `files/`, read-only, and the target is a symlink
through `current`. Switching `current` therefore switches every such file in
one step, and only a new or a removed target is a ledger step. On Windows a
linked directory is a junction, and every file is a copy. oku stops before any
change when a copy no longer has the bytes oku wrote.

A package may hold only files, such as a repo of agent skills. Its artifact
says `data = true` and exposes nothing. The key is explicit, because a manifest
that forgot its `bin` must still fail.

oku refuses a target that exists and is not in the ledger. `file` is one more
ledger kind, so `remove`, `rollback` and `self uninstall` handle it like an
app or a font.

`[files]` in a list from a repo came later, in D74. A list at a URL still
cannot hold them.

Why: the table is keyed by target so that two entries for one path are a TOML
error. Content in the generation makes rollback restore the exact bytes with
no copy of the user's repo. A link is the exception on purpose, because a
config the user edits often must not need a sync per edit.

## D61. Templates take variables and have no logic

```toml
[vars]
font = "JetBrainsMono Nerd Font Propo"
email = "me@example.com"

[vars.theme]
base00 = "0c1410"
```

`[vars]` holds strings. A nested table joins its names with a dot, so the
colour above is `{{theme.base00}}`. Includes merge `[vars]` like `[packages]`,
and the user's own list wins. `render = "./x.tmpl"` writes the file with each
`{{name}}` replaced. `text` and targets expand the same way, and a location
such as `{{data}}` is a variable too. A name that is not set is an error that
names the file and the line. `\{{` writes the two braces themselves. There are
no conditionals and no loops.

Why: a difference between platforms belongs in `when` on the entry, and most
tools can include a second file, so logic in templates would only add a
language to learn. The same template then gives the same bytes on every OS. A
colour scheme is a table of variables that the user writes, so oku needs no
loader for one scheme format. A name may hold `-` and spaces may surround it,
which is how base16 templates are written, so one of those works unchanged with
variables named `base00-hex`. `when` matches a platform, not one machine (D15),
so a machine that differs sets its own `[vars]` in its own list.

## D62. Settings are per OS, in user scope, with the old value kept

```toml
[defaults."com.apple.dock"]
tilesize = 48

[registry.'HKCU\Control Panel\Keyboard']
KeyboardDelay = "0"

[dconf."org/gnome/desktop/interface"]
color-scheme = "prefer-dark"
```

Each table is named after the mechanism of one OS, and oku skips the tables of
the other OSes like a package whose `when` does not match. TOML types map to
the types of the mechanism. oku owns a table value, such as
`NSUserKeyEquivalents`, and writes it whole. oku writes settings in user scope
only. A registry key outside `HKCU` is an error, and oku never writes
`/Library/Preferences`.

macOS keeps some preferences per Mac, which `defaults -currentHost` writes.
They get their own table, `[defaults-currenthost.<domain>]`, and go to the same
store with a marked domain. Without it such a setting needs the path of a file
under one user's home directory as its domain, which ties the list to one user
name.

`setting` is a ledger kind. Before oku first writes a key it records the value
it found, or that there was none. A key that leaves the list gets that value
back, also on `rollback` and `self uninstall`. Settings have no atomic switch,
so each one is a step of the apply in D59.

When a key gets another value, oku writes it once, and the ledger keeps the
recorded old value. oku does not restore the old value first, because an app
could read it.

Why: setting keys are not portable, and one `[settings]` table would suggest
that a key works on every OS. Without the recorded old value oku could not
reverse a setting. User scope keeps settings out of the elevation path of D43.

## D63. oku decrypts a secret at apply time, and keeps only the ciphertext

```toml
[secrets]
github_token = { file = "./secrets/secrets.yaml", key = "github/token" }

[files]
"{{home}}/.ssh/id_ed25519" = { secret = "./secrets/secrets.yaml", key = "ssh/id_ed25519" }
"{{home}}/.ssh/backup_key" = { secret = "./secrets/backup_key.age" }
"{{home}}/.config/gh/hosts.yml" = { render = "./files/gh-hosts.tmpl" }
```

A `secret` entry writes one decrypted value to the target. `[secrets]` names a
value, and a `text` or a template uses it as `{{secret.github_token}}`. `key` is
the path of one value in a sops file, with `/` between its parts. Without `key`
the whole decrypted file is the value. The mode of a file that holds a secret
is `0600` unless the entry gives one.

oku reads two formats and tells them apart by the content of the file. It
decrypts an age file itself, with the library of age's author, so a new machine
needs no tool for it. It runs `sops decrypt` for a sops file, and looks for
`sops` in the packages of the list first, also in the generation it is about to
activate, and then on `PATH`. So the first sync of a machine can install sops
and decrypt with it. The age identities are in `SOPS_AGE_KEY_FILE`, else in
`{{config}}/sops/age/keys.txt`, for both formats, and oku passes that path to
sops, which looks elsewhere on macOS and on Windows. oku never writes or
creates a key.

The generation holds a copy of each encrypted file, never decrypted bytes. For a
`text` or a template that uses a secret it holds the content with every other
variable filled in and the secret left as its name. The plan decrypts every
secret in memory, so a missing identity, a missing `sops`, a wrong `key` or a
secret that no entry of `[secrets]` names stops the change before it starts. The
apply writes the final bytes to `<data>/oku/secrets/`, and the target is a link
to that file. On Windows the target is a copy. Only the user can read that
directory and those files: mode `0700` and `0600` on macOS and Linux, and on
Windows an access control list that names the current user alone and inherits
nothing.

`secret` is a ledger kind. Its identity is the hash of the content the
generation holds, of the encrypted files it uses and of their `key` values. So
a changed encrypted file writes the secret again, and `rollback` decrypts the
encrypted files of the generation it returns to. Removing the entry, and
`self uninstall`, delete the decrypted file. `oku doctor` reports a list with
secrets on a machine that has no identity file, or no `sops` for a sops file.

No generation, ledger entry, output or error holds decrypted bytes. An error
names the encrypted file and the `key`. Only the global list and its includes
may hold `[secrets]` or a `secret` entry, as for `[files]`.

Creating and editing secrets is not oku's job and will not become one. `sops`
and `age` own recipients, key rotation and the editor, and a second tool that
writes encrypted files would be a second place where a mistake leaks a secret.

Why: the user already has a sops file, a `.sops.yaml` and the habit of `sops
secrets.yaml`, and sops also covers PGP and cloud keys, which oku would
otherwise have to support one by one. oku does not link the sops library,
because it would bring the SDKs of three cloud vendors into a static binary,
and it does not read the sops format itself, because a second implementation of
a format with its own integrity check is a risk with no gain. An age file is
one call into a small audited library, and it lets a machine with nothing
installed decrypt its first key. Decrypted bytes in a generation would stay on
disk in every old generation until `gc`, and a generation kept for rollback
must not store old keys. Keeping the ciphertext there gives rollback the right
value, and the only decrypted bytes on disk are the files in use.

## D64. A branch is a source of versions, and the lock holds its commit

`version.from = "git-branch"` with `version.branch` follows the newest commit of
a branch. The version is `<date>-<commit>`, the form a moving tag has (D57), and
`{{tag}}` is the branch. oku reads the commit with a bare clone of depth 1 that
holds no files. `oku.lock` records the commit in `tag_commit`, and a build
fetches that commit instead of the branch.

Why: a developer wants to run the programs they write from `main`, before a
release. A fixed version with `tag = "main"` builds once and never again, and
its lock names no commit. A moving tag loses the locked build when upstream
moves it, because a release holds one set of files. A git host keeps every
commit, so `sync` can fetch the locked commit of a branch at any time.

## D65. oku pins other platforms when it writes the lock

`[lock] platforms` names the platforms besides the host that `oku.lock` pins
every package for. `add`, `update` and `sync` write those entries from any
host, and a platform that oku cannot pin is an error. Without the table oku
pins the host alone, in a project as in the global list. The digest comes
from the manifest, else from
`sha256_url`, else from a download that oku hashes and never unpacks. Only the
user's own list may hold the table (D19).

Why: the version, the manifest and the deps were always shared, but a platform
entry appeared only when a machine of that platform synced (B15). So the
person who wrote the lock never pinned the other platforms' digests, every new
platform changed a committed file, and CI, which commits nothing, trusted its
download on every run. Writing the entries with the lock moves the first use
to the author's machine, where someone reads the notice. Without the table oku
pins the host alone. A project used to pin every platform it could, which
hashed up to seven downloads per package and ran the npm vendor step once per
platform (D68) for machines that may never exist, and skipped a platform that
failed without saying so. The author knows which machines share the lock, so
the author names them once. Every command then does the work for those
platforms and no more. A missing platform still gets its entry the first time
a machine of that platform syncs (B15).

Known limits: oku pins the build deps of a platform that builds only when the
host builds too. For the `vendor_sha256` of another platform see D68.

## D66. `sync --locked` refuses to change the lock

`oku sync --locked` stops before any download when `oku.lock` has no entry of
the host's platform for a package of the list. After resolving, it stops when
the bytes of the lock would differ from the file. It writes nothing in both
cases.

Why: `sync` fills a missing platform entry without asking (B15), which suits a
person who commits the lock afterwards. CI commits nothing, so there the same
step trusts a download on every run, and nobody learns that the author forgot
to complete the lock (D65). The check runs before the downloads so that CI
never runs bytes that nobody pinned. The byte comparison afterwards finds the
changes that the first check does not look for, such as a dep with no entry or
a package that left the list.

## D67. oku pins a package that the host does not install

`install` handles a package whose `when` leaves out the host too, with a
request that only locks. oku fetches the manifest, picks
the version, pins each lock platform that `when` matches (D65) and does the
same for the deps. It selects no artifact for the host, runs no build and adds
nothing to the store or the profile. For a repo with no manifest, oku infers
one for the first of those platforms, because inference opens the asset of one
platform to find the program. `sync` does not resolve a package again when the
lock already pins it, so a sync with nothing to do still reads no manifest
(B178).

Why: before this the first machine that `when` matched resolved such a
package, so the author of a lock on a Mac could not pin a Linux-only tool, and
`sync --locked` failed for it on Linux (D66). A second resolver beside
`install` would have to repeat the rules for versions, signing keys, inferred
manifests and nested deps, and every later change to one of them would have
to be made twice.

Known limit: oku pins the build deps when one of the pinned platforms builds,
and a constraint of a dep picks one version for all platforms.

## D68. A go or cargo vendor digest holds for every platform

When oku pins a build for another platform (D65), the entry holds everything
that a build there would write: `impure`, the source archive and its digest,
and the `vendor_sha256` of the build on the host when every vendor step of the
manifest is `go` or `cargo` and has no `when`. For `npm` and `pip` the digest
still comes from the first build on each platform (D34). oku pins again an
entry that only says `strategy = 'build'`, which older versions wrote.

Why: without those fields the first build on another platform changed the
lock, so `sync --locked` (D66) failed for every package that builds. `go mod
vendor` copies the packages of every platform, and `cargo vendor` takes every
target of `Cargo.lock`. On 2026-09-22 goimports 0.44.0 gave the same digest on
darwin-arm64 and linux-arm64, and `cargo vendor --locked` of eza 0.23.5 gave
the same 18193 files on both with cargo 1.98.1. cargo 1.90.0 gave 18200 files,
so the digest depends on the version of cargo. The lock pins one version of
the toolchain dep for all platforms, so every platform runs the same cargo. npm
installs optional packages by `os` and `cpu`, and pip downloads wheels for the
platform, so their trees differ. A wrong pin stops the build on the other
platform with "the vendored packages changed", and the message names `oku
update`.

## D69. oku downloads the npm packages of another platform to pin them

npm installs optional packages by `os`, `cpu` and `libc`, so the tree differs
between platforms (D68). npm also takes those three as configuration. To pin a
build for another platform, oku runs the npm vendor steps with
`npm_config_os`, `npm_config_cpu` and `npm_config_libc` set to that platform,
in the sandbox and the environment of a build, with a temporary directory for
the prefix. It hashes what npm wrote and deletes it. It runs no other step.

oku does this only when the host built the package, because the build was
approved and its deps, such as node, are in the store. It also needs every
vendor step of the manifest to be `npm`, and no `run` step before them, because
a command for another platform may not run on the host.

Why: a lock for several platforms (D65) was complete for every package but
the npm ones, and `sync --locked` (D66) failed for them on the second platform.
On 2026-09-22 `npm install --os=linux --cpu=arm64 --libc=glibc` of esbuild
0.25.0 on darwin-arm64 gave the same tree as the install on linux-arm64, with
`@esbuild/linux-arm64` in it, and the install on darwin-arm64 without the flags
gave another. Both sides ran npm 10.9.3, and the lock pins one node for all
platforms. The first runs on a Mac gave a new digest each time, because the
temporary directory of macOS is behind a symlink and npm wrote its name into
`node_modules/.package-lock.json`. A build now resolves the symlinks of its
directory first. The install runs with `--ignore-scripts`, as every npm step of oku
does, so no code of the packages runs on the host. pip can name a platform too,
but only for wheels. oku does not do that yet.

A step may name dependencies in `scripts`. After the install is hashed, oku
runs `npm rebuild <names>` in the same sandbox with the network on, which runs
the lifecycle scripts of the named packages alone, and marks the build impure
the way `network = true` on a run step does (D11). The trade-off is that a
package such as claude-code or opencode-ai has a dependency whose postinstall
downloads or builds a native binary, and without it the install succeeds and
the program fails at run time. What the script downloads is not in the digest
that the lock pins, because the hash is taken first, so `sync` still checks
the packages but the build cannot be reproduced from the lock and never goes
to a cache. The names are a list, and not `scripts = true`, so a manifest says
whose code runs. oku checks each name against the package's dependencies from
the registry when it builds, and fails on one it does not find. A step
without `scripts` still runs none. When oku pins the step for another
platform it does not run the scripts, since the digest covers the install
alone and the scripts would run the host's code.

## D70. A rebuild replaces a build under its own store path

`oku sync --rebuild <name>` builds a package again although the store holds
its build. The store path stays the same, because it is a hash of the
manifest, the version, the platform and the deps, and none of those changed.
oku renames the old build to `<path>.old`, builds into the path, and deletes
the old build on success or renames it back on failure. A build that finds
`<path>.old` and no build at the path puts the old one back first, which
covers a rebuild that a crash interrupted. `gc` keeps `<path>.old` while a
generation uses `<path>`, because until the next install it holds the only good
build. A rebuild takes nothing from a cache.

Why: a store path is immutable by rule, and one case needs an exception. A
build from an older oku holds no vendor digest beside it (D34, B188), and only
a new build gives one. The way around was to delete the store path by hand,
which leaves every generation with a broken package until the build ends, and
with nothing when it fails. A build must write into its final path, because
build systems write the prefix into the files they install, so oku cannot
build beside the old one and swap. The flag names packages, and not
everything, because a rebuild of all thirty builds of a list takes about an
hour. The flag belongs to `sync` and not to `update`, because it keeps the
locked version.

## D71. A `needs` tool reaches a build as a link, not as its directory

For each `needs` tool oku puts one link under the tool's name into a directory
of the build's temporary directory, and that directory goes on `PATH` after the
deps. The directory the tool really lives in stays readable in the sandbox and
stays off `PATH`. On Windows the link is a shim, as in a profile. Why: `needs
= ["cc"]` used to put the whole directory of the found `cc` on `PATH`, so a
build on a machine with a Nix profile or a Homebrew `bin` saw that directory's
`python`, `make` and everything else, and built differently from one without.
A link keeps the tool in its own directory, so a compiler driver still finds
its assembler and linker beside itself, which is why the link is not a copy.

## D72. An artifact may run its download to generate completions

`completions = { generate = "..." }` runs the command once per shell after
unpacking, under the build approval, and `oku.lock` records `commands = true`
for the platform. Why: many releases ship a bare binary that prints its own
completions and no files. The approval is the same prompt as a build because
both execute what oku downloaded. The lock flag is a record, not a check: a
changed template is a changed manifest hash, which already stops `oku sync`.

`completions = "dir/"` links the conventional files that exist and fails only
when none do. Why: lint cannot see the archive, and releases ship two of the
three often enough that a missing one must not fail the install.

## D73. One oku process changes the machine at a time

Every command that writes oku's state takes an OS lock on `<data>/oku/busy`
(`flock` on unix, `LockFileEx` on Windows) and holds it for its whole run.
Another such command waits and says which process it waits for. Commands that
only read take no lock. Why: `pending.toml` means "a change that did not
finish", and a second process could not tell that from a change still running,
so it reverted it. `gc` could delete a store path that a running install had
built but not yet put in a generation. The OS releases the lock when the
process exits, so a killed oku never leaves a stale lock. A lock that is only a
file on disk would stay behind.
Waiting rather than failing keeps a sync started from two terminals, or from a
script, working.

The lock is per user, in the data directory, because a store root from
`oku setup --system` belongs to one user as well. `oku shell` holds it only
while it installs, and `oku self uninstall` releases it before it deletes the
data directory, which Windows refuses while the file is open. With the lock
held, a `.tmp-` directory in the store can only be left by a killed install,
so `gc` deletes it.

## D74. A relative path in a remote list names a file of the same repo

In a list or manifest that oku read from a repo, a relative path names the file
at that path beside it in the same repo, and oku reads it at the same commit.
From a URL it names the URL beside it. The lock stores such a ref as
`<repo ref>#<path>`, and a forge fragment with a `/` or ending in `.toml` is a
path, not a manifest name. An absolute path, and a relative one that leaves the
repo, stay errors. Why: a machine repo is laid out as a list, its includes and
its manifests, with relative paths between them, and before this `oku sync
<repo>` refused every such repo. The commit is the
list's, so one lock pin covers files that were written together. A package
keeps its own commit in the lock after that, so `oku update <name>` can move it
alone.

`[files]` and `[secrets]` in a list from a repo work too. `oku sync` downloads
the repo's files at the list's commit as one archive into the store, once per
repo and commit, and the paths of the entries start there. A `link` leads into
that store path, and `gc` keeps a store path while a generation links into it.
A path that leaves the repo is an error, and so is an absolute one. Why: a
machine repo keeps its dotfiles beside its lists. A link into the store points
at the files of the pinned commit. A clone in the cache would not do, because
another ref in the same repo checks out another commit there. A list at a URL
still cannot hold them, because a URL has no directory to download.

## D75. The list names the node of npm packages, config.toml is the fallback

`[runtimes]` may be in `oku.toml` and in the lists it includes. A later list
overrides an earlier one, and a relative ref resolves like a package ref, so in
a list from a repo it names that repo's file (D74). When no list names a node,
oku uses `[runtimes]` in `config.toml`, and then the node on `PATH`. Why: a
machine that adopts a repo with `oku sync <repo>` has no `config.toml` of the
repo's, so a list with npm packages was not complete without it. The first run
of a real machine repo stopped there. `config.toml` stays as a fallback because
it is where the table lived before, and a machine may keep a node of its own.
The inferred manifest names a node inside the config directory relative to it,
as before, so a lock stays the same on every machine.

`oku sync <repo>` rewrites the relative refs of the lock it adopts: the refs of
packages, deps and includes, and the node that an inferred npm manifest names,
whose hash it computes again. They named files beside the list on the machine
that wrote the lock, which here are files of the repo at the list's commit.
Why: the author's config directory is the repo, and the adopter's is not, so
the lock as the author wrote it names files that do not exist on this machine.

## D76. A Python package is a uv install into the store, hashed without paths

`pypi:<name>` infers a manifest with `version.from = "pypi"` and one `pip`
vendor step with `package`. uv installs the package with `--target` into
`{{prefix}}/lib/python` and `--exclude-newer` one second after the version's
last upload, with `UV_PYTHON_DOWNLOADS=never`. The python is `[runtimes] python`
(D75), else the `python3` on the build's `PATH`. uv is a build dep on
`github:astral-sh/uv`, which oku infers from its releases, and `[runtimes] uv`
replaces it.

Why a target directory and not a venv: a venv writes this machine's paths into
`pyvenv.cfg` and every script, so its digest would differ under another home
directory and `sync --locked` would fail on the next machine. For the same
reason the scripts that uv writes into `bin`, and their lines in each
`RECORD`, stay out of the hash. After the hash oku writes its own program for
each console script of the package, which runs the python by its path, and
copies the package's other programs, such as ruff's binary. Why uv: pip cannot
resolve as of a date, so its digest would change whenever a dependency
releases, where npm has `--before`. Why uv as an inferred build dep: no
setup for the user, and the lock pins it like any package. Pins for another
platform pass `--python-platform` to uv, the way npm gets `npm_config_os`.

A prerelease or a yanked version sorts behind every release, as a forge
prerelease does (D24). On Windows the step runs pwsh scripts, uv's `Scripts`
directory leaves the hash as `bin` does, and each console script becomes a shim
spec, which the profile turns into a program. The code a shim runs is one line,
because a spec holds one argument per line. A Windows build has no python of
the system, so there `runtimes.python` is required.

## D77. A Go program is a go install from a module cache that oku hashed

`go:<package path>` infers a manifest with `version.from = "go"`, the module
that holds the package as `repo`, and one `go` vendor step whose `package` is
the package path. The step runs `go mod download` for the module and then in
its directory, with `GOMODCACHE` inside the source directory,
`GOTOOLCHAIN=local`, and `GOPROXY` and `GOSUMDB` set. oku hashes
`modcache/cache/download` after it deletes `sumdb`, the checksum database's
tiles. After the hash the same step runs `go install pkg@version` with that
cache as a `file://` proxy, `GOSUMDB=off` and `CGO_ENABLED=0`, into
`{{prefix}}/bin`. On Windows both parts run through PowerShell, since a vendor
kind may carry a pwsh script beside its sh one. The go command is
`[runtimes] go` as a build dep (D75), else a `needs` on the go of `PATH`, whose
GOROOT the sandbox lets the build read.

Why go install and not go build in the module: only go install records the
module's version in the program, which `gopls version` and others print. Why
the install in the vendor step and not a run step: a run step names one shell,
and a manifest would need one step per OS. Why the cache as a proxy: go install
reads a module's deprecation from a proxy, and `GOPROXY=off` fails. Why oku sets
`GOPROXY`: a go reached through a link may not find the `go.env` of its GOROOT,
which holds the default proxy. Why no sumdb in the hash: its tiles change as
the database grows, while the downloads do not. Why cgo off: a C compiler is a
dep the list does not name, and most Go programs do not need one.

A manifest that oku inferred before the install moved into the vendor step
holds a separate run step and the module as `package`. `oku update <name>`
infers it again.

## D78. A crate builds from its .crate file with the digest crates.io publishes

`cargo:<name>` infers a manifest with `version.from = "crates"`, a `source` that
is the version's `.crate` file on static.crates.io with no sha256, and a `cargo`
vendor step with `package`. That step vendors what `Cargo.lock` pins, and after
the hash it runs `cargo install --path . --locked --offline --no-track --root
{{prefix}}`, through PowerShell on Windows, as the go step does (D77). The resolver keeps the sha256 that crates.io lists for each
version's download as that release's digest, and the build takes a source's
sha256 from the release when the manifest states none. The rust is
`[runtimes] rust` as a build dep (D75), else a `needs` on the cargo of `PATH`.

Why the registry's digest: a manifest that follows versions cannot state the
digest of each one, and without it every version would be trusted on first
use. Why the existing cargo vendor step: every crate with programs publishes
its `Cargo.lock`, so `cargo vendor --locked` pins the same dependencies that
`cargo install --locked` would build, with a digest that is the same on every
platform. Why the `bin_names` of crates.io: a library has none, so oku refuses
it before any download, instead of building a crate that installs nothing.

A manifest that oku inferred before the install moved into the vendor step
holds a separate run step. `oku update <name>` infers it again.

## D79. npm on Windows runs npm's own script with node

On Windows, an npm vendor step with `package` runs through PowerShell. It runs
npm's own `npm-cli.js` with node. oku finds that script beside the real
`node.exe` of the node package, which the spec of the node's shim names. A
vendor kind can name its Windows tool apart from its unix one for that. A `run` of a `bin` table with no
extension names the `.exe` beside it on Windows when that file exists. Why: the
`npm.cmd` of a Windows node looks for npm beside itself, and a profile or a
build sees a copy of it without npm. A `bin` table is written once for every
OS, and `bin/node` is `bin/node.exe` on Windows.

## D80. Another package manager's recipe is translated, never installed from

`cask:<token>`, `scoop:<name>`, `aqua:<owner/repo>` and `winget:<id>` read the
recipe of a Homebrew cask, a Scoop manifest, an entry of the aqua registry or a
winget package once and write an oku manifest from it: the vendor's download as a
`{{version}}` template, an artifact per platform, the outputs, and a
`version.from` that is the recipe's own update rule in oku's terms. oku never
runs the other package manager and never downloads its mirrors or bottles. `update` follows the translated source, not the recipe. The goal
is to translate as many recipes as the store allows.

oku reads the Ruby of a cask as text and never runs it. A URL template counts
only when it gives back the recipe's own download for the recipe's version on
each platform. An interpolation other than `#{version}` takes the value it has
in that download, such as the `arm64` of `#{arch}`. A rule oku cannot
translate, such as a livecheck block that runs Ruby, gives a manifest that pins
the recipe's version with the recipe's sha256 digests. So does a download
whose files are named after the version, since the paths would break on the
next one. A pinned manifest still updates, because `update` translates the
recipe again.

The recipe's own rule comes before the GitHub releases of its download. Why:
a vendor may publish a GitHub release before its desktop download exists, and
the recipe's livecheck is what the recipe's maintainers found to be correct.
Sparkle feeds get a version source of their own, `from = "sparkle"`, that
takes the highest version off a channel, because a feed need not list the
newest first and most macOS apps publish one.

Scripts follow D16. oku runs none. oku leaves out a script that only sets up
the app, such as a `postflight`, a `persist` or a PATH entry of the user's, and
names it in the manifest, because the download works without it. oku refuses a
script that makes the files, such as an installer, and a Scoop script that
unpacks with Scoop's helpers, since it cannot know what the script makes. oku
unpacks a `.pkg` as D16 says and opens it to find what it installs. It refuses
a kernel extension, since one cannot work from a folder.

Why translate: a recipe holds what oku needs to follow a vendor, and the
manifest keeps "same input, same machine" true, since `oku.lock` stores its
text (D25). Why not bottles: they are built for a Homebrew prefix and a
Homebrew dependency graph. Why no digest check of the template: the template
reproduces the recipe's URL exactly, and `oku.lock` pins the download of any
version on first use, or oku checks it against GitHub's digest.

Each ref names one source. oku never reads another source when one fails, so
`github:` never reads the aqua registry. Why: a user who writes a ref knows
which source it reads, and the lock of a ref does not change because a source
it does not name changed.

winget keeps one folder per version and no rule for the next one, so oku reads
the newest folder. A manifest whose download comes from GitHub releases follows
those releases. Any other pins the version, and `update` reads winget again.

Out of scope for now: merging the recipes of several package managers into one
manifest, finding the upstream repo of a Homebrew formula, and third-party taps
and buckets.

## D81. The parts of a version are named variables

`{{version_major}}`, `{{version_minor}}`, `{{version_patch}}`,
`{{version_nodots}}`, `{{version_underscores}}`, `{{version_dashes}}` and
`{{version_partN}}` derive from `{{version}}`. A version source joins its
parts with `join`, and `join = "+"` keeps them apart. Why: vendors put parts
of a version in their URLs, as Homebrew's `version.csv` and Scoop's
`$cleanVersion` record, and named variables express that without logic in
templates (D61). A filter syntax such as `{{version | nodots}}` would add that
logic. Why `+`: a version holds no comma, and `+` is one of the characters a
version may hold.

## D82. oku refuses an answer it cannot trust, and pins formats that have versions

Each reader of an outside source checks the fields it acts on before it
writes a manifest or picks a version, and fails with the source's name when
one is missing. Where a source versions its format, oku asks for one version
and refuses another: GitHub's REST API by `X-GitHub-Api-Version`, PyPI's Simple
API by media type and `meta.api-version`, winget by `ManifestVersion`, and the
aqua registry by the major of its release tag. Why: a source that changes its
format decodes into empty fields, and a manifest from half an answer installs
the wrong thing or nothing. A clear failure at `add` or `update` is safer, and
`oku.lock` still installs what it pins, since it holds each translated
manifest's text.

Why these pins: GitHub retires a version 24 months after the next one ships,
and answers it with 410. PyPI deprecates the `releases` list of its JSON API
and recommends the Simple API, whose spec has a client fail on an unknown
major. winget's own client refuses a major above 1. The aqua registry changes
its format only in a new major. crates.io, the Homebrew API, Scoop, npm, the Go
proxy and Sparkle feeds have no format version, so oku reads them leniently
and checks the fields it needs.

## D83. A list sets variables with values, never with a script

`[env]` in the global list or a project's list sets variables with strings,
`${NAME}` and `${NAME:-default}`, unsets with `false`, prepends to list
variables such as `PATH`, and names required variables with a hint. It never
runs a command. Why: direnv's `.envrc` is a script, so it can do anything, and
mise's `[env]` has templates and directives that run code. A list the user
reviews at `oku allow` should say everything it does, and the hook takes a few
milliseconds because it only reads files.

Later sources win: the shell, global packages, the global list, the project's
packages, the project's list. Leaving a project gives each variable back the
value it had before, which the hook keeps in `OKU_HOOK_SAVED`, and removes the
entries it prepended, which it keeps in `OKU_HOOK_ADDED`. Why: a user's
`AWS_PROFILE` or `PAGER` should hold its own value again after they leave a
project, as it does in direnv. A list may not set `PATH` other than by `prepend`, or the variables of
`ReservedEnv`, since those control the shell. Only the list itself sets
variables, and oku refuses `[env]` in an included list, since the hook reads
one file and would otherwise ignore a shared list's variables with no error.

## D84. The allow covers the .env files that git tracks

`oku allow` covers the `oku.toml` and each `.env` file it loads that git
tracks. A file that git does not track is the user's own, and the hook reads
its changes without a new allow. Why: a tracked file changes with a
`git pull`, as the `oku.toml` does, so it needs the same review. A gitignored
file holds the user's own secrets, and asking for an allow after each edit
would teach users to run it without reading the change. direnv covers only `.envrc`, so a
pull that changes a file it loads applies with no prompt.

The allow records each untracked file's modification time, and the hook asks
git again only when that time changes, so most prompts run no git. A project outside git, or a machine without git, tracks nothing.

## D85. A project's secrets are encrypted .env files, and "exec" keeps them out of the shell

`[[env.file]]` with `secret = true` decrypts an age or a sops file in memory,
then reads it as a `.env` file. `scope = "exec"` loads a file for `oku exec`
only. Why: sops has `exec-env` and dotenvx encrypts `.env` files for git, so teams
already commit encrypted `.env` files. A secret that the hook exports reaches
every program the shell starts, and in what an agent in that shell reads. `oku exec` gives it to the
one command that needs it.

The hook decrypts a shell-scoped secret file at each prompt, with no cache,
since a cache would put the plaintext on disk or trust a value the user may
have changed. With an age key that takes about 10 ms. Give a file encrypted to a
cloud key service scope "exec".

## D86. Environments are lists of [env] over oku.toml, picked by OKU_ENV

`OKU_ENV=staging` applies `oku.staging.toml` over a project's `oku.toml`, and
`oku.local.toml` applies over both. They hold `[env]` alone. Why: mise picks
`mise.<env>.toml` with `MISE_ENV` and keeps `mise.local.toml` for the user,
and Vite and dotenv-flow layer `.env.<mode>` and `.env.local` the same way. Packages
stay out, since one `oku.lock` pins the project's packages and an overlay
that changed them would need a lock of its own.

The allow covers every overlay that git tracks, not only the one `OKU_ENV`
names, so switching environments needs no new allow and a pull that changes
any of them does. `local` and `pkg` name no environment, since
`oku.local.toml` loads anyway and `oku.pkg.toml` is a manifest.

## D87. oku keeps a copy of XZ Embedded's Go port for xz filter chains

`internal/xz` is a copy of the decoder of `github.com/therootcompany/xz`
v1.0.1, the Go translation of XZ Embedded, under CC0, and oku reads every xz
file with it. Why: `github.com/ulikunitz/xz` reads LZMA2 alone and fails with
"unsupported filter count" on a BCJ chain, which 7-Zip's own Linux releases
use. The Go port is the only pure-Go decoder with BCJ and Delta, and it has
not changed since 2020, so oku keeps a copy it can patch in place of a module
nobody maintains. It has no ARM64 or RISC-V BCJ filter.

Revisited 2026-10-10. oku patched the copy once, so that a match copies in
runs rather than a byte at a time. On three real downloads it decoded 4 to 19% faster with
the same output, most for the file that expands most, 148 MB to 1.6 GB. Its
round-trip test checks the copy against what ulikunitz encodes.

## D88. A pypi: build asks uv for the wheels of a fixed platform

Every build of a `pypi:` package passes `--python-platform` to uv, on the host
as for a pin of another platform: `<arch>-manylinux_2_28` for Linux with
glibc, `<arch>-unknown-linux-musl` for musl, `<arch>-apple-darwin` with
`MACOSX_DEPLOYMENT_TARGET=13.0` for macOS, and `<arch>-pc-windows-msvc` for
Windows. Why: uv picks the newest wheel that the machine's glibc or macOS
takes. On 2026-09-24 cryptography 44.0.0 in Debian 13 on arm64, glibc 2.41,
installed the `manylinux_2_34` wheel, and the same install with
`--python-platform aarch64-unknown-linux-gnu` took the `manylinux_2_28` one. So
a pin written on a Mac disagreed with the build on Linux, and two Linux
machines with different glibc disagreed with each other. A fixed platform
makes the digest a property of the lock. glibc 2.28 is Debian 10 and RHEL 8,
and macOS 13 is the oldest macOS that Apple still supports.

A go or cargo vendor step with a `when` shares the host's digest with a
platform where the same vendor steps run (B331). The plain `pip` step, which
runs `pip download -r requirements.txt`, stays pinned by the first build on
each platform: pip cannot name a platform without refusing source archives.

A lock written before this change pins the wheels of the machine that built
the package. A new build of it, on a new machine or after `oku gc`, can then
fail with "the vendored packages changed", which names `oku update`.

## D89. A dep names its platforms with when

A manifest dep is a ref, or a table with `ref`, `version` and `when`. Each
entry is installed on the machines its `when` matches and pinned for the
`[lock]` platforms it matches, and the lock holds one dep entry per manifest
entry, each with its own platforms. Two entries of one dep must not both match
a platform. Why: one version of a dep for every platform (D67) fails when a
runtime drops a platform or a platform needs an older line. The manifest
author picks the version for each platform, so no platform changes version
without someone writing it down. An automatic fallback to an older version
where the newest has nothing would let platforms drift apart unseen.
`[runtimes]` takes no `when`, since it names one package per interpreter.

## D90. oku downloads a private GitHub release file through the API

When a download from `https://github.com/<owner>/<repo>/releases/download/`
answers 404 and a GitHub token is set, oku reads the release of that tag
through the API, finds the asset by name, and downloads its API address with
`Accept: application/octet-stream` and the token. It follows the redirect to
GitHub's signed storage without the token. Why: GitHub serves the files of a
private repo's release only from the API, and the download link answers 404
even with a token. The manifest and `oku.lock` keep the download link, which
is the same for a public and a private repo, so a repo that turns private or
public needs no new lock. oku tries the link first because it needs no API
request, which counts against the rate limit. An Enterprise Server is left
out, since oku cannot tell its download links from any other host's.

## D91. oku reads the declared values of a tap's cask, and runs no Ruby

`cask:owner/tap/token` reads `Casks/<token>.rb` of `owner/homebrew-tap` and
turns the values it declares into the form of the Homebrew API, then
translates it like an official cask (D80). It reads string and symbol values,
`#{version}` and its parts, `#{arch}`, `on_arm` and `on_intel` blocks, and
local variables that hold a string. Why: the Homebrew API serves the official
casks alone, and a tap has no other description of its casks. Running the
Ruby would run code of the tap on the user's machine. A cask that computes a
value with `if`, `case` or a method call is refused, since reading only one
branch would install the wrong file.

## D92. A page source reads fields of a feed, and livecheck blocks translate into it

`from = "page"` takes `json`, paths into a JSON answer or an XML property
list. Their values are the version, or the text that `regex` reads, and a `*`
takes the newest version of a list. The cask translation reads a livecheck
block that only fetches fields, loops over a list, matches the livecheck's
regex over a field, or reads plist keys, and writes those paths. Why: Cursor,
Claude, Alfred and IntelliJ build their versions from two fields of a vendor
feed, and a single regex over the raw text depends on the order of keys, which
Alfred's feed does not keep. Paths name the fields themselves. A property
list is read as the same tree, so one key serves both formats. oku reads the
Ruby of the block and runs none, and a block with any other statement keeps
the version pinned.

## D93. oku names the install scripts of an npm: package's tree and asks

After an npm step installs its tree with `--ignore-scripts`, oku reads the
`package.json` of every package in it and finds those with a `preinstall`,
`install` or `postinstall` script or a `binding.gyp`. For an `npm:` ref, the
manifest is oku's own translation. Before the build approval, oku runs the npm
step alone into a temporary directory, with no scripts, translates the package
again with those names in `scripts`, and asks once, listing them. That first
install runs no code of the package, so it comes before the approval, as the
install for another platform's pin does. Until 2026-09-25 oku built the
translation without scripts first and asked a second time, which printed two
approval lines that read the same and left a build that only `gc` removed.
oku leaves a manifest of the user's as it is, and warns. Why: packages such as esbuild
and opencode-ai download or build their native program in an
install script, and without it they install and then fail at run time.
Naming them keeps D69's rule that a manifest says whose code runs, and the
approval shows the names before any code runs. The installed tree is the only
exact answer, since the registry does not record which versions npm will pick
for each platform. A name in `scripts` may be any package of the tree, since
the one that builds is often a dependency of a dependency.

An install script often puts a native program where the package's script was.
A wrapper that would run such a file through its interpreter runs it
directly.

## D94. gc --cache keeps the downloads of kept store paths

`oku gc --cache` deletes the downloads that no kept store path was made from,
by the digest in each store path's `oku-meta.toml`. It also deletes the index
of downloads by url and partial downloads. It skips files less than a day old,
and leaves `git/` and `api/` alone. Plain `gc` still leaves the cache alone.
Why: on one machine, half of a 12 GiB cache held downloads that nothing
installed there needs. They were old versions, the downloads of other lock
platforms that oku only fetched to pin their digest, and one-off `oku shell`
packages. With the downloads of every kept store path in the cache, any
generation the user can roll back to also installs again offline. This follows
D23, where gc removes rollback material only when asked. The digest in the meta
covers deps and generations from before generations saved a lock. A file under
a day old may belong to a run that has not written its lock yet, and the index
by url exists for that run. `api/` holds
ETags that keep oku under forge rate limits, and a deleted clone in `git/`
costs a full clone.

Revisited 2026-10-05. D103 lets `gc --cache` delete an API answer that no
command read for 30 days, so `api/` no longer stays whole. `git/` still does.

## D95. The store keeps one copy of each identical file

When a download, a build or a cache entry becomes a store path, oku hashes each
file of 8 KiB or more with its exec bit, and looks the hash up in
`store/.links/`. The first file with a hash becomes a hard link there. A later
file with the same bytes becomes a clone of it where the filesystem clones
(APFS, btrfs, XFS), and keeps its own mode and time. Elsewhere, ext4 and NTFS
among them, it becomes a hard link, and the shared file loses its write bits.
`store/.links/paths/` records which files each store path shares, with the mode
each had. `oku gc` shares the files of store paths from before this, and
deletes what no record names any more. `oku gc` and `oku du` count a shared
file once, and a file that a kept store path shares frees nothing.

Why: rollback stays a link flip with no download (D3), and every generation
stays a working rollback target until the user deletes it (D23). So old
versions stay on disk, and the way to make them cheaper is to share what they
have in common. Nix, Guix, OSTree and pnpm all keep one copy per file, and none
of them keeps a generation as a lock alone to download again on rollback. On
2026-09-26 one 12 GB store held 0.83 GB of identical files, most of it one
version under several store paths: three go-1.26.8 paths of 259 MB each,
because the store hash includes the manifest's sha and each profile reached go
through a different manifest. Sharing its files of 8 KiB or more saved 728 MiB,
and the first `gc` took 15 seconds to do it. Sharing does not change which
store path a package gets. Consecutive versions share most of their files
too, which Nix's manual puts at 25 to 35% of a store.

A clone shares blocks and not the file, so a write through one store path never
reaches another, and nothing about the file changes. A hard link shares one
file, so it must not be writable, as in Nix and Guix. The exec bit is part of
the hash because every hard link of a file has one mode. 8 KiB is Guix's floor,
since most small files are unique and each one would cost an entry. The
records let `gc` report what it really frees, and let `cache push` write each
file with its own mode, so an entry does not depend on what else the store
held.

Some files keep their own copy. A clone or hard link of a file with extended
attributes would carry another file's attributes, so such a file is not
shared. The attributes the kernel sets are the exception. Linux sets
`security.` ones by path. macOS sets `com.apple.provenance` on the files that a
tracked app writes, and ignores a call to remove it. Until 2026-12-24 that
attribute stopped sharing on macOS. On that day one store had 583 store paths
with an empty record and 9.5 GB of identical files in them. oku now writes
`none` in the record of a store path that shares nothing, so `gc` shares only
the store paths whose record is empty. A
repo's files for `[files]` are not shared, since the home links into them. On
Windows a program or library, any file that starts with `MZ`, is not shared,
since Windows refuses to delete a hard link to a program that runs. Go's
`os.RemoveAll` deletes a read-only file on Windows without clearing the
attribute, so deleting one store path leaves another's file read-only. A
package that writes to its own files in place fails with permission denied
where the store hard links. It can still create files, since directories stay
writable.

## D96. Generations share the links of one set of packages

A profile keeps the links into the store of each set of packages once, in
`trees/<hash>/`, where the hash covers each package's name, store path and
closure, and on Windows the copy of oku that every shim is. A generation's `bin`
and `share` are a relative symlink there, or a directory junction on Windows.
A generation's `oku.lock` and the content of each file are hard links to the
copy in the generation it replaced when the bytes and the mode are the same.
`oku gc --keep` deletes the trees that no generation links to.

Why: most changes add a dotfile or a setting and leave the packages alone, yet
each wrote every link again. On ext4 a link longer than 60 bytes takes a 4 KiB
block, so on 2026-09-26 one global profile of 844 links cost 3.9 MB per
generation, and the copy of `oku.lock` another 164 KB. Nix and Guix keep a
profile as one store path that generations point at, for the same reason. A
tree per set, and not a link to the previous generation, lets `gc --keep`
delete any generation without breaking another. The lock and the files use hard
links, since oku never changes them after it writes a generation, and so
rollback still restores each generation's own bytes.

## D97. A version must be a day old before oku takes it

`add`, `update`, `sync` and `oku shell` take the newest version that came out
at least `min_release_age` ago, from `[lock]` in `oku.toml` or the package's
entry, `"1d"` by default and `"0"` for none. A version named exactly and a
locked version skip it, and so do a moving tag and a branch. A version whose
source gives no time passes, and oku says so.

Why: registries usually remove a version published from a stolen account
within hours. The malicious chalk 5.6.1 and debug 4.4.2 of 2025-09-08 were on
npm for about two hours. pnpm, Yarn and Deno default to a day. npm, Bun, uv,
pip, Poetry and cargo have the setting, and Dependabot waits three days.

The age belongs to the list, beside `[lock]` platforms, since it decides what
`oku.lock` pins on every machine. oku picks only the top version. An `npm:` or
`pypi:` build already limits its dependencies to before that version's publish
time, and `go:` and `cargo:` builds take what their lock files name. So the one
check covers them.

Blocking a version with no time would stop every `git-tags`, `page` and
`sparkle` package, which cask translations use. So such a version passes with a
note, as npm and Bun let it pass. The Go proxy reports the commit time, which
the author sets, and oku uses it since nothing better exists. npm's full answer
holds the times and can be tens of MB, so oku reads it only when the package
changed within the age.

## D98. oku self update waits for the minimum release age

`oku self update` takes the newest release made at least `min_release_age` ago,
from `[lock]` in the global `oku.toml`, 1 day by default. `--to` and `--nightly`
skip it, and it never takes a release older than the one that runs. Why: the
release workflow signs in CI, so a stolen repo or workflow could publish a
release that passes the signature check. The age gives others time to notice,
as D97 does for packages. The machine's own oku belongs to the global setup, so
the global list's age applies and no new setting is needed. The install scripts run before
oku exists and take the newest release.

## D99. oku asks before it takes a version it cannot date

`[lock]` `unknown_release_age` says what `add`, `update` and `sync` do with a new
version whose source gives no release time: `"allow"` takes it with a note,
`"warn"` asks on a terminal and does not take it without one, and `"refuse"`
does not take it. The default is `"warn"`. A package that `oku.lock` holds
stays at its locked version when oku does not take the new one, and the rest of
the command goes on. `--accept-unknown-age` takes such versions for one run,
and `min_release_age = "0"` on a package skips the check.

Why: D97 let such a version pass, so the age covered none of the `git-tags`,
`page` and `redirect` packages, which are about a fifth of one real list.
Refusing them outright would stop them on every update, so warn leaves the
choice to the user, as a build approval does. Without a terminal nobody can
answer, and a script should not take an unchecked version silently. A "no" is
about one version, so it keeps the locked one and leaves the other packages
alone, where a failure would stop the whole update. `--accept-unknown-age` is
apart from `--yes`, which approves build commands, so one flag does not answer
both questions. Sparkle feeds date each item with `pubDate`, so they count as
dated.

## D100. gc removes the profile of a project that is gone

Each project profile records its project's folder in a `project` file. `oku
gc` removes the profile when that folder, or its `oku.toml`, is gone, and
forgets the project's `oku allow`. A profile from before the record takes the
folder from `trust/allow.toml`, and one that neither names is kept.

Why: a project profile is named after a hash of its folder, so a deleted or
moved project left its profile behind, and every package that only it used
stayed in the store until the user deleted the profile by hand. gc is where oku
already frees what nothing uses. A folder on a drive that is not mounted still
exists, so gc keeps its profile. Otherwise one gc run without the drive would
delete the project's generations. A profile whose folder oku cannot place may
belong to a project that still exists, so gc keeps it and says how many there
are.

## D101. A placed app or font is a clone of the store's file

`oku` places an app bundle or a font by cloning the file in the store on a
filesystem that clones, APFS, btrfs and XFS, and by copying its bytes on one
that does not, ext4 and NTFS among them. Both give the user a file of their own,
and a clone shares its blocks until either side writes. The clone keeps the
modes and the symlinks of the bundle, and oku lets the owner write in every
directory of the copy, which removing it again needs. `oku du` measures an app
by its size, since no filesystem says how many of a clone's blocks it shares,
and says so where a clone is possible.

Why: an app or a font has to be a real file, because Finder, Spotlight and the
font services do not treat a symlink as installed (B70, B71), so every app was
on disk twice, once in the store and once in `~/Applications`. On one machine
that was 7.7 GiB of 26.2 GiB, and each update of a large app wrote its whole
bundle again. The store already clones identical files (D95), so oku reuses that
call here. Placing Ghostty measured 3.6 s and 157 MiB of disk as a copy, and
1.4 s and 63 MiB as a clone, with identical modes, symlinks and code signature.

## D102. A git version source reads a host oku knows through its API

With `version.from = "git-tags"` or `"git-branch"` on github.com, gitlab.com or
codeberg.org, oku lists the tags, or reads the newest commit of the branch,
through that host's API. On any other host, and when the API gives an error or
no tag at all, oku runs `git ls-remote` or clones the branch as before. The API
answers carry an ETag, so a later lookup revalidates, and GitHub counts a 304
against no rate limit.

Why: `git ls-remote` measured 3.0 to 3.8 s against github.com and a bare clone
of a branch 3 to 6 s, each on every lookup, with no cache of any kind. The same
answers over the API took 0.34 to 0.79 s cold and a 304 after that. On one real
list of 74 packages `oku outdated` waited for those lookups last. The
answers are the same: for four repos the API listed the identical tag set that
`git ls-remote` did, 378, 86, 73 and 68 tags, and both ways named the same
commit for a branch. git stays for every other host, for a private repository
that only a git login can read, and for a host that rate limits, so no lookup
depends on an API being reachable.

## D103. An API answer is kept as a header line and a zstd body

Each file under `<cache>/oku/api` holds one line of JSON, the ETag, the Link
header, the media type and the length of the answer, and then the answer itself
packed with zstd. An answer without that length is from an older oku, and oku
asks the host for it again. `oku gc --cache` deletes an answer that no command
has read for 30 days, and reading one sets the time on its file.

Why: the body used to sit inside the JSON, which base64 made a third larger and
cost a full scan of the encoded text before the real parse. Over 500 answers of
one real cache that measured 249.7 MiB on disk and 1.504 s to read and parse.
The same answers as a header line and a zstd body take 14.2 MiB and 836 ms, and
packing all of them once costs 166 ms. Nothing deleted this directory before, so
it only grew. Fetching an answer again costs a single request, so 30 days
without a read is enough to drop it. An answer in the old format is fetched
again too, and no second reader stays behind for it.

## D104. A release lookup reads the newest page first

A lookup asks the host for the newest page of its release list, 100 releases on
GitHub and GitLab and 50 on Gitea, and picks the version from that. It reads the
other pages only when that page holds no version the list allows, and then picks
again from the whole list, up to 1000 releases. The memo of one command holds
both, so oku reads the later pages once even when several packages share the
repo. A tag list stays whole.

Why: a repo with many releases cost a request and a parse for every page on
every lookup, even though the version to install is almost always among the
newest 100. On one real list of 74 packages that was 22 requests for later pages
out of 90, and `anomalyco/opencode` alone had 9 pages, read four at a time, which
`oku outdated` waited for last. Reading the newest page first brought the same
run to 71 requests, 3 of them later pages and all three for a tag list, and
`oku outdated` from 5.2 to 9.1 s down to 4.0 to 4.9 s, with peak memory from
about 240 MiB to about 190 MiB. The reports were identical for every package.
A repo whose newest 100 releases are all nightlies still resolves, because the
first pick fails and the lookup then reads everything (B200).

Revisited 2026-10-10. GitHub's newest page holds 30 releases, and the whole list
is still read 100 to a page. GitHub builds the whole page before it compares the
ETag, so a 304 for 100 releases took 1.8 s for cli/cli and 2.1 s for
anomalyco/opencode, against 0.6 s for a smaller page. On a list of 78 packages
the report was the same and no lookup had to read further. A repo whose newest
30 releases hold no allowed version costs one more request, since the first
page of the whole list repeats them.

## D105. The download cache keeps a download for two days

`oku gc --cache` deletes a download that no install has read for two days, even
when a kept store path was made from it, and `--older-than` sets that age.
Reading a download sets the time on its file, so a download that installs still
read stays. A download of less than a day is never touched, since a run that has not
written its lock yet may need it.

Why: a store path already holds the unpacked content of its download, so the
cache was a second copy of every installed package that nothing ever deleted.
On one machine it held 7.5 GiB, of which 4.5 GiB belonged to store paths in use,
and a nightly `oku update` added about 1.1 GiB a day. Every download has its
digest pinned in oku.lock, so oku can fetch one again, and the case worth saving
the network for is redoing an install from the last day or two. A week of retention freed nothing on that
machine, since its whole cache was younger than a week. Two days freed 5.7 GiB
and leaves the cache at about two days of installs.

## D106. One command runs a package that is not installed

`oku run <ref>` starts a package's app, or its one program, without installing
it. There is no second command for a trial the desktop can see. An app in a
menu, in Spotlight or in "Open with" has to be placed, which is an install, so
that case is `oku add` and `oku remove`. If an expiring trial is worth having
later, it becomes a flag on `add`, not a verb of its own.

Why: the choice only has two questions, whether the package is installed and
whether the user wants one run or a session. `oku exec` is installed and one
run, the shell hook is installed and a session, `oku shell` is neither and a
session, and `run` was the empty cell. A second command for the same cell would
leave two commands with no rule for picking one. `run` starts the program in the
store itself, as the command of a macOS bundle already does. That keeps the
environment, the exit code and the signals, which `open` drops.

## D107. oku removes an app only once its system extension is off

oku does not delete an app in system scope while macOS has a system extension
or driver of that app turned on. It stops before the first change and asks the
user to turn the extension off from the app. Why: macOS runs the extension from
its own copy and keeps running it after the app is gone. Only the app itself
or MDM can turn it off, and `systemextensionsctl uninstall` needs SIP off.
A test with Tailscale on macOS 27 on 2026-09-29 showed this. A plain delete, a
Finder delete from a script and a drag to the Trash all left it on, and
`tailscale configure sysext deactivate` turned it off. oku reads the state from
`systemextensionsctl list`, so it removes an app that never turned its
extension on as before. oku runs no command of the app to turn it off, in line with D16.
An update is not stopped, because the new app replaces its extension when it
starts.

## D108. oku checks what the host must have and never installs it

`[host]` in a list names what the machine needs that oku does not install: a
program, a file, or a package of the distribution. `oku sync` and `oku doctor`
check it, and a missing entry is a warning with the command that gets it, not
a refusal. Why: D3 and the boundaries keep oku from driving apt, brew or
winget, since their state cannot be locked or rolled back, and only Debian,
Ubuntu and Arch keep old versions to lock against. A check keeps every oku
guarantee, and says up front what a build or a program will miss. It is a
warning and not a refusal, because nothing oku does becomes partial when the
host lacks something, and a new machine still gets everything else in one
sync.

oku maps no package names between distributions, since `libgl1` and
`mesa-libGL` are not one package, and with a wrong map oku would report a
check it did not make. The requirements that match the machine go into the generation, so
`oku doctor` checks them without reading the list.

## D109. A manifest names what its package needs of the host

A manifest may have `[host]`, with the keys of the list's. oku checks the
entries of each installed package and of its deps, and names the package, not
the dep, in a missing one. The user asked for the package, and `oku remove`
of the package drops them. A failed build appends the missing entries to
its error. Why: a build on macOS already relies on the command line tools, and
a missing one showed up only as a compiler error in the middle of a build. The
author knows what the package needs, so the manifest says it once for every
user, as with deps.

## D110. A release source can follow the release the forge marks as latest

`latest = true` under `[version]` makes the release that GitHub, Gitea or
GitLab marks as latest the newest for `github-releases`, `gitea-releases` and
`gitlab-releases`. oku reads that release and picks as if the version were a
range up to it, so the minimum release age and a second page of releases work
as before. A pin or a range the user writes picks from every release. Why: a
project that restarted its numbering leaves a higher version behind, as Throne
did with 4.3.7 before 1.3.1, and oku takes the highest. It is opt-in and not
the rule for every release source, because a maintainer sets the mark by hand,
and a repo that forgets to move it would hold every user back.

## D111. config.toml says where oku connects, and oku checks the dialed address

`[network]` in `config.toml` holds `deny_private` (true by default),
`private` and `allow`. Every Go client oku downloads with dials through one
function that resolves the host and connects only to an address the policy
allows, and a transport in front checks each request's host, redirects
included. Git is checked before it runs and follows no http redirect. Why: the
lock already pins what a download is, so a domain list adds little to
integrity. What a manifest still controls is where oku connects, such as the
cloud metadata address or a service on the LAN, and a host that resolves to a
public address once and a private one on the next lookup gets past any check
on the name. Checking the address that is dialed closes that. `private` is its
own key and not part of `allow`, because adding one LAN host to `allow` would
turn an empty list, which allows every host, into one that allows only it.
Only `config.toml` sets it, so a cloned project cannot widen it. Per-domain
prompts were declined: GitHub alone redirects through three hosts, and people
answer yes to prompts they do not understand.

## D112. A project installs only from sources the user trusted

oku asks the user to trust each source that a project's own `oku.toml` names,
before it reads the project's list. A source is who wrote the manifest: a
forge owner, a URL host, an npm scope, or another registry's package. Typing a
ref in `oku add`, `oku allow`, `--yes` and `[trust] sources` in `config.toml`
trust a source, and oku keeps the answer in the data directory. Why: a build
already asked before it ran a command. A prebuilt artifact did not, so a
cloned repo's `oku.toml` or an included list could install a program from any
ref. Trust is per source
and not per package, so that a project with twenty packages from one owner
asks once. The global list is the user's own file, and a dep or a nested
include is trusted with the source that named it, because its author chose it
and the lock pins what it resolved to. `oku allow` trusts the sources too,
since a user who allows a project has read its `oku.toml`, and `--yes`
trusts them so that CI, which already passes it, keeps working.

## D113. update shows what changed in an included list and asks

When `oku update` reads an included list fresh and its sha256 differs from the
lock, oku reads the pinned version again at its locked commit and prints a line
diff, each changed line under the table it is in. It asks on a terminal, and
refuses without one unless `--yes`. A list at a URL has no commit, so oku
prints the whole new list. Why: typing an include trusts the list as it was. A
list from a repo can place files, change settings and set variables, so what
its author adds later is a bigger risk than a new package source, and the source
check of D112 does not look at it. A line diff shows every table without oku
naming each kind of change, so a table added later is covered too. The lock
keeps no list text, since a commit already names it and a list at a URL is
rare.

## D114. The trust question names where a locked package downloads from

The source a user trusts is who wrote the manifest, and the manifest may
download from somewhere else, as a cask downloads from its vendor. oku reads
the download URLs from the project's `oku.lock` and names their publisher next
to each package, when it differs from the source. Why: a cloned project ships
its lock, and the lock already holds each platform's URL, so the question needs
no network and no manifest from a source the user has not trusted yet. A
package the lock does not pin gets no line. Resolving it first would move the
question after inference and version picking, into the parallel install. The
domain is not what the user trusts, because on a shared host anyone can
publish, and the manifest still decides the programs, deps and `[env]`.

## D115. A folder that one package fills is one link

On macOS and Linux, when only one package has files in a folder below a
tree's `bin` or `share`, the tree holds one symlink to that package's folder.
A folder that two packages have files in gets a link to each file. `bin` and
`share` themselves stay folders. Windows links every file. A folder link there
is a junction, and each one takes a `cmd` process to make.

Why: oku builds a new tree whenever a package changes (D96), and each link
takes an inode, or a 4 KiB block on ext4 when the target path is longer than 60
bytes. Nix's `buildEnv` links a folder that one package provides the same way.
On 2026-10-04 one global profile of 75 packages went from 898 entries in its
tree to 525.
||||||| parent of b8b6cc9 (feat(sigstore): check cosign signatures made with the developer's key)


## D116. A cosign key is a signing key, pinned like a minisign key

A manifest's `signing_key` may be a cosign public key, written as the base64
between the lines of its PEM. oku then checks the bundles and signatures that
the artifacts name against the key, through sigstore-go, and requires the
signature's entry in Sigstore's transparency log, as `cosign verify-blob
--key` does by default. oku looks up the entry of a signature without a bundle
in Rekor by the file's sha256. `oku.lock` pins the key like a minisign key
(D49) and records `verified = "cosign"`, ranked with the other signatures. oku
translates an `aqua:` entry with `--key` into a manifest that holds the key
itself, read from its URL at the newest release, and never the URL.

Why: 14 entries of the aqua registry check a signature by the developer's own
key, and oku dropped those checks. The manifest holds the key as text, so a
release whose key changed stops `oku update` until `--accept-key`, even when
the key sits in the same release as the files. oku would read a URL in the
manifest again at each install, so whoever controls the release would also
control the key. One line of base64 keeps the key a plain string, so the lock
and `oku.toml` pins compare it as they compare a minisign key. Requiring the
log matches cosign's default, so an entry that passes `--insecure-ignore-tlog`
stays out.

## D117. GitHub's own Sigstore signs the attestations of private repos

A bundle whose certificate names "GitHub, Inc." as its issuer comes from
GitHub's own CA. oku checks such a bundle against GitHub's trust root and
requires a timestamp of GitHub's timestamp authority, with no transparency
log. oku reads that trust root through TUF from `tuf-repo.github.com`,
starting from the `root.json` that the gh CLI embeds, which oku embeds too.
oku checks every other bundle against Sigstore's public instance as before.

Why: GitHub keeps the attestations of a private repo out of the public log, so
it signs them with a Sigstore of its own, and oku failed on every one. The
gh CLI's `gh attestation verify` picks the trust root by the same issuer and
requires the same timestamp. The workflow, repo and ref checks stay the same, since
GitHub's certificates carry the same fields.

## D118. A Linux build runs as the user, with no capabilities

The Linux sandbox maps the user's own uid and gid into the user namespace, not
uid 0. The init process keeps only `CAP_SYS_ADMIN`, as an ambient capability,
to make its mounts. Before it runs the build command, it clears the ambient,
bounding and inheritable sets and sets `no_new_privs`, so the command starts
with no capability, also when the user runs oku as root.

Why: as root of its namespace with every capability, a build could unmount
the tmpfs that hides the home directory, `/tmp` and `/run/user`, and read the
real ones, the ssh-agent socket and the user's D-Bus among them. A process
without capabilities cannot unmount, and a namespace it creates itself sees
those mounts locked.

## D119. oku.toml is strict

oku refuses a list that has a table or key it does not know, at the top or in
a package's entry. It also refuses a value of the wrong type and a ref with
`@version`. A refused list changes nothing. Why: the user writes the list for the oku they run, so the
newer-oku case of D27 does not apply. A misspelt `[package]` emptied the list,
so a sync removed every package, and a misspelt or mistyped `version` or
`signing_key` dropped a pin without a word.

## D120. Nothing half done keeps a name oku would use

oku builds a generation under `.tmp-gen-<n>` and renames it into place when its
state file is written. It deletes a store path, a generation or a tree of links
by renaming it to a `.tmp-` name in the same directory first, and `oku gc`
deletes such names. Where the rename fails, as on Windows for a store path
whose program runs, oku deletes `oku-meta.toml` first, and it uses a store path
only when that file is there, since oku writes it last. Why: a killed oku left
a generation without its state file, which broke `generations`, `gc` and
`rollback` for good, and a half deleted store path that a later install reused
because it existed.

## D121. The hook keeps the old values in an unexported shell variable

The prompt hook keeps the values that a project replaced or unset in a shell
variable that it does not export, `_oku_hook_saved`, and passes it to
`oku env` alone with a marker. Programs see only `OKU_HOOK_CHANGED`, the names,
which `oku exec` unsets when it does not set them itself. A shell whose hook
text an older oku wrote sends no marker, and `oku env` exports the values for
it as before. Why: the exported `OKU_HOOK_SAVED` held the value that a line
such as `GITHUB_TOKEN = false` hid, so every program in the project could read
it. `oku exec` loses the old value of a variable that a project changed, and
unsets it, which keeps a secret from an agent that `unless` names.

## D122. A file at a full commit SHA is read without asking the host

oku reads a forge file at a full commit SHA from the answer it kept, with or
without an ETag. For a `git+` ref whose commit the cached clone holds, oku
checks the commit out without `git fetch`. A branch, a tag or a short SHA still
asks the host. Why: sync and `oku update <name>` read the locked manifest of
every package they keep. Each `github:` package with its own manifest cost a
304 round trip, and each `git+` package cost a `git fetch` of about 0.9 s, for
an answer that cannot change. On a terminal each of those reads drew a line for
a moment, so updating one package flashed lines for the others.

## D123. A list's when may name a host, and the lock stays per platform

`when` in `oku.toml` takes `host`, the machine's short host name or `OKU_HOST`.
It limits a package or a file to that machine. The lock keys its pins by
platform as before, and a package for another host is pinned for this
platform too when `[lock] platforms` names it. A manifest refuses `host`. Why:
a machines repo often differs from one machine to the next, such as a work
laptop that needs a VPN client. A host in the platform key would split the lock by machine and break
`sync --locked` on a new one. Keeping the pins per platform lets any machine
of that platform check them.

## D124. A when on an include scopes its entries, and oku still reads the list

An `include` item may carry a `when`. oku adds it to the `when` of every
package and file the list and its own includes name, and leaves out an entry
or a nested include that can never match. oku still fetches and pins the list
on a machine the `when` leaves out. `[vars]`, `[secrets]`, `[host]` and the
settings tables, which have no `when`, apply only where the include's holds.
`[runtimes]` is refused under a `when`. Two scoped lists that name one package
must agree on it, and it then applies where either holds. Why: a machines repo
can keep one list per machine, such as `work.toml` and `home.toml`, instead of
writing the same `when` on each entry. Skipping the fetch on another machine
would make `oku.lock` differ from one machine to the next. A runtime changes
the manifest oku infers, which the lock pins for every machine. If the later
scoped list won, oku would stop installing a shared package such as `git` on
the first machine and say nothing.

## D125. add has --dry-run alone, and --plan is gone

`oku add --dry-run` prints what oku found for a ref and what `add` would do,
and changes nothing. oku drops `--plan`, which did the same, with no alias.
The output ends with `dry run: nothing was changed`, as on the other commands.
Why: #452 gave `remove` and `rollback` `--dry-run`, so every command that
changes the machine now takes the same flag for a preview. A second flag on
`add` for the same output added a line to the help and nothing else. oku is
alpha, so a script that still passes `--plan` gets an unknown flag error.

## D126. oku diff compares generations or locks, and reads versions per platform

`oku diff` takes generation numbers or lock paths, never one of each, and
prints rows of kind, name, change, before, after and a note, as text,
`--json` or `--markdown`. `oku generations` builds its short change column
from the same rows, so the two never disagree. For a lock it compares the
version each platform pins, so a version that moved on one platform and not
the others still gets a row. It compares deps by ref under their package. A package whose manifest,
commit, tag commit or downloads changed at the same version reads `repinned`.
Why: a bot that runs `oku update` wants the changes for the pull request body,
which the lock in git before and after gives without a generation. Comparing
the package's version alone would hide a platform pin or a dep that moved
under an unchanged package. `--exit-code` is left out, since `sync --dry-run
--exit-code` already tells CI that something differs.

## D127. A dry run shows file diffs with --diff, from the generation's text

`--diff` on a dry run compares the text that the active generation and the
planned one hold for each file, so the diff never needs a secret's value. A
generation keeps a placeholder where a secret goes, and oku prints it as the
template names it. Two lines of context surround each change. The diff is
opt-in because B167 promises that a dry run in a pipe prints only its would
lines, and the diff of a long file would put hundreds of lines between them. A text whose old and new line
counts multiply past four million prints a note in place of a diff, because
the line diff keeps a table of that size.

## D128. sync merges a conflicted oku.lock from git's index

`oku sync` merges an `oku.lock` that holds git merge conflicts. It reads each
side whole with `git show :2:` and `:3:`, takes the newer version of a package
that both sides pin, the union of platforms and deps at the same version, and
the first side's pin of an included list. It writes the result as an adopted
lock, so a dry run or a failed sync restores the conflicts, and then syncs,
which checks every pin as any sync does. Why: when two machines each run
`oku update` and push, the second pull conflicts in the lock, and merging
pins by hand means matching versions, URLs and checksums across both sides. The lines outside the markers are already a
line merge of both sides, so rebuilding each side from the markers can pair
one side's version with the other side's download and checksum. A live test
did that, and the sync then trusted fd on first use. git's index holds the two
files intact until the conflict is resolved, so oku refuses when it no longer
does.

## D129. PowerShell completions are a fourth shell, and generate may skip them

`completions` takes `pwsh` beside fish, zsh and bash. The conventional file is
`_<bin>.ps1`, the name clap gives it and the one ripgrep ships.
`generate` runs a fourth time with `{{shell}}` as `powershell`, the word clap
and cobra take. When that run fails or prints nothing,
oku leaves PowerShell out and installs the rest. Why: product.md promises
shell completions from packages, and PowerShell loaded only oku's own. A
manifest written for three shells installed before, and a program that knows
no PowerShell must not start to fail. The hook dot-sources each script in a
foreach statement, because a pipeline would run each one in a scope of its own.

## D130. A service with a schedule is a job, in two forms every manager has

`[[service]]` takes `schedule = { every = "<n>m|<n>h" }` or
`{ at = "HH:MM", weekdays = [...] }`, and nothing richer. launchd renders them
as `StartInterval` or `StartCalendarInterval` without `RunAtLoad`, systemd as a
oneshot unit and an `oku-<name>.timer` with `Persistent=true`, and Task
Scheduler as a repeating `TimeTrigger` or a `CalendarTrigger` with
`StartWhenAvailable`. `service = true` turns the schedule on, `service start`
runs the job once now, and `service stop` ends a run, so neither changes the
schedule. A job takes no `restart`, and `service status` calls it `idle`
between runs. Why: these two forms are what all three managers express, and
Task Scheduler, the narrowest, has no cron syntax, so a richer grammar would
work on two OSes only. On macOS a job whose schedule is off loads its schedule
for the session when started, because launchd runs a job only by loading it.

## D131. `interactive` asks for the scheduling of an app, and only that

`[[service]]` takes `interactive = true`, which writes `ProcessType`
`Interactive` into the launchd plist and `<Priority>4</Priority>`, normal, into
the task. For systemd it writes only the session binding of D132, and it
writes no `Nice` anywhere. A job with a
`schedule` refuses it. Why: launchd throttles the CPU and I/O of a job that
names no `ProcessType`, which made neru's overlay stutter as an oku service.
With `ProcessType` alone the stutter was gone, and launchd.plist(5) prefers
`ProcessType` to `Nice`. Task Scheduler runs a task below normal priority
unless it names one, so a Windows task gets normal, the priority of an app. A
negative nice would put the service above every app rather than level with
them, and a user systemd unit cannot set one. systemd does not throttle a
service against an app, so Linux has nothing to undo. A boolean covers the one
case seen, and can become an enum if `Background` or `Adaptive` ever has a
user. A job refuses it because it runs with no one waiting on it.

## D132. On Linux `interactive` also waits for the graphical session

An `interactive` user unit on Linux binds to `graphical-session.target` with
`PartOf`, `After` and `WantedBy`, as systemd.special(7) describes for session
services, and without the `Requisite` that #487 proposed. The target has
`StopWhenUnneeded=yes`, and `Requisite` counts as a need. With a fake session
unit on systemd 257, the target and the service stayed up after the session
ended with `Requisite`, and both stopped without it. `Requisite` only guards
a start with no session, and `oku service start` refuses that itself. Why: a
program that draws UI or handles input needs `WAYLAND_DISPLAY` or `DISPLAY`,
which exist only once the compositor starts the session. A unit under
`default.target` started before them and failed (#487). Reusing
`interactive` keeps one key for one kind of program, where a separate
`session` key would make such a manifest set both. oku refuses it for a
system service, because the system manager has no graphical session.

## D133. The JSON Schemas are written by hand and released with the binary

`schema/` holds one schema for `oku.toml` and one for manifests. Nothing
generates them from the Go structs, because the keys with more than one form,
such as `bin`, `when`, `[env]` and a package entry, decode to `any` and Go code
checks them. A test compares the schemas with the parsers instead. Where the
two could differ, the schema accepts more, because an editor that marks a correct
line is worse than one that misses a mistake. It still refuses a value that oku
reads and ignores, such as an empty string for a key with a few fixed values.

Editors read them from the newest release, not from `main`, where the schema
may name a key that no release knows.

## D134. The macOS sandbox names the services a build may reach

The profile denied system services by name: LaunchServices, the pasteboard,
`cfprefsd` and `securityd`. A build could still search the user's home with
Spotlight, and reach the service that downloads for other programs from a step
without the network. The profile now allows four services, and four more for a
step with the network. It denies every other one. Why: macOS has hundreds of
services and each release adds some, so a list of the harmful ones is never
complete. C with a code signature, Swift, a Python extension, and packages from
npm, PyPI, Go and Cargo all built with this list. Builds that need full Xcode
were not tried.

## D135. The Linux sandbox names the kinds of socket a build may open

A build without the network could connect to a `vsock` listener outside the
sandbox, since the network namespace does not cover `vsock`. A seccomp filter
now allows Unix, IPv4, IPv6 and netlink sockets and refuses every other kind. It
also refuses `io_uring`, which can open a socket that the filter does not see,
and `socketcall`, whose arguments a filter cannot read. Why: the kernel has over 40
kinds of socket, and a list of the harmful ones is never complete. The cost is
that a 32-bit program that uses `socketcall` has no sockets in a build.

## D136. On macOS oku ends leftover processes from inside the sandbox

A process that started a session of its own ran on after its build step. When it
still had a file of the package open, it could change that file after oku had
hashed and installed the package.

oku now runs each step through `oku sandbox-init` inside the sandbox. When the
step ends, `sandbox-init` sends SIGKILL to every process of the machine, and the
sandbox refuses the signal for each process outside it. Before the step starts,
`sandbox-init` checks that the sandbox refuses it a signal to oku. Why: macOS has
no pid namespace and no list of the processes in a sandbox. A build can kill
`sandbox-init`, and the step then fails. The cost is about 12 ms for each step.

## D137. oku writes a setting again after something else changed it

`sync`, `update` and `rollback` read each setting that oku wrote, and compare
its value and type with the ledger. oku reads each domain once. When a setting
differs or is gone, oku writes the value of the list again and names the key. A
file that the user edited stops the change instead (B533). Why: apps and System
Settings rewrite settings without an edit by the user, so a stop would block
many syncs. The list still holds the value to write. An edited file may be the
only copy of the edit.

The active generation already holds the value, so oku makes no new one. The
ledger keeps the value from before the first write (D62). It does not record the
value that oku replaces here. `pending.toml` holds that one, and a revert (D59)
puts it back after the ledger sync.

`add` and `remove` leave settings alone, as they do not read the tables of the
list.

## D138. A merged JSON key is a setting whose domain is the file

A `merge` entry owns single keys of a JSON file that an app also writes. The
ledger and a generation hold each key as a setting (D62). Its domain is `json:`
and the path of the file, and its key is a JSON pointer. Why: settings already
keep the value from before oku and come back on `rollback`. oku also undoes them
after a killed change (D59), and writes them again after a change outside oku
(D137).

An array is one value. Why: two arrays have no merge that is right for every
app, and the user could not remove an element that the app added.

A merge takes no secret, because the ledger and a generation keep each value as
plain text. The ledger also holds the old values of a file that may be private,
so oku writes `exposed.toml` and `pending.toml` with mode `0600`.

oku edits the file with `github.com/tailscale/hujson`. Why: `encoding/json` drops
the comments and the order of the keys, and many apps take JSON with comments.
The module has no releases, so `go.mod` names a commit.

A target may exist before the first sync, which B137 refuses for other entries.
Why: the app made the file, and oku can undo each key it sets. oku does not merge
TOML, YAML and INI files until someone asks.

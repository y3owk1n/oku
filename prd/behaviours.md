# Behaviours

What oku promises. Each line is testable through the CLI. The tag is the build
order step in `prd/product.md`.

## Install and remove

- B1 [1] `oku add ./pkg.toml` realizes the artifact matching the host selector
  and its `bin` entries run from the profile `bin`.
- B122 [1] A `bin` entry that is a table makes oku write a program that runs
  `run` with `args` before the user's arguments. `run` may name a runtime dep,
  and that dep stays out of the user's profile.
- B277 [1] A program from a `bin` table finds the programs of its runtime deps
  on its `PATH`, and never those of its build deps.
- B209 [1] A `bin` table with `name` and `path` exposes the file at `path`
  inside the package under `name`, in an artifact and in an `install` step.
  A table with both `path` and `run` fails `oku manifest lint` and `add`.
- B128 [1] In `[env]`, `{{pkg}}` is the directory that holds the package's
  files, which for an artifact is the unpacked download.
- B2 [1] An artifact whose download does not match its sha256 is rejected and
  nothing enters the store or profile.
- B644 [1] A damaged or crafted tar, zip, 7z, deb or rpm gives an error. oku
  does not crash on it, and writes no file and no link that leads outside the
  package.
- B561 [1] A zip unpacks every file with its mode and the time the archive
  gives it, and its links. When it names a file twice, the later entry wins.
- B247 [1] An archive with a symlink that leads outside the package, when
  followed through the other links of the package, is refused and nothing
  enters the store.
- B3 [1] A manifest with no matching artifact and no `[build]` fails with an
  error naming the host platform.
- B4 [1] `oku remove <name>` drops the package from the profile. Its store
  path stays until `gc`.
- B195 [1] `oku remove` takes several names and drops them in one generation.
  A name that is not installed stops the command before anything changes.
  A name given twice counts once, and an empty name fails.
- B570 [1] `remove` and `rollback` take `--dry-run`, which prints what would
  change and changes nothing, and `--system` with `--yes`, which applies
  system scope as `sync --system` does.
- B227 [1] On a terminal a table fits the width: the last column wraps under
  itself, oku cuts another column that must give room and ends it with an
  ellipsis, and under 60 columns a table whose rows do not fit side by side
  prints each row as a block of label and value lines. A pipe gets the same
  text as before.
- B228 [1] On a terminal `sync` and `update` print a row for each package as
  it is ready, above the waits still running. Its mark says what changes: a
  green plus for a new package, an arrow for a new version, a tilde for the
  same version changed, a dim dot for a pin on another platform and a red
  minus for a package that left. Only the closing line has a check, so a run
  that fails shows none. In a pipe the summary table at the end is unchanged.
- B229 [1] Once the user answers a build approval, the prompt goes and one
  line stays: a check with `approved <name> <version>`, or an x with
  `rejected <name> <version>`.
- B231 [1] On a terminal every line for something that finished starts with
  a green check, and a line for something removed with a red minus: the
  files, settings, apps and services a change placed, the store paths `gc`
  deleted, the packages `cache push` packed, and the closing line of `add`,
  `remove`, `rollback`, `gc`, `sync` and `update`, which says `done in <time>`
  with what the profile holds. In a pipe the lines are unchanged.
- B233 [1] On a terminal no row of a table ends in spaces, and a first
  column with no header, such as a generation's number, titles its block when
  the table stacks.
- B234 [1] On a terminal a label and value list wraps a long value under
  itself, a note, an error or a `doctor` line wraps under its text, and the
  help reflows its text and lists each flag's description beside it, or under
  it when two columns do not fit. A pipe gets the text unchanged.
- B235 [1] A command names its project on stderr once. On a terminal the
  rows of `sync --dry-run` start with a yellow tilde, not a check.
- B439 [1] On a terminal each line of a dry run starts with a yellow tilde,
  and its closing `dry run:` line is dim. `gc` starts each removal with a red
  minus and its closing line with a check. `source`, `cache`, `key trust`,
  `key revoke`, `allow`, `deny`, `adopt`, `manifest init`, `manifest bump`,
  `setup` and `self uninstall` print a check before what they did and a minus
  before what they took away. A note of what they left starts with `!`.
- B440 [1] `--json` on a command that has no JSON output fails with
  `oku <command> has no --json output` before it does anything. `oku add`,
  `sync`, `update`, `remove`, `rollback` and `gc` take it only with
  `--dry-run`, and `self update` only with `--check`. `manifest lint --json`
  prints a list of
  `file`, `errors` and `warnings`, and still exits with 1 on an error.
- B571 [1] With `--json`, a dry run of `sync`, `update`, `remove` or
  `rollback` prints a list of what would change, `[]` for nothing, and
  `self update --check` prints the running and the newest version and whether
  a newer one is available.
- B572 [1] `oku gc --dry-run --json` prints what gc would remove, by projects,
  generations, store paths, temporary files and cached files, with the bytes
  of each and in all. An empty part is `[]`.
- B465 [1] A list in `--json` output is `[]` when it is empty, never `null`,
  and `why --json` of a name nothing uses fails as the text form does.
- B441 [1] On a terminal `manifest lint` starts an error with a red cross, a
  warning with a yellow `!` and a file with no errors with a check, and
  `manifest test` marks each step and its closing line. A pipe keeps the
  `file: error: text` lines.
- B442 [1] An error names what to do next. An unknown flag adds
  ``see `oku <command> --help` ``. `why` of a name it does not find points at
  `oku list`. A forge ref whose repo is not there fails with
  `there is no repo at <url>`, and oku does not infer a manifest for it.
  `self update --check` names the command that takes the newer version, with
  the flags that chose it. `self update` marks what it did with a check.
- B492 [1] An alias runs the command it stands for, with the same arguments
  and flags. `install` runs `add`, `rm` and `uninstall` run `remove`,
  `upgrade` runs `update` and `self update`, `ls` runs `list` and `show` runs
  `info`. Under `service`, `source`, `cache` and `key`, `ls` runs `list`.
  Under `source` and `cache`, `rm` runs `remove`.
- B236 [1] `oku add` takes several refs and adds them one after another, one
  generation each, and says once how to run their programs, with "it" for one
  package and "them" for several. A failure stops
  it and keeps the packages added before. `--asset` and `--bin` take one ref.
- B241 [1] Each generation records the generation it replaced. `generations`
  shows what changed from that one, and starts the line with `from <n>,`
  when it is not the one numbered before, as after a rollback. `--json`
  gives it as `from`.
- B346 [3] A generation whose replaced generation `gc` deleted says
  `replaced <n>, which is deleted` in place of what changed. A number is never
  used twice, so after `gc` the next change takes the number after the
  highest one.
- B242 [1] When several packages no longer match `oku.lock`, `sync` and
  `update` finish the others, list every drifted package, and end with one
  `oku update` that names them all, with the names the command was given.
  When a terminal already got a checked row, the error says that nothing was
  installed.
- B237 [1] On a terminal each `command` in a hint, a note, an error or a
  `doctor` line is in colour without its backticks, and the lines of an
  error after the first are not dimmed. A pipe keeps the backticks.
- B438 [1] On a terminal a note starts with a yellow `!`. Notes say that oku
  undid a change that did not finish, that it skipped services, settings or a
  source, that the programs `oku add` installed are not on `PATH`, that a
  release is too new for `self update`, and that the key from `key generate`
  has no password. The wait for another oku process is a wait line, which goes
  away once the command goes on. A pipe gets the text alone.
- B238 [1] On a terminal `sync` prints one note that names the packages
  whose manifests oku inferred from the same kind of source. A note about a
  download with no published checksum shows the first 12 characters of its
  sha256. `info` shows the first 12 characters of the commit and says in
  words how oku installed the package.
- B239 [1] When a rollback activates a generation that holds a package the
  list no longer names, it says the next `sync` removes it again and which
  `oku add <ref>@<version>` keeps it at the version it held. A list with includes gets no such note.
- B568 [1] When the list's `version` of a package leaves out the version that
  a rolled-back generation holds, the rollback says the next `sync` moves the
  package again and which `version` keeps it.
- B240 [1] A first `sync` of a list with nothing in it writes no generation
  and says there is nothing to sync. A run under a second reports its time in
  milliseconds, not `0s`.
- B196 [1] `oku which <program>` names the package and version that provide a
  program in the profile and the file in the store it runs. Inside a project
  it looks in the project's profile, then in the global one. On Windows the
  entry is a shim, and the answer names the file that its spec starts. It warns
  when another program earlier on PATH runs in its place. It fails for a program
  oku did not install, saying what PATH runs. It fails for one in the profile
  whose file it cannot read, saying why.
  An empty name, `.`, `..` or a path is no program name and fails.
- B5 [1] `oku list` shows name, version and ref for the active list.
- B6 [1] A failed install leaves the previous profile active and unchanged.
- B7 [1] `man` and `completions` entries appear under the profile `share`.
- B214 [1] `completions = { generate = "..." }` on an artifact runs the command
  once per shell in fish, zsh, bash, powershell with `{{shell}}` substituted,
  after unpacking and before linking, with the package's `bin` first on PATH,
  and writes each stdout under the profile `share/completions` as
  `<bin>.fish`, `_<bin>`, `<bin>.bash` and `_<bin>.ps1`. It needs the same approval as a build, and
  `oku.lock` records `commands = true` for the platform.
- B215 [1] A generate command that exits non-zero or prints nothing fails the
  install, and the error holds the expanded command and its stderr. Nothing
  enters the store. For powershell it leaves PowerShell out instead.
- B216 [1] `completions = "<dir>/"` names the four conventional files under
  that directory, links the ones that exist, and fails when none do.
- B580 [1] A package delivers PowerShell completions: a table takes `pwsh` or
  `powershell`, a directory finds `_<bin>.ps1`, and generate runs with
  `powershell`. They land under the profile `share/completions/pwsh`. A table
  that names both `pwsh` and `powershell` is refused.
- B206 [1] A man page that a build installs under `{{prefix}}/man` appears
  under the profile `share/man`, the same as one under `{{prefix}}/share/man`.
- B8 [1] oku never requires root outside system scope, and writes only under
  its config, data and cache directories, `oku.toml`, `oku.lock`, the per-user
  exposure locations in `prd/architecture.md`, and the targets and settings
  that the global list names.
- B9 [1] Two packages exposing the same `bin` name fail the second install
  with an error naming both.
- B289 [1] `oku add <ref> --dry-run` prints the version, the download or build
  for this machine, how oku checks it, the programs, and whether the manifest
  runs commands. It checks that the files add downloads are there, and fails
  where add would fail. It writes no list, lock, store entry or generation,
  and does not wait for another oku process. `--json` prints the same fields.

## Refs, list and lock

- B418 [2] oku sends `GH_ENTERPRISE_TOKEN`, `GITEA_TOKEN` and
  `GITLAB_SERVER_TOKEN` only to a host that `[forge] hosts` in `config.toml`
  lists with that kind. Any other host gets no token, and oku does not ask
  `gh` for one, since `gh` answers with `GH_ENTERPRISE_TOKEN`.
- B419 [2] A download follows no redirect to a `file://` URL and none from
  https to another scheme, and fails naming both URLs.
- B420 [2] Only a manifest that is a file on this machine, or in a
  `git+file://` repo, may name a `file://` URL, a local repo as `source.git`
  or as the `repo` of `git-tags` or `git-branch`, or a local signature or
  provenance file. Any other fails before a download.
- B540 [2] A manifest file inside a project may name a `file://` URL or a
  local repo only inside that project, after oku follows links. One that names
  anything else fails before a download.
- B610 [2] The git config of the folder oku runs in, and of a repo around it,
  does not apply to the git that oku runs. A relative repo in a manifest file
  starts at the folder of that file.
- B538 [2] A manifest from a ref of another machine fails before a download
  when a download, a checksum or signature file, a git repo, or a `page`,
  `redirect` or `sparkle` version source names `localhost` or a loopback
  address. A
  manifest on this machine, or served from this machine, may name one.
- B421 [2] A manifest or list ref over plain `http://`, or `git+http://`, to
  another machine is an error. `http://127.0.0.1` and `localhost` work.
- B467 [2] oku connects to no private address: loopback, RFC 1918,
  `100.64.0.0/10`, link-local, `fc00::/7`, unspecified or multicast. It checks
  the address it dials, after DNS, on every redirect. A URL whose own host is
  `localhost` or a loopback address works, and a redirect to one from another
  host does not. `[network] private` in `config.toml` names the hosts that
  may, the hosts of `caches` and `[forge] hosts` may, and
  `deny_private = false` turns the check off.
- B468 [2] With `[network] allow` in `config.toml`, oku connects only to the
  hosts it lists, `*.example.com` for subdomains, plus this machine and the
  hosts of `caches` and `[forge] hosts`. The refusal names the host, the key,
  and the redirects that led there.
- B469 [2] oku checks a git URL's host against `[network]` before it runs
  `git`, and git follows no http redirect.
- B620 [2] Before it runs git, oku refuses a git URL that starts with a
  transport, such as `http::https://example.org/x`, and a git URL without a host.
  The trust question for a project's manifest shows such a URL in full.
- B621 [2] git-lfs downloads nothing when oku reads a manifest or a list. For the
  files that a list places and for a build source, git-lfs asks the repo's own
  server and ignores the server that the repo's `.lfsconfig` names.
- B470 [2] A `redirect` version source and a private GitHub release download
  follow the redirect rules of B419.
- B558 [2] When one address of a host drops connection attempts, oku reaches
  the host on its other addresses. oku dials an IPv4 address 0.3 s after an
  IPv6 address that has not answered, so a broken IPv6 route does not stall a
  request.
- B422 [2] `oku manifest lint` fails on an artifact or a build source at an
  `http://` URL without a `sha256`.
- B431 [2] A `file://` URL names a file of this machine: `file:///C:/x` a
  drive and `file://server/share/x` a share on Windows, and `file:///x` a path
  elsewhere. A missing file is a 404.
- B423 [2] A git collection reads its manifests inside the clone, so a manifest
  file that is a link out of the repo reads nothing outside it.
- B10 [2] `add` accepts file, https, `github:`, `codeberg:`, `gitea:`,
  `gitlab:`, `npm:` and `git+` refs. An `@` inside the file name of an https
  ref, as in `tool@2.toml`, is part of the URL.
  A ref with a scheme oku does not know, such as `gihub:`, fails and names
  the schemes, unless a file has that name. A `#` with nothing after it fails.
- B114 [2] `github:host/owner/repo` reads a GitHub Enterprise Server at `host`.
  oku sends it `GH_ENTERPRISE_TOKEN` when `[forge] hosts` lists it, and never
  `GITHUB_TOKEN`.
- B254 [2] Without `GITHUB_TOKEN`, oku sends GitHub the token that
  `gh auth token --hostname github.com` prints, when `gh` is on `PATH`. An
  Enterprise Server gets the one gh holds for its host.
- B115 [2] `codeberg:owner/repo` and `gitea:host/owner/repo` fetch, infer and
  list releases the way `github:owner/repo` does, with
  `version.from = "gitea-releases"`. oku sends `CODEBERG_TOKEN` to codeberg.org
  only.
- B116 [2] `gitlab:group/project`, with any depth of subgroups, fetches, infers
  and lists releases the way `github:owner/repo` does, with
  `version.from = "gitlab-releases"`. oku sends `GITLAB_TOKEN` to gitlab.com
  only.
- B11 [2] `add` writes the package to `oku.toml` and its resolution to
  `oku.lock`.
- B12 [2] `oku sync` makes the profile match `oku.toml`: missing packages are
  installed, undeclared ones are dropped, locked versions are used.
- B178 [2] `sync` and `update` install 16 packages at once, or the number in
  `OKU_PARALLEL`, and build one package at a time. `outdated` looks up the
  versions of the same number of packages at once. A package the store holds
  at its locked checksum is not checked against its server again.
- B13 [2] `sync` stops with an error when a fetched manifest's hash differs
  from the lock. `update` clears it.
- B14 [2] A checksum learned on first use is written to the lock and enforced
  afterwards.
- B15 [2] `sync` on a platform missing from the lock resolves it and appends a
  platform entry without touching existing ones.
- B179 [2] `[lock] platforms` in the user's own list names platforms. `add`,
  `update` and `sync` pin every package for each one that its `when` matches,
  from any host. The entry holds the artifact's URL and its sha256 from the
  manifest, else from `sha256_url`, else from a download that oku hashes,
  never unpacks and reports as a first use. For a platform with no artifact
  oku pins a build when the manifest has one for it. B271 to B273 cover a
  platform with neither.
- B180 [2] Without `[lock]`, `add` and `update` pin the host alone, in the
  global list and in a project. Another platform gets its entry when a machine
  of that platform syncs (B15).
- B330 [4] `oku add --when os=...,arch=...,libc=...`, once per table, writes
  that `when` to the list. When it leaves out the host, `add` pins the
  package for the `[lock]` platforms it matches and installs nothing, and
  with no such platform it fails. A `when` that matches no platform, or a
  value that is no key=value pair, fails.
- B331 [2] A go or cargo vendor step with a `when` gives another `[lock]`
  platform the vendor digest of the build on this machine when the same
  vendor steps match both.
- B332 [2] Every build of a `pypi:` package asks uv for the wheels of a fixed
  platform: manylinux 2.28 on Linux with glibc, musllinux with musl, macOS 13
  on macOS, and the MSVC target on Windows. The digest does not depend on the
  machine's glibc or macOS, so a pin from another platform matches.
- B333 [5] A manifest dep takes `when`. Each entry is installed on the
  machines it matches and pinned for the `[lock]` platforms it matches, so
  the same dep listed twice pins one version per platform, and `sync
  --locked` accepts the lock. An entry that neither the machine nor
  `[lock]` matches keeps what another machine pinned for it. Two entries of
  one dep that both match a platform are refused.
- B592 [5] oku pins the build deps of a package for the platforms that build
  it, and only those, whichever machine syncs. A machine that downloads
  the package still pins them for a `[lock]` platform that builds it, so
  every machine writes the same lock and `sync --locked` accepts it.
- B334 [5] A dep inferred from a repo without a manifest, with a version
  range, is inferred from the release that the range picks, so an older
  release that names its files another way installs, and a release with
  nothing for the platform says so.
- B335 [4] A github.com release download that answers 404, such as one of
  a private repo, is downloaded through the API with `GITHUB_TOKEN` when
  the token is set. The token never goes to the host that the API
  redirects to, and without a token the 404 stands.
- B337 [4] `cask:owner/tap/token` translates the cask `Casks/<token>.rb` of
  the GitHub repo `owner/homebrew-tap` from its Ruby, without running it:
  version, sha256 per arch, url with `#{version}` and `#{arch}`, `on_arm`
  and `on_intel`, string variables, and the stanzas that place files. A
  binary whose target is a completions folder is no program. A cask that
  picks values with Ruby logic is refused, and a missing cask names its tap.
- B336 [4] `scoop:owner/repo/name` translates the Scoop manifest `name`
  from the bucket in that GitHub repo, from `bucket/` or the top, and names
  the bucket when it lacks the manifest.
- B338 [4] A cask livecheck whose `strategy :json` or `:xml` block reads
  fields of the feed, fields of each item of a list, a regex match over a
  field, or keys of a property list, and returns them joined with commas,
  translates into `from = "page"` with `json` and, for a match, a `regex`,
  and so does a block of one line that reads a field, a field of each item,
  or a list joined with dots. A
  `#{version...}` in the livecheck URL takes the cask's version.
- B339 [4] `from = "page"` with `json` reads the values at those paths of a
  JSON answer or an XML property list, one candidate per item of a `*`
  list, and takes the newest. A list value is its items joined with dots, and
  a number keeps its digits as written.
  Without `regex` the values joined with `join`
  are the version, with it the values one per line are what it reads. `json`
  beside another `from` fails.
- B358 [5] `sync` of an `npm:` package whose build is in the store installs
  no tree and runs no build.
- B340 [5] After an npm step installs its tree, oku finds the packages with
  an install script or a `binding.gyp`. For an `npm:` ref it installs the
  tree once with no scripts before it asks, names them in the translated
  manifest's `scripts`, and asks once, listing them, before any runs. One
  build runs them and leaves one store path. A manifest that leaves one out gets a warning, and a name in
  `scripts` that is no package of the tree fails the build. A wrapper whose
  program is a native binary runs it directly, not through its interpreter.
- B182 [2] oku pins a package whose `when` leaves out the host, with its deps,
  for the lock platforms that `when` matches, and installs nothing of it.
  `sync` does that when the lock has no entry for its ref, or with `[lock]`
  when a named platform is missing, and `update` always. `sync` keeps an entry
  that already pins the package and does not read its manifest.
- B187 [2] A build that oku pins for another platform holds `impure`, the
  source archive and its sha256, and the `vendor_sha256` of the host's build
  when every vendor step is `go` or `cargo` and has no `when`. oku pins again
  an entry that only says `strategy = 'build'`.
- B188 [2] oku keeps the `vendor_sha256`, the source pin and `impure` of a build
  in the lock when the store or a cache already holds that build. `update` of a
  build that did not change writes the same lock.
- B190 [2] `sync` completes a build entry that lacks a pin, for the host and for
  the other lock platforms. It adds the source archive, `impure` and the vendor
  digest it can pin without a build, keeps every pin the entry has, and builds
  nothing for it.
- B191 [2] `sync --rebuild <name>` builds a package again when the store holds
  its build, under the same store path, and takes no build from a cache. When
  the build fails, oku puts the old build back. It refuses a package that is
  a download on the host, one that the host does not install, and `--dry-run`.
- B245 [2] After a `sync --rebuild` was killed during the build, `oku gc`
  keeps the old build, and the next `sync` puts it back without building.
- B263 [2] The action in `action.yml` installs oku unless one is on `PATH`:
  the release that `version` names, else the release of the tag the action is
  used by, else the newest. It runs `oku sync --yes --locked` in its `path`,
  and puts the global profile, the project's tools and their `[env]` on the
  `PATH` and in the environment of the later steps, on Linux, macOS and
  Windows. The action and action-tag jobs of `ci.yml` run it on all three.
- B404 [2] The action runs the install script of its own checkout with
  `OKU_REQUIRE_SIGNATURE=1` and a minisign it pins by sha256. It splits `args`
  on spaces and never runs it as shell code.
- B181 [2] `sync --locked` fails before any download when the lock does not pin
  a package of the list for the host, or pins it at a version that the list's
  `version` leaves out, and names the packages and the platform.
  It also fails when the lock would change in any other way. It never writes
  the lock. Line endings do not count, so a lock and a local manifest that git
  checked out with CRLF pass.
- B16 [2] `include` merges the named lists. A local entry overrides an
  included entry of the same name. `sync` stops when a list from a URL or a
  repo changed since the lock, and reads a list on this machine as it is.
  `remove` refuses a package only an include declares.
- B475 [2] `update` with no names shows the lines that changed in an included
  list from a repo or a URL since the lock pinned it, each under its table,
  and asks before it takes them. A no changes nothing, and without a terminal
  it refuses and names `--yes`.
- B476 [2] For a list at a URL, which has no commit to read again, `update`
  shows the whole new list. `--yes` takes a changed list and says so.
- B619 [2] `update` also asks B475's question when a file that the list places
  from its repo changed, even when the list did not. oku shows the changed lines
  of each file, and the whole text of a file that the list starts to place. For
  an encrypted file or a file that is not text it prints only the name. `--yes`
  takes the files and names them. oku does not ask about a changed file that the
  list does not place.
- B17 [2] `sync` does not install an entry whose `when` does not match the
  host, and its lock entry stays for other platforms.
- B575 [2] `when = { host = "work" }` in `oku.toml` limits a package, a
  file or a `[host]` entry to the machine whose short host name, or
  `OKU_HOST`, is `work`, in any case. On another machine of the platform,
  `sync` installs nothing for the package and pins it for the `[lock]`
  platforms, and checks nothing for the `[host]` entry. A manifest with `host`
  in a `when` or a `match` is refused.
- B576 [2] An `include` item may be `{ ref = "...", when = {...} }`. Every
  package and file of that list, and of the lists it includes, takes the
  `when` on top of its own, and oku pins the list on every machine. Two lists
  included under different `when` that name one package with the same
  settings install it where either matches, and with other settings fail the
  merge. A list included under a `when` may not set `[runtimes]`.
- B577 [1] `oku diff` lists every change between two generations, or two
  `oku.lock` files, as rows of kind, name and change. With no number it
  compares the active generation with the one it replaced, and with one
  number that generation with the active one. One lock compares with the
  list's `oku.lock`, and a directory means the `oku.lock` in it. In a lock, a
  version that moved on some platforms and not others gets a row for each of
  them. A dep gets one row for each package that needs it, also when it is
  the dep of another dep. New pins at the same version read `repinned`, with
  each platform whose checksum changed, such as `repinned, new checksum on
  linux-amd64-glibc`.
  `--markdown` prints a table and `--json` the rows. A generation and a lock
  together, a missing generation and a missing file each fail.
- B270 [2] `when` in a list is one table or an array of tables, and matches a
  platform when any of its tables does. A `[files]` entry takes both forms.
- B271 [2] `add` leaves out the host and each `[lock]` platform that the
  manifest has no artifact and no build for. It pins the others, writes a
  `when` on the entry that matches exactly the platforms the manifest has one
  for, and says which platforms it left out. With the host left out it
  installs nothing and says so. It fails only when no platform is left, and
  names the platforms the manifest has.
- B272 [2] When a new version of a package in the user's own list has no
  artifact or build for a platform that its `when` matches and oku works for,
  `update` narrows the `when` in the same way and says so. It never widens a
  `when`. When a new version gains a platform that the `when` leaves out,
  `update` names it.
- B273 [2] `sync` never edits `oku.toml`. When a package has no artifact or
  build for the host or a `[lock]` platform that its `when` matches, `sync`
  leaves the package out there and syncs the rest of the list. It then fails
  with the line of `oku.toml` that leaves those platforms out. For an included
  package it names the list and the `when` the entry needs there.
- B18 [2] `oku sync <ref>` on a machine with no global list adopts that list
  and its lock, then syncs. Two machines of the same platform doing so end
  with identical store hashes. On a machine whose global list holds anything,
  such as `[vars]` or `[files]` alone, it refuses and changes nothing. A list
  with nothing in it, not even an entry under `[packages]`, counts as none.
  A list file that does not exist fails with `there is no list at`.
  A sync that fails before it changes the machine removes the adopted list
  and lock again. One that fails after, as B273 does for a package with
  nothing for the host, keeps them, so the next `sync` starts from them.
- B564 [2] Some arguments of `add`, `run` and `shell` read as a GitHub repo
  without a scheme, such as `sharkdp/fd`, `BurntSushi/ripgrep` or
  `github.com/sharkdp/fd`. When such an argument is neither a source nor a
  file, the error ends with a line that names its `github:` ref. oku does not
  try that ref itself. `oku which` points at `oku search` only when there are
  sources.
- B583 [2] oku reads the URL of a repo on github.com, gitlab.com or
  codeberg.org as its `github:`, `gitlab:` or `codeberg:` ref. The forms are
  `https://host/owner/repo`, the same with `.git`, `git@host:owner/repo.git`
  and `ssh://git@host/owner/repo.git`. `add` stores the ref, and `@version`
  works on the URL. Any other URL on those hosts, such as that of a file or a
  release page, stays a URL.
- B19 [2] A relative file ref in a list resolves against that list's
  directory. A list from a URL or a repo that names an absolute path is an
  error.
  `add` stores a file inside the list's directory relative to it, in the list
  and in the lock.
- B252 [2] In a list or manifest read from a repo, a relative include, package
  or dep names the file of the same repo, read at the commit of the list or
  manifest, and `oku.lock` stores it as `<repo ref>#<path>`. In one read from a
  URL it names the URL beside it. A relative path that leaves the repo is an
  error.
- B253 [2] A list from a repo may hold `[files]` and `[secrets]`. `sync` places
  them from the repo's files at the list's commit, a `link` leads into the
  store, and `gc` keeps what a generation links to. A path that leaves the repo
  is an error, and a list at a URL with `[files]` or `[secrets]` is an error.
  Only a `link` may start with `{{pkg.<name>}}`, and it must stay inside that
  package.
- B529 [1] When `oku.toml` or `oku.lock` is a symlink, oku writes the file it
  points at, keeps that file's mode, and leaves the link.
- B524 [1] oku refuses a list with a table or key it does not know, at the
  top or in a package's entry, or a value of the wrong type, and changes
  nothing. For a table or key at the top it names the line. For one in a
  package's entry it names the entry and the key.
- B632 [1] A value of the wrong type in a dep, a `[runtimes]` entry or a `bin`
  table is an error that names the key, so `version = 22` without quotes cannot
  drop a pin.
- B525 [1] An install of a manifest with a key oku does not know goes ahead
  and warns of each such key with its line.
- B526 [1] A ref in `include` or `[packages]` with `@version` fails, and the
  error for a package names the `version` to write instead.

## Versions and generations

- B408 [3] oku refuses a version that holds `/`, `\` or a control character,
  or is longer than 128 bytes: in a manifest, from any source, from a
  translated recipe, and in `oku.lock`. It writes nothing for it, inside the
  store or outside.
- B20 [3] With `[version] from`, `add` picks the newest discovered version and
  `add <ref>@x` picks x. Drafts, prereleases and tags that are not versions
  are never picked, and an unknown x fails naming the newest versions. A number
  in a `-` suffix compares as a number, so 7.1.2-31 is newer than 7.1.2-9. A
  version that names a prerelease, such as 1.27rc1, 2.0.0-next.1, 3.0.0-M1 or
  1.0b1, is never the newest. A missing part is 0, so 1.2 is 1.2.0.
- B118 [3] `add <ref>@<version>` finds a version that is not on the first page
  of the host's release list.
- B200 [3] `github-releases`, `gitea-releases` and `gitlab-releases` read the
  newest 1000 releases, so a repo whose newest 100 releases belong to another
  stream still yields the version `add` wants.
- B360 [3] When the first page of a host's release list names the last page,
  oku asks for the other pages at once, four at a time. When it names only the
  next page, oku reads one page after another.
- B386 [3] A version lookup reads the newest page of a host's release list, 30
  releases on GitHub, and stops there when it holds the version to install. It reads the other pages only
  when that page holds no version the list allows, which happens when a repo's
  newest releases are all of another stream, and then picks from the whole list.
  A tag list is always read whole, since a host does not promise to put the
  newest tags first.
- B250 [3] oku keeps each answer of a forge API with its ETag and asks again
  with `If-None-Match`. When the host answers 304, `update` uses the answer it
  kept, and a changed answer replaces it.
- B555 [3] oku reads a forge manifest at a full commit SHA, such as the one
  `oku.lock` pins, from the answer it kept, and asks the forge nothing. It
  reads a `git+` manifest from the clone in its cache when the clone holds that
  commit. So `oku update jq` and `oku sync` ask no host for the manifests of
  the packages they keep.
- B600 [3] A git killed in the middle of a fetch or a checkout can
  leave a lock file, such as `shallow.lock` or `index.lock`, in the clone of a
  `git+` ref in oku's cache. The next fetch of that ref deletes the clone and
  fetches it again.
- B557 [3] A forge ref's `#name` manifest may be on a later path, such as
  `packages/name.toml` after `name.toml`. oku then records which path held it
  at that full commit SHA. A later read at that commit asks the forge for that
  path alone, and not for the missing file.
- B563 [3] An update of a package that oku inferred before asks for its newest
  release and its list of releases while it checks the repo for a manifest,
  and inference and the version pick use those answers.
- B560 [3] oku keeps the GitHub attestations it found for a file's digest, so
  a later command reads them from the cache and asks GitHub nothing. It asks
  again for a file that had none. It also asks again before it refuses a file
  when none of the kept attestations is the signer workflow's. It still
  verifies each bundle it uses.
- B569 [3] oku asks a GitLab project for its commit at `HEAD`, an address
  that gitlab.com answers without a token. When a forge answers with a
  Cloudflare bot check, the error says so in place of a bare `403 Forbidden`.
- B385 [3] An answer that an older oku kept in another format makes oku ask the
  host for the whole answer again, and the lookup gives the same versions.
- B361 [3] oku reads an npm answer of up to 128 MiB and a PyPI answer of up
  to 64 MiB whole, with or without an ETag, so a package with thousands of
  versions resolves. Any answer over the size oku reads, such as a checksum
  file over 1 MiB, fails with `response is larger than the limit`. oku never
  reads part of one.
- B359 [3] One command asks each version source once. Packages that share a
  repo, a registry package or a git URL make one request or one git call
  between them. So do inference and the version lookup of one package, and the
  two lookups of `outdated`. Inference reads a release once when the version
  oku picks is the one it inferred from, also under a minimum release age.
  The requests of one command to a host share connections. Inference and the
  install that follows read a file's attestations once.
- B556 [3] One command downloads each checksum file once and shows one wait
  line for it. Inference checks a shared file such as `checksums.txt` against
  every asset of a release, and the install after it reads the same file.
- B597 [3] When several packages of one sync need the same url at once, oku
  downloads the file once and shows one downloading line for it. An example is
  `go` as a package and as the runtime of a `go:` package.
- B251 [3] When GitHub answers 429, or 403 with `Retry-After`, oku stops and
  says how many seconds to wait.
- B262 [3] `oku outdated` lists each package of `oku.lock` whose newest
  version that its `version` in the list allows, or whose latest release,
  differs from the locked one, with the three versions and its ref, and
  `--json` gives `name`, `version`, `newest`, `latest` and `ref`. It changes no
  lock, no profile and no store path. oku names a package whose lookup fails
  with its error, and does not count it as at its newest version.
  With an empty lock it says so.
- B611 [3] `oku outdated` looks up only the packages that the list names under
  the ref the lock has. It names each other package of the lock on stderr and
  connects to no host for it. A manifest there follows the same rules for local
  files, repos and URLs as in `sync` (B420, B538, B540).
- B613 [3] A lock fails to parse when a `commit` or `tag_commit` is not a full
  commit hash, when a tag holds `..`, its encoded form or a backslash, or when a
  version is only dots. The error names the package.
- B268 [3] With `version.from = "github-releases"`, `add` and `update` check a
  file of the repo's release that has no `sha256` or `sha256_url` against the
  sha256 GitHub reports for it, and do not trust it on first use. The same
  holds for a build's `source` that is such a file. oku refuses a file that
  differs. `manifest lint` does not warn about such an artifact or source, nor
  about a `crates` source that is the crate's `.crate` file.
- B267 [3] `oku exec <command>` runs the command with the global profile's
  `bin` on `PATH` and its packages' `[env]`, and in a project with the
  project's `bin` and `[env]` first. Flags after the command go to the
  command, and oku exits with its exit code. oku refuses a project that is not
  allowed and names `oku allow`, and one whose profile is behind its lock and
  names `oku sync`.
- B266 [3] A version source reads a tag with or without a `v` in front, whatever
  `strip_prefix` says, so the releases from before a repo changed its tag style
  stay visible. When both forms of a version exist, the tag in the declared form
  is the one oku downloads from.
- B265 [3] A list's `version`, and `@version` in `add`, may be a range such as
  `^1.4`, `~1.4` or `>=1.2, <2`, or a prefix such as `22` that no release has
  exactly. `add` and `update` take the newest version it allows, and an
  inferred package infers from that version. `sync` keeps the locked version
  while the list allows it, and picks again when it does not. An inferred
  package then infers again from the version `sync` picks. A manifest dep
  and a `[runtimes]` entry read their `version` the same way.
- B608 [3] A version that a user writes may start with `v`, alone or in a
  range, in `@version`, in the list, in a manifest dep and in `[runtimes]`.
  `@v1.4.0` picks 1.4.0, and `oku.toml` records it without the `v`.
- B123 [3] With `version.from = "npm"`, `add` picks the newest version of the
  package in the npm registry that is no prerelease and no higher than the
  version its `latest` tag names, and `add <ref>@x` picks x.
- B124 [3] oku checks a download against the artifact's `integrity`, or against
  the sha512 the npm registry publishes for it. A download that does not fit is
  rejected and nothing enters the store. oku does not count one that fits as a
  first use.
- B21 [3] `oku update [name]` re-resolves and rewrites the lock. Without it,
  versions never move, and `sync` installs the locked version without asking
  upstream for versions. A package pinned in `oku.toml` stays on its version
  through `update`.
- B177 [3] With `version.from = "git-branch"`, `add` builds the newest commit of
  `version.branch` as version `<date>-<commit>`. `sync` builds the locked commit
  after the branch has moved, and `update` takes the newest commit.
- B435 [3] oku runs git's ssh in BatchMode. A fetch where ssh would ask about
  an unknown host or a locked key fails with ssh's message and does not wait.
  A `core.sshCommand` of OpenSSH still runs, with BatchMode added.
- B381 [3] With `version.from = "git-tags"` on github.com, gitlab.com or
  codeberg.org, oku lists the tags through the host's API, and picks the same
  version as `git ls-remote` gives.
- B382 [3] With `version.from = "git-branch"` on those hosts, oku reads the
  newest commit of the branch through the host's API, and names the same version
  as a clone of the branch gives.
- B383 [3] On any other host, and when the API gives an error, oku asks git
  instead and picks the same version.
- B280 [3] With `version.from = "redirect"`, `add` follows the redirects of
  `repo` past hops without a version, and installs the version that `regex`
  finds in the first URL it matches. `sync` installs the locked version
  without asking `repo`, and `update` takes the version `repo` leads to now.
  When upstream is not at x, `add <ref>@x` fails and names the version it is
  at.
- B281 [3] With `version.from = "page"`, the version is the groups of `regex`'s
  first match in the text at `repo`, joined with `.`. When `regex` matches
  nothing, or the groups make no version, `add` and `update` fail and change
  no lock.
- B297 [3] With `version.from = "sparkle"`, the version is the
  `sparkle:shortVersionString` of the newest item of the Sparkle feed at
  `repo`, from an element or an attribute. Like Sparkle, oku ranks the items
  by `sparkle:version`, and by the short version when an item names no build.
  An item on a channel, such as beta, or one whose `sparkle:os` is not
  `macos`, does not count. A channel named `stable` or `release` counts as
  none. `regex` does not apply.
- B304 [3] `{{version_major}}`, `{{version_minor}}`, `{{version_patch}}`,
  `{{version_nodots}}`, `{{version_underscores}}`, `{{version_dashes}}` and
  `{{version_partN}}` expand wherever `{{version}}` does. `join` in a
  `redirect`, `page` or `sparkle` version joins its parts, and `join = "+"`
  keeps them apart for `{{version_partN}}`. A variable whose part the version lacks fails and names
  the part.
- B283 [3] When each artifact has a `version` table, `add`, `update` and `sync`
  pin each platform of `[lock] platforms` at its own version, and install the
  host's. `update` moves only the platforms whose upstream moved, and names
  them. `sync` installs the host's locked version and leaves `oku.lock` as it
  was, whatever the host. `outdated` compares the host's version, and
  `add <ref>@x` fails.
- B300 [3] An artifact's `version` table may read GitHub, Gitea or GitLab
  releases or git tags, beside artifacts that follow a redirect, a page or a
  Sparkle feed. `{{tag}}` in its URL is the tag of its own version. The
  platform entry of `oku.lock` keeps that tag, and `sync` on another machine
  downloads from it. oku checks a release file against the digest
  the host reports for it, and `manifest lint` does not warn about it.
- B460 [3] When each artifact has a `version` table, the package's `version`
  and `tag` in `oku.lock` both come from the platform entry whose name sorts
  first, so a sync on any machine writes the same lock.
- B461 [3] When each artifact has a `version` table, a new version whose
  source gives no release time goes through `unknown_release_age` for each
  platform that `add`, `update` or `sync` pins. oku names a platform other
  than the host in the question and the note.
- B462 [4] `oku add --dry-run` expands `{{os}}`, `{{arch}}` and `{{libc}}` in a
  build's source as the build does.
- B463 [4] A `match` or a `when` value that names no platform, such as
  `os = "macos"`, is an error that names the value to use.
- B464 [4] `manifest lint` refuses `latest` in an artifact's `version` without
  a release source, and asks for `shell` only on a `run` step that the step's
  and the build's `when` both let run on Windows.
- B106 [3] With `[version] tag`, `add` installs the release of that tag, also
  when it is a prerelease, as version `<date>-<commit>`, the day and the first
  seven characters of the commit the tag points at. `update` moves the
  package when the tag points at another commit and prints both versions, and
  changes nothing when it does not. `rollback` returns to the earlier build
  without a download.
- B107 [3] With `[version] tag` and no checksum in the manifest, oku rejects a
  download that does not match the digest the GitHub API reports for that
  asset, and nothing enters the store or profile.
- B108 [3] `sync` of a locked moving-tag package that must download fails when
  the tag has moved since the lock was written, and names `oku update <name>`.
  It installs no newer build under the locked version. With the store path
  present it asks upstream nothing.
- B109 [3] `add <ref>@<version>` on a moving-tag manifest fails when upstream
  is at another version, and names the version upstream is at.
- B110 [4] `manifest lint` rejects `tag` with `git-tags`, with `value` and with
  `strip_prefix`. With `tag` it warns about a missing checksum only for an
  artifact whose `url` is no download of that repo's releases. `manifest bump`
  refuses a manifest with `tag`.
- B213 [4] `manifest lint` warns about every artifact that has neither
  `sha256` nor `sha256_url`, the first one included, and about no artifact
  that has one.
- B282 [4] `manifest lint` rejects `join` that is not `.`, `+`, `-` or `_`, or
  that has no `regex` outside `sparkle`. It rejects `redirect` and `page`
  without `regex`, and
  `redirect`, `page` and `sparkle` with a `repo` that is no http(s) URL, or
  with `strip_prefix` or `tag`. It rejects a `regex` with no group, one that
  does not compile, and one with another `from`. It warns about their
  artifacts without a checksum.
- B284 [4] `manifest lint` rejects an artifact `version` beside `[version]` or
  `[build]`, missing from another artifact, with a `from` that is a moving tag,
  a branch or a registry, with keys other than `from`, `repo`, `regex` and
  `strip_prefix`, with a `repo` that does not fit its `from`, or with a
  `regex` beside a source of releases or tags.
  `manifest bump` refuses such a manifest.
- B285 [4] An artifact `version` given as a string, such as `"1.0.0"`, fails
  `manifest lint` and `add` with an error that says it must be a table.
- B22 [3] Every profile change creates a generation. `oku rollback` restores
  the generation the active one replaced, or the one numbered before when gc
  deleted it. `oku rollback <n>` restores a named one. Rollback restores
  `oku.lock` with it, so a following `sync` changes nothing, and it never
  edits `oku.toml`.
- B23 [3] `oku gc` deletes store paths referenced by no generation of any
  profile, and what B378 and B604 name. `--keep N` first deletes all but the
  newest N generations and the active one. `--dry-run` deletes nothing.
- B546 [3] An empty generation state file, which only a crash leaves, stops
  `gc` and `generations` with its path, and gc deletes nothing. With the file
  deleted, `sync` builds a new generation from the list.
- B372 [3] `add`, `update`, `sync` and `oku shell` take the newest version
  that came out at least `min_release_age` ago, 1 day unless `[lock]`
  `min_release_age` or the package's own says otherwise, and `"0"` turns it
  off. An age longer than about 292 years is an error, which names the most
  in its unit. `--min-release-age` replaces it for one run. A version named
  exactly and a locked version skip it, and so do a moving tag and a branch. It never
  takes a package back from the version the lock holds. When every version
  that fits is too new and the lock holds none, the command fails and names
  the version that passes first and when. `oku outdated` shows a newer version
  that waits and when.
- B622 [3] When a source has a version `22` and a version that starts with
  `22.`, `@22` does not name the version `22` exactly. oku takes `22` when it
  passes the minimum release age, and otherwise the newest 22.x that passes. oku
  treats a version `22` without a release time as it treats any undated version.
- B623 [3] `add`, `update`, `sync`, `oku shell`, `oku run`, `oku manifest test`
  and `add --dry-run` warn about each version they take whose release time oku
  does not know. All of them except `add --dry-run` warn about the deps too.
- B373 [3] With `[lock]` `unknown_release_age = "allow"`, a version whose
  source gives no release time passes the minimum release age, and `add` and
  `update` say that oku could not check it.
- B375 [3] `[lock]` `unknown_release_age` is `"warn"` unless it says `"allow"`
  or `"refuse"`. For a new version whose source gives no release time, warn
  asks on a terminal and does not take it without one, and refuse does not
  take it. A package that `oku.lock` holds then stays at its locked version,
  oku says so, and the command goes on. A package new to the lock stops the
  command with how to go on. `--accept-unknown-age` takes such versions for one
  run, and `min_release_age = "0"` on the package skips the check. A version
  named exactly, a locked version, a moving tag and a branch are never asked
  about.
- B549 [3] `oku manifest test` takes the version that `oku add --global`
  takes. The global list's minimum release age, `unknown_release_age` and
  `unverified` apply, and so do `--min-release-age`, `--accept-unknown-age`
  and `--accept-unverified`.
- B376 [3] The `pubDate` of a Sparkle feed's item is its release time, so the
  minimum release age checks it.
- B426 [3] A GitLab release counts its age from the later of its
  `released_at`, which its author sets, and its `created_at`, which GitLab
  sets. A release made today and dated a month back waits.
- B624 [3] A GitHub, Gitea or Forgejo release counts its age from the later of
  its publish time and the time the server got its newest file.
- B378 [3] `oku gc` removes the profile of a project whose folder, or whose
  `oku.toml`, is gone, which frees the packages only it used, and forgets the
  project's `oku allow`. It keeps a project on a volume that is not mounted,
  a project in a folder it cannot read, and a profile whose folder oku does
  not know, and says so. `--dry-run` names
  what it would remove.
- B371 [3] `oku gc --older-than 30d` first deletes the generations older than
  30 days, except the newest of them, which was active 30 days ago, and the
  active one. It takes hours (`h`), days (`d`) or weeks (`w`) and refuses
  anything else, and an age longer than about 292 years.
  With `--keep N`, a generation stays when either flag keeps it.
- B604 [3] `[gc]` in `config.toml` sets `keep` and `older_than` for each
  `oku gc` that has neither `--keep` nor `--older-than`. With one of those
  flags, oku ignores `[gc]`. gc names `[gc]` before it deletes a generation
  because of it. `[gc]` does not change how long `--cache` keeps a file. A value
  oku cannot read is an error that names the file and the key, and deletes
  nothing. Without `[gc]`, `oku gc` deletes no generation, and `oku du` names
  `oku gc --older-than 30d` when only old generations hold a store path.
- B348 [3] `oku gc --cache` also deletes each download in the cache that no
  kept store path was made from, and the index of downloads by url. It skips a
  file less than a day old. `oku gc` without `--cache` leaves the cache alone.
  `oku du` says what `oku gc --cache` frees.
- B387 [3] `oku gc --cache` deletes a download that no install has used for two
  days, even when a kept store path was made from it, and `--older-than` sets
  that age. The package still runs, because its store path holds the unpacked
  content. An install that reads a download sets the time on its file, so a
  download in use stays.
- B384 [3] `oku gc --cache` also deletes each API answer that no command has
  read for 30 days, and says how many and what that freed. An answer a lookup
  read since stays, because reading one sets the time on its file.
- B401 [3] `--older-than` sets how long an API answer stays, the way it sets
  how long a download stays. Without it an answer stays for 30 days.
- B402 [3] `oku gc --cache-older-than AGE` sets how long a download and an API
  answer stay, turns on `--cache`, and oku uses it instead of `--older-than`
  for the cache. It deletes no generation by itself.
- B347 [3] When `gc --keep` deletes generations and no store path becomes
  unused, it ends with `every store path is still in use`, never with
  `nothing to delete`.
- B344 [3] `oku du` gives the size of the store, the profiles, the cache, the
  apps and fonts oku placed, and the rest of its data, and a total that is
  their sum. A file with several hard links counts once. What it says `oku gc`
  frees is what a following `oku gc` frees, with the projects that are gone and
  the generations that `[gc]` deletes. It changes nothing.
- B345 [3] `oku du --packages` lists every store path with the profiles that
  hold it, and marks one that only old generations hold and one that no
  generation holds.
- B380 [3] `oku du` says that a cloned app or font takes less disk than its
  size. It says so only where a file of the store can become a clone next to
  the apps oku placed.
- B362 [3] Store paths that hold an identical file of 8 KiB or more keep one
  copy of it on disk, and each still reads the same bytes and runs as before.
  Where the filesystem clones, the file keeps its mode. Elsewhere it is one
  hard link with no write bits. `oku du` counts it once. A file with an
  extended attribute that the kernel did not set keeps its own copy, so
  `com.apple.provenance` on macOS does not stop sharing. On Windows a program
  or library is never shared, so one that runs never keeps gc from deleting
  another store path.
- B363 [3] `oku gc` frees only what deleting a store path frees. A file that a
  kept store path shares counts as nothing, and a file several deleted paths
  share counts once. Once no store path holds a shared file, gc deletes it.
- B364 [3] `oku gc` shares the identical files of store paths from before oku
  shared files, and of those whose record of shared files is empty. It says
  how many and what that saved. `--dry-run` says how many it would share and
  changes nothing.
- B369 [3] A generation whose packages are the same as those of the generation
  it replaces uses the same links into the store. Its `oku.lock`, when
  unchanged, and each file whose content and mode did not change are hard
  links to the copies in that generation. Rollback to either one restores its
  own files.
- B370 [3] `oku gc --keep N` deletes the links of each set of packages that no
  kept generation uses.
- B518 [3] On macOS and Linux, a folder under a profile's `bin` or `share`
  that only one package has files in is one link to that package's folder. A
  folder that two packages have files in holds a link to each file of both.
- B455 [3] With `latest = true` a release source takes the release the forge
  marks as latest as the newest, and passes over any higher version. A pinned
  version or a range picks from every release.
- B456 [4] `latest` with a source other than a release source, or with `tag`,
  is an error.

## Publishing

- B25 [4] `oku add github:owner/repo` on a repo with no manifest infers one
  from release assets, says so, prints it with `--verbose`, and marks the lock
  entry `inferred`. The lock stores the manifest text, and `sync` installs from
  it without inferring again.
- B174 [4] With several assets for a platform, inference prefers a command
  line build over a desktop app. With one checksum file for each OS, it reads
  the one of the asset's OS.
- B197 [4] Among shared checksum files, inference takes one that names the
  asset's OS and arch, then one that names its OS or arch alone, then a generic
  one such as `checksums.txt` or `SHA256SUMS`, and never one that names another
  OS or arch. The `.sha256` or `.sha256sum` file of another asset, such as
  `tool.deb.sha256sum`, is not a shared checksum file, and neither is a
  Sigstore bundle such as `checksums.txt.bundle` or a `.shasum` file.
- B536 [4] An inferred URL has `{{tag}}` in place of the release's tag, also
  where GitHub writes the tag's `+` as `%2B`. A one-number version with a
  letter before it, such as the `2` of the repo name `tool2`, stays as written.
- B275 [4] When GitHub reports a digest for an asset, inference skips a
  checksum file that states another digest for it, and oku checks the
  download against GitHub's digest.
- B198 [4] With several assets that fit a platform equally, inference skips
  one whose name says `desktop`, `app`, `gui`, `installer` or `setup`, then
  one that adds more words to its name (B478), and takes the smaller of the
  rest when the host reports sizes. `manifest
  init` lists on stderr every other asset that fits the host, in any format,
  and leaves out a universal build beside one for the arch.
- B349 [4] Among assets that fit a platform, inference takes one named after
  the repo, as `atuin-x86_64-apple-darwin.tar.gz`, before one of another
  program, as `atuin-server-x86_64-apple-darwin.tar.gz`, whatever their
  format, arch and sizes.
- B350 [4] `oku add --asset <glob>` with a glob that names several assets
  takes the best of them on every platform. The other platforms take the
  asset of the same program as the host's. When that program is another one
  of the repo, as `atuin-server` of `atuinsh/atuin`, the package takes that
  program's name and does not replace the package named after the repo.
  `oku.toml` records the glob as `asset`.
- B433 [4] An asset that `--asset` picks and that holds no program of its own
  name, such as `tool-portable-*` holding `tool`, keeps the repo's name for the
  package.
- B466 [4] An inferred manifest is the same text on every host. `update` on
  another machine does not change its `manifest` or `manifest_sha256` in
  `oku.lock`.
- B351 [4] `sync` and `update` infer with the `asset` and `bin` of the
  package's entry in `oku.toml`, under the entry's name. When the entry's
  `asset` or `bin` changes, they infer again. For an entry without them, they
  infer the way `oku.lock` recorded.
- B352 [4] Inference opens one asset of each OS and ending, so each OS's
  artifact names its own apps. A Linux desktop entry that runs one of the
  programs and shows in a menu is an `app`, and a Windows program for the GUI
  subsystem is one too. A program of a macOS bundle replaces one of the same
  name beside the bundle.
- B353 [4] When one platform has an asset named after the repo, inference
  gives no artifact to a platform that has only another program's asset. An
  installer such as a `.deb` keeps its platform whatever its name.
- B478 [4] Among assets that fit a platform, inference takes a plain build
  before a variant, whose name adds a word to the program, version and
  platform. So `tool-linux-amd64` comes before `tool-linux-amd64-baseline` and
  `tool-linux-pivkey-amd64`, whatever their sizes.
- B479 [4] When a Linux arch has a musl build and an archive or binary that
  names no libc, glibc hosts take the one that names none and other hosts the
  musl build. A `.deb` or `.rpm` that names no libc does not count as the
  glibc build.
- B480 [4] An asset that names an arch oku has no platform for, such as
  `ppc64le`, `armv6` or `i586`, fits no platform, whatever its format. An
  Android build fits none either.
- B481 [4] An asset that names its OS and no arch fits amd64 and arm64 on
  macOS, and amd64 on Linux and Windows. `win32` names Windows. A `.exe` with
  no OS word is a Windows build, unless its name says `desktop`, `app`, `gui`,
  `installer` or `setup`. `64bit` and `64-bit` name amd64, and `32bit` and
  `32-bit` name 386.
- B482 [4] Inference gives no artifact from an Inno Setup or NSIS setup
  program, and fails when the host's asset is one. `add` gives none to a
  `.exe` with no OS word that it did not open.
- B483 [4] When every archive and single binary of a release is named after
  one program, as `shfmt` of `mvdan/sh`, inference looks for that program
  before the repo's, and a single binary runs as that program. The package
  keeps the repo's name.
- B484 [4] A program whose file is named after its asset, as
  `yq_darwin_arm64` in `yq_darwin_arm64.tar.gz`, runs under the program's
  name through a `bin` table, and each artifact names its own asset's file.
  oku takes the file even without an exec bit. An asset whose name holds the
  version gets no artifact from such a layout.
- B485 [4] Libraries (`.so`, `.dylib`, `.dll`) and scripts (`.sh`, `.ps1`,
  `.bat`, `.cmd`) in an asset are not programs, even when marked executable.
- B486 [4] An inferred desktop entry is an `app` of a Linux artifact only.
- B487 [4] Inference takes `SHASUMS256.txt` and `sha256.txt` as shared
  checksum files, and never a `.shasum` file, which holds a SHA-1.
- B488 [4] Hash files such as `.sha1`, `.shasum`, `.md5sum` and `.sha512sum`
  fit no platform as assets.
- B489 [4] Inference from a release with no assets says that the release has
  none, and suggests an older release with `@<version>` or a manifest.
- B490 [4] Programs beside an inferred package's program that B278 leaves
  out stay out of the manifest. `add` names them and prints the
  `oku add <ref> --bin ...` command that adds them. `add --dry-run` lists them
  under `also holds`, and in `other_programs` with `--json`. `manifest init`
  names them on stderr.
- B491 [4] On Windows, inference takes an `msvc` build before a `gnu` build of
  the same platform, whatever their sizes.
- B354 [8] An artifact's `app` names a bundle, a desktop entry or a program.
  On Linux oku writes a desktop entry for each desktop entry or program, with
  its name, the program it runs and its icon, and on Windows a Start Menu
  shortcut. A table sets the name and icon the file does not say.
- B454 [8] An `app` path that names a program of `bin` and no file of the
  download gives a launcher that runs that program, with the arguments of its
  `bin` table. On Windows the program is `<name>.exe`.
- B355 [4] A manifest with a top-level `[[app]]` fails, and the error names
  the artifact's `app`.
- B356 [4] When a repo's name adds a suffix to the name of the host's asset, as
  `skhd.zig` to `skhd-arm64-macos.tar.gz`, the part before the suffix names the
  inferred program and package.
- B357 [8] On macOS a command inside an app bundle of `app` runs the bundle's
  copy in an Applications folder when that copy's `Info.plist` is this
  build's, and the store's copy otherwise.
- B222 [4] Inference takes a `.deb`, `.rpm`, `.msi`, `.dmg`, `.pkg` or
  AppImage asset when no archive or single binary fits, a `.dmg` before a
  `.pkg`. An installer's format names its OS, and one that names no arch fits
  amd64 and arm64 of that OS. Any other asset that names no arch follows
  B481. An asset that holds `Name.app` gives
  `app = ["Name.app"]`, and oku does not strip a bundle at the top of the
  asset. A program of the bundle whose name starts with the package's is a
  program, except the one `Info.plist` says opens the app, unless that one has
  the package's name. A `.deb` or `.rpm` symlink
  to an absolute path names a file of the package.
- B199 [4] When an install from a manifest oku inferred in the same run fails,
  the error says which asset oku chose for this machine, which other assets
  fit, and the `oku add --asset` command that picks one. With `--verbose` it
  ends with the inferred manifest.
- B230 [4] When a release has no asset for the host, `add` and `sync` infer
  the manifest from the first `[lock]` platform that has one, and oku pins the
  package without installing it (B271).
- B223 [4] `add`, `update` and `sync` open an asset for the host and for each
  `[lock]` platform, and for no other. A platform outside the lock gets an
  artifact when its asset has the ending of an opened one, and none
  otherwise. `manifest init` opens one for every platform.
- B26 [4] Inference that finds no asset for the host or a `[lock]` platform
  fails and lists the asset names it saw.
- B27 [4] `oku manifest init --from <repo>` writes the inferred manifest to a
  file.
- B290 [4] `oku add <ref> --manifest` prints the manifest `add` would use. One
  that oku infers covers every platform, and `oku add` of the saved file
  installs the same package.
- B112 [4] `oku add --asset <glob>` and `--bin <name>` choose the asset and the
  program of an inferred manifest. When inference fails, the error names the
  flag to pass.
- B278 [4] An inferred manifest also exposes each executable beside its
  program whose name starts with the program's name and a `-`, such as
  `age-keygen` beside `age`. Other executables stay out.
- B279 [4] `--bin` may be given once per program. `oku update` infers a
  package's next version with the `--asset` and `--bin` it was added with.
- B113 [4] `oku add github:owner/repo@version` on a repo with no manifest infers
  from that version's release, not from the newest one.
- B126 [4] `oku add npm:@scope/name` infers a manifest from the npm registry
  with one program for each `bin` entry. With `runtimes.node` in `config.toml`
  the programs run through that package, which stays out of the user's
  profile. A relative path in `runtimes.node` starts at the directory of
  `config.toml`.
- B255 [4] `[runtimes] node` in `oku.toml` or a list it includes names the
  node of npm packages before `config.toml` does. A relative ref starts at the
  list that names it, and in a list from a repo it names the file of that repo.
  `oku sync <repo>` turns the relative refs of the lock it adopts into files of
  the repo, so the npm packages that lock pins run on the repo's node.
- B183 [4] The manifest that `oku.lock` stores for an npm package names a
  `runtimes.node` file inside the list's directory relative to that directory,
  so `sync` installs from the lock under another home directory, and from a
  project's lock in another checkout of the project.
- B129 [4] With `runtimes.node`, an npm package that lists dependencies is
  built by an npm vendor step with `package`. It installs the package with its
  dependencies as of the version's publish time, runs no install scripts, and
  `oku.lock` pins a digest of what it installed.
- B256 [4] `oku add pypi:<name>` installs a Python package with uv, with its
  dependencies as they were one second after the version's upload, and runs
  its console scripts through `[runtimes] python`, which stays out of the
  profile. `oku.lock` pins a digest of the install that is the same under
  another home directory.
- B257 [4] A pypi package follows the index's versions. A prerelease and a
  yanked version are never the newest, and `pypi:<name>@<version>` takes one.
- B258 [4] `oku add go:<package path>` finds the module that holds the
  package, downloads it with every module it needs through the go command that
  `[runtimes] go` names, pins a digest of the downloads that leaves out the
  checksum database's files, and installs the program with `go install`
  offline. go stays out of the profile.
- B259 [4] A go program follows the module's tagged versions. A version with a
  `-` is never the newest, and `go:<path>@<version>` takes one.
- B260 [4] `oku add cargo:<name>` downloads the crate's `.crate` file, checks
  it against the sha256 that crates.io publishes and refuses one that differs,
  vendors its dependencies, and builds its programs with the cargo that
  `[runtimes] rust` names. rust stays out of the profile.
- B647 [4] A build whose `needs` names `cargo` also gets the `rustc` on the
  user's `PATH`, so a `cargo:` package builds with a Rust that rustup installed.
- B261 [4] A crate follows crates.io's versions. A yanked version and one with
  a `-` are never the newest, and `cargo:<name>@<version>` takes one. A crate
  with no programs fails and says it is a library.
- B291 [4] `oku add cask:<token>` translates the Homebrew cask into a manifest
  of oku's own and installs from it with no brew. Each platform the cask builds
  for, macOS arm64 and Intel and Linux, gets an artifact with the vendor's
  download, and its `app`, `binary`, `font`, `manpage` and `app_image` become
  `app`, `bin`, `font` and `man`. oku says it translated the recipe, and the
  lock stores the manifest text.
- B292 [4] `oku add scoop:<name>` translates a Scoop manifest the same way,
  from main and else extras, and `scoop:<bucket>/<name>` names any bucket that
  Scoop knows by name except nonportable. Each arch gets an artifact, with
  `strip` from `extract_dir`. Each shortcut to a program becomes a program and
  a Start Menu launcher, and every program in a folder of `env_add_path` is a
  program. A program with arguments becomes a `bin` table with `run` and
  `args`, and one whose arguments name a folder of Scoop's runs without them.
  `depends` becomes `[runtime] deps` on `scoop:` refs, without the packages
  Scoop needs only to unpack.
- B293 [4] A translated manifest follows the recipe's own rule for new
  versions, the cask's livecheck or Scoop's checkver, when it reads GitHub
  releases, follows a redirect, reads a Sparkle feed, or matches a regex or
  one JSON key at a URL. A recipe with no rule follows the GitHub releases
  that its download comes from. A rule whose URL differs by platform gives
  each artifact its own `version` table.
- B294 [4] A translation uses a URL template only when it gives back the
  recipe's own download for the recipe's version on that platform. When no
  template does, oku cannot translate the rule for new versions, or a file
  inside the download is named after the version, the manifest pins the
  recipe's version with its downloads and sha256 digests, and a comment says
  why. `oku update` translates the recipe again.
- B295 [4] oku runs no script of a recipe. A script that only sets up the
  app, such as a cask's `postflight` or Scoop's `persist`, stays out of the
  manifest, and a comment in the manifest names it. A recipe whose files an installer or a
  script makes fails and says so: a cask's `installer` or kernel extension,
  and Scoop's `installer` with a `file`, `innosetup`, or a script that unpacks
  the download on every arch.
- B296 [4] `oku manifest init --from cask:<token>` or `--from scoop:<name>`
  writes the translated manifest.
- B298 [4] A cask that ships a `.pkg` or a `suite` translates on macOS, where
  oku opens the download. It takes the apps that the package installs into
  Applications, or the apps in the suite, and the files that the cask links
  from where the package installs them. With neither, it takes the programs
  under the package's `bin` folders, or else the one program named after the
  cask. Programs from two parts of one package fail, since oku keeps the
  parts apart. A `binary` in the folder that an `artifact` stanza moves is
  the file of the download.
- B299 [4] The `@` of a cask ref is part of the cask's name, as in
  `cask:temurin@21`, so a cask ref takes no `@version`.
- B302 [4] `oku add aqua:owner/repo` translates the repo's entry in the aqua
  registry into a manifest that follows the repo's GitHub releases. oku reads
  the rule for the newest releases. Each platform gets an artifact with the
  file name the entry gives it, `bin` from `files`, and `sha256_url` from the
  checksum. An entry whose template oku cannot translate fails and names the
  template. A `github:` ref never reads the registry.
- B537 [4] An `aqua:` entry whose rule for the newest releases only sets a
  lowest version, such as `semver(">= 5.2.1")`, translates. With tags such as
  `kustomize/v5.4.1` or `knative-v1.23.0`, `strip_prefix` holds what comes
  before the version in the newest tag, and `{{.SemVer}}` is the tag without
  `version_prefix`, as aqua reads it.
- B434 [4] A `winget:` package whose MSI names no command takes the program
  named after the package, else the one its `Moniker` names, as `nvim` of
  `Neovim.Neovim`, else the only program in it.
- B303 [4] `oku add winget:Publisher.Package` translates the newest version
  of a package of winget's community manifests into a manifest for Windows,
  one artifact per arch. A portable program, a zip of them, or an MSI whose
  programs oku finds on Windows becomes `bin`. oku refuses a setup program.
  The manifest follows the GitHub releases of its download, or else pins the
  version with its sha256.
- B305 [4] A translation maps the parts of a version that a cask's or a
  Scoop manifest's URL uses, such as `#{version.csv.second}` or
  `$cleanVersion`, to the version variables. A cask's comma version becomes
  a `+` version, and a livecheck that only joins its regex's groups, or a
  Sparkle livecheck with no block, becomes a version source with
  `join = "+"`.
- B306 [4] An answer from a source that lacks a field oku needs, such as a
  cask without `url` or a release without a tag, fails `add` and `update`
  before anything changes. The error names the source and each missing field,
  and says its format may have changed.
- B307 [4] oku asks each source for a format version where the source has
  one, and refuses a version it does not read. It asks GitHub's REST API for
  2026-03-10 and says so when GitHub retires it. It reads PyPI's Simple API
  in JSON at major version 1, winget manifests at major version 1, and the
  aqua registry at v4.
- B264 [4] A `[runtimes]` entry may be a table with `ref` and a `version`
  constraint, in a list or in `config.toml`. `add` and `update` then build and
  run with the newest version of that package that the constraint allows, and
  `oku.lock` pins it.
- B212 [4] An npm vendor step with `package` may name dependencies in
  `scripts`. After the install oku runs their install scripts with the network
  on, the approval prompt says so, and `oku.lock` marks the build impure. A
  step without `scripts` runs none. A name that is not the package or one of
  its dependencies fails the build and is named.
- B189 [4] When the host builds a package whose vendor steps are all `npm` and
  no `run` step comes before them, oku pins the `vendor_sha256` of each other
  lock platform too. It runs the npm steps for that platform in a temporary
  directory, with no scripts, and adds nothing to the store.
- B127 [4] Without `runtimes.node`, the programs of an npm package run the
  `node` on `PATH`, and `add` says how to pin one.
- B342 [4] Without `runtimes.node`, `add` refuses an npm package that lists
  dependencies, installs nothing, and names `runtimes.node`, the example
  manifest of a node and the guide.
- B343 [4] Without `runtimes.python`, `add` refuses a pypi package, installs
  nothing, and names `runtimes.python`, the example manifest of a python and
  the guide.
- B186 [4] A download that is the program itself may list one table `bin`
  instead of a path. The file keeps the name it has in the URL, without the
  suffix of a compression, and `run` or `args` name it as `{{pkg}}/<name>`.
- B117 [4] `oku add <url>` on a URL that is no manifest infers a one-artifact
  manifest for the host from the download, says so, prints it with `--verbose`,
  and warns that it trusted the download. A URL that holds a manifest stays a
  manifest whatever its name, and a URL that does not exist fails as not found.
- B325 [4] A download that is not an archive must start as a Linux, macOS or
  Windows program or a `#!` script, or be a `.cmd`, `.bat` or `.ps1` script,
  or oku refuses it at `add` and at install. A single file that a `bin` table
  runs through a runtime only has to not be a web page. For a web page oku says so, and for the
  page of a repo names the forge ref to add. A compressed download that does
  not decompress fails with the reason.
- B326 [4] An inference error for a `[lock]` platform names that platform,
  and says "this machine" only for the host. It suggests `--asset` only for
  the host, and for a `[lock]` platform the package's `when` or a manifest.
- B327 [4] A download URL whose file names no version takes the version of
  the nearest folder that names one, such as `jq-1.8.1` or `v1.19.0`, and
  version `0` without one.
- B329 [4] oku unpacks an xz file whose filter chain puts a BCJ filter (x86,
  ARM, ARM-Thumb, PowerPC, IA-64, SPARC) or the Delta filter before LZMA2.
- B120 [4] Inference takes a macOS universal build for both darwin arches and a
  `windows-gnu` asset for Windows, and never reads a signature file as the
  checksum file.
- B121 [4] Inference installs a release asset that is one compressed binary.
- B28 [4] `oku manifest lint` rejects: unknown keys, a step with zero or
  several type keys, a windows-reachable `run` without `shell`, unknown
  template variables, an artifact with no output keys, a `fetch` step without
  sha256 or sha256_url, or with both. A missing checksum source and an empty description are warnings and
  do not fail it.
  It also rejects a `completions` key that names no shell, and an install
  leaves such a key out and names it. Lint rejects an unknown variable in an
  `install` step's `bin` table, `regex` or `json` in an artifact's own version
  whose source cannot read them, and `scripts` beside a vendor kind other than
  npm.
- B218 [4] `manifest lint` rejects shell paths together with `generate`, `name`
  without `generate`, and an unknown template variable in `generate`.
- B550 [4] `manifest lint` rejects `sh` or `bash` on a `run` step that can
  run on Windows, and `cmd` on one that can run on macOS or Linux. A step can
  run on the platforms that its `when` and the `[build]`'s both match.
- B29 [4] `oku manifest bump` rewrites a static version and its checksums to
  the newest upstream release, or to `--to <version>`. It keeps the file's
  comments, and it refuses a manifest that discovers its versions.
- B125 [4] `oku manifest hash <url | file>` prints the download's `sha256` and
  `integrity` as lines a manifest accepts.
  A file that does not exist fails with `there is no file at`, and
  `manifest lint` or `manifest bump` of a missing manifest fails with
  `there is no manifest at`.
- B119 [4] `oku manifest bump --repo <ref>` reads releases from any forge ref.
- B30 [4] `oku source add <alias> <ref>` makes `alias/name` resolve to the
  manifest `name` in that collection, and `add` accepts `alias/name` refs.
  `oku.toml` gets the full ref, so the list works without the alias.
- B31 [4] `oku search <term>` matches names and descriptions across the user's
  sources, and nothing else.
- B400 [4] `oku search` reads a forge collection from its archive, so a source
  costs one request however many manifests it holds. A repo too large to
  download in one answer is read one manifest at a time.
- B631 [11] Every release holds a JSON Schema for `oku.toml` and one for
  manifests, which editors read. The schema accepts what oku accepts. It
  refuses an unknown key, a wrong type and a value that a key does not take.

## Builds

- B409 [5] The steps oku does itself, `patch`, `extract`, `fetch`, `install`,
  `copy`, wrappers, completions and `oku-meta.toml`, fail when a
  symlink that a `run` step left leads outside the source directory or
  `{{prefix}}`. oku writes nothing outside them and copies no file from
  outside into the store. When a build command ends, oku kills what it left
  running.
- B633 [5] A package fails when its `run` step or completions command removes
  the source directory or `{{prefix}}`, or puts a link in place of one. It also
  fails when the command leaves a link that leads outside under the name of a
  file that oku writes, such as `oku-tree.txt`. Neither oku nor a later step
  reads or writes where the link leads.
- B639 [5] A build step fails when it reads or writes a named pipe, a socket or
  a device that a `run` step left, and when it leaves one in `{{prefix}}`. oku
  does not wait for the named pipe and does not keep the package.
- B641 [5] When a download breaks off, or the server sends nothing for a minute,
  oku asks for the rest of the file and checks the digest of the whole file. It
  asks for the whole file when the server gives no strong ETag and no date, or
  when the file changed. oku gives up after 5 more tries in a row that each add
  less than 1 MiB. It does not try again when the first request fails or gets no
  answer within 5 minutes.
- B642 [5] oku refuses a download larger than 32 GiB.
- B410 [5] oku refuses a download that unpacks to more than 32 GiB: an
  archive, a compressed single file, a disk image, or a `.pkg` or `.msi`, whose
  system tool it stops. It refuses an `.xz` file whose header asks for a
  dictionary over 128 MiB before it allocates it.
- B649 [5] oku refuses a 7z archive that claims more than 1,048,576 files, more
  files than its header has room for, or a decompressor that needs more than
  512 MiB, before it allocates memory for them.
- B35 [5] With no matching artifact, or with `--from-source`, oku runs
  `[build]` steps in order and installs what `install` steps name. The lock
  records the strategy, so `sync` builds on that platform too.
- B552 [5] `oku add --from-source` writes `from_source = true` to the
  package's entry. With it, oku builds the package at every version that
  `sync` or `update` takes, and pins a build for each `[lock]` platform. oku
  refuses a platform that `[build]` leaves out, and names it.
- B36 [5] A missing `needs` tool fails before any step runs, naming the tool.
- B274 [5] `[build] when` limits the build to matching platforms, in the forms
  of a list's `when`. oku neither builds nor pins a build for any other.
- B208 [5] A `needs` tool is on the build's `PATH` as a link under its own
  name in a directory oku makes for the build. The other programs of the
  tool's directory are not on `PATH`.
- B37 [5] Deps are realized first. The build finds their headers, libraries
  and pkg-config files with no manifest-side flags, and the built binary finds
  their shared libraries at runtime from any working directory.
- B202 [5] After a build, a file in `bin` or `lib` that loads a shared library
  of another store package prints one warning per package on stderr, naming
  the file and the package, unless `runtime.deps` names that package. The
  install succeeds. A download is never checked, and Windows never warns.
- B328 [5] On macOS the check of B202 counts weak, re-exported, lazy and
  upward library loads as well as plain ones.
- B38 [5] Deps are absent from the profile. `oku why <name>` names the
  packages that pull a dep in. `gc` keeps a dep while a generation uses it.
- B39 [5] Two packages depending on different versions of one dep both install
  and both run, and `sync` restores both versions from the lock.
- B40 [5] An unsatisfiable dep version constraint fails, naming the constraint
  and the versions found.
- B41 [5] The first install of a manifest with `run` steps prints them and
  asks for approval. The same manifest hash is never asked twice. A changed
  manifest asks again. A dep that builds asks for itself.
- B42 [5] Non-interactive runs refuse unapproved `run` steps unless `--yes`.
- B535 [5] The approval of a build lists the `run` and `vendor` steps of every
  platform, not only of this machine.
- B413 [5] oku prints each control character in a package's text, other than
  a tab or a newline, as `\x1b` and the like: in the approval prompt, in
  `add --dry-run`, in `oku info`, in search results and in error messages. oku drops a
  carriage return that comes before a newline. It also prints a character with
  no width, and one that changes the direction of the text, as `\u200b` and the
  like. It prints a joiner as it is, since some emoji and scripts need it.
- B616 [5] An approval covers the parts of a manifest that the prompt showed.
  The parts are the build commands, the command that generates completions, and
  `[env]`. oku asks about a part that no prompt showed yet. An approval from an
  oku that did not record the parts counts only for a manifest with one part.
- B617 [5] The approval of a build shows the `shell` and each `env` variable of a
  `run` step.
- B618 [5] B413 also holds for the text of a list and of `oku.lock`, in each
  question, table, progress line and warning. oku prints a newline in a name as
  `\n`, so a name cannot add a line. The shell hook prints its hint with
  `printf` in zsh and bash, because the `echo` of zsh turns `\x1b` back into the
  character. Shell completion leaves out a name in `oku.lock` that no package can
  have. `--json`, `oku env`, a printed manifest and service logs hold the exact
  text.
- B411 [5] A package that sets `[env]` asks for approval as a build does, even
  from a download, and the prompt lists each variable with its value. Without
  a terminal oku refuses unless `--yes`. The same manifest never asks twice.
- B377 [5] When the build of a new version is not approved, or cannot be asked
  about without a terminal, a package that `oku.lock` holds stays at its locked
  version from the manifest the lock pins, oku says so, and the rest of the
  command goes on. A package new to the lock, or one whose locked manifest is
  gone, stops the command.
- B217 [5] A build `install` step accepts the same `completions` forms. With
  `generate`, the command runs in the source directory after the files are
  copied, with the package's `bin` first on PATH, and the step appears in the
  approval prompt.
- B43 [5] A step with a non-matching `when` is skipped.
- B44 [5] A failing step aborts the build, reports the step index and its
  output, and leaves store and profile unchanged.

## Sandbox

- B50 [6] On Linux and macOS a `run` step cannot reach the network and cannot
  read the user's home directory. On a host with no sandbox oku builds and
  prints a warning that names the reason.
- B248 [6] On Linux and macOS a `run` step cannot write outside its source
  directory, its temporary `HOME` and `TMPDIR` and `{{prefix}}`: not to
  another package in the store, and not to a directory the user can write to.
- B249 [6] On Linux a `run` step sees no `/run/user`. On macOS it cannot run
  `launchctl` or open an app.
- B405 [6] On Linux and macOS a build command runs in a session of its own,
  with or without the sandbox, and cannot open the terminal oku runs in.
  Ctrl-C kills the command with all of its children, and the command fails.
- B406 [6] On macOS a `run` step cannot read the user's preferences or
  temporary directory. On Linux it cannot see the user's terminals under
  `/dev/pts`.
- B407 [6] On a host without a sandbox the approval prompt says so before it
  asks. With `require_sandbox = true` in `config.toml`, oku refuses to run a
  package's commands there, before any change.
- B645 [6] When oku runs inside another sandbox on macOS, it builds as on a host
  without a sandbox, and still unpacks a `.pkg`.
- B646 [6] In the sandbox a `run` step can use three quarters of the user's
  process limit. On Linux the kernel kills it before the user's programs when
  memory runs out.
- B523 [6] On Linux a `run` step runs as the user with no capabilities, so it
  cannot unmount what hides the home directory or make a read-only mount
  writable.
- B493 [6] On Linux and macOS a `run` step, with or without
  `network = true`, cannot connect to a unix socket outside its build, such as
  the one `ssh-agent` keeps under `/tmp` or Docker's.
- B494 [6] On Linux and macOS a `run` step cannot signal a process of the
  user's. On Linux it cannot see one either.
- B650 [6] When a `run` step in the sandbox ends or is interrupted, oku stops
  every process the step left running, also one in a session of its own. On
  macOS the step fails when oku cannot stop them all.
- B495 [6] On macOS a `run` step cannot read or change the user's clipboard.
- B635 [6] On macOS a `run` step cannot read the arguments or the environment of
  a process of the user's, and cannot attach a debugger to one.
- B636 [6] On macOS a `run` step reaches the system services for user and group
  names, notifications and the log, and no other. With `network = true` it also
  reaches the services for TLS certificates, proxy settings and DNS.
- B637 [6] On Linux a `run` step cannot reach the System V shared memory of the
  user's processes, and cannot read the keys of the user's session keyring.
- B638 [6] On Linux the `/dev` of a `run` step has the devices `null`, `zero`,
  `full`, `random`, `urandom` and `tty`, and no other. Its shared memory and
  terminals are its own.
- B640 [6] On Linux a `run` step can open Unix, IPv4, IPv6 and netlink sockets,
  and no other kind, also with `network = true`. It cannot use `io_uring`.
- B643 [6] Where AppArmor blocks the sandbox, `oku setup --sandbox` adds a
  profile that lets the oku binary create user namespaces, and builds then run in
  the sandbox. The restriction stays on for other programs. It refuses to replace
  a profile that oku did not write, and `oku self uninstall` removes its own.
- B589 [6] On Linux and macOS a `run` step can move a file or directory, and
  hard link a file, from one directory of its build into another.
- B51 [6] A `fetch` step without sha256 or sha256_url fails lint. With one, it
  may download, and the file must match that sha256, or the digest that the
  checksum file at sha256_url gives for the file's name.
- B52 [6] A `vendor` step's output hash is pinned in the lock. A later
  mismatch fails the build and keeps nothing in the store. `update` accepts
  the new hash.
- B53 [6] `network = true` on a `run` step is shown in the approval prompt and
  marks the package impure in `oku info`.
- B54 [6] Build env contains only oku's variables, the link environment, step
  `env`, and a PATH of `deps`, `needs` and the system directories of B207. A
  rustup-managed toolchain adds `RUSTUP_HOME`.
- B207 [6] The build `PATH` ends in `/usr/bin`, `/bin`, `/usr/sbin` and
  `/sbin`, in that order, so `sysctl` is found.
- B551 [6] A `run` step's shell and the shell of `completions.generate` come
  from the build's `PATH`, never from the `PATH` oku runs with, also when the
  build runs without the sandbox. A shell that the build's `PATH` lacks fails
  the step and says to add it to `needs`.
- B55 [6] `oku manifest test` builds into a throwaway store and reports
  success or the failing step. It leaves the user's store, profile, list and
  lock untouched, and it leaves no build directory behind.

## Projects and activation

- B60 [7] Inside a directory tree with an `oku.toml`, `add`, `remove`, `sync`
  and `list` act on that project. `--global` overrides. The config directory is
  never a project, and `oku sync <ref>` is refused inside one.
- B61 [7] With `oku hook <shell>` loaded, entering an allowed and synced
  project prepends its profile `bin` to PATH and exports its packages'
  `[env]`. Leaving restores both. A second prompt in the same directory changes
  nothing.
- B62 [7] Entering a project that is not allowed changes nothing and prints a
  hint to run `oku allow`, once.
- B545 [7] When the hook saves an allow while another oku allows or denies a
  project, the file keeps what that oku wrote.
- B63 [7] Editing an allowed `oku.toml` revokes the allow until `oku allow`
  runs again.
- B64 [7] Entering an allowed project whose profile is behind its lock changes
  nothing and prints a hint to run `oku sync`.
- B596 [7] Entering an allowed project that was never synced changes nothing.
  The hook says the project's packages are not installed yet and names
  `oku sync`. This holds for a clone with its lock and for a new list with no
  lock. `oku exec` refuses with the same words.
- B65 [7] The hook performs no network access and runs no manifest code.
- B66 [7] `oku env` prints the exports the hook would apply, for bash, zsh and
  fish.
- B69 [7] A manifest whose `[env]` sets `PATH`, `LD_PRELOAD` or another variable
  that controls other programs is rejected.
- B308 [7] Inside an allowed project, the hook sets the variables of its
  `oku.toml` `[env]`, with `${NAME}` and `${NAME:-default}` read from the shell
  and from other keys, and unsets a key set to `false`. Leaving gives each
  variable back the value it had before.
- B309 [7] `KEY = { prepend = [...] }` puts the entries in front of a list
  variable, a relative one from the directory of the `oku.toml`. The project's
  entries come before its `bin`. Leaving removes only those entries, and a
  variable that was not set before is not set after.
- B531 [7] Inside a project, no exported variable holds a value that the
  project's `[env]` replaced or unset, such as a `GITHUB_TOKEN`. Leaving the
  project restores it.
- B532 [7] Inside an `oku shell`, the hook line in the startup file and the
  hook in a project keep the shell's packages first on `PATH`.
- B310 [7] `KEY = { required = "hint" }` prints the variable and the hint once
  while it is unset or empty, and `oku exec` refuses to run until it is set.
- B311 [7] The global `oku.toml` `[env]` applies in every directory. Inside a
  project the project's packages override it, and the project's `[env]`
  overrides those. `oku exec` sets the same variables.
- B312 [7] oku rejects a list whose `[env]` sets `PATH` without `prepend`,
  `LD_PRELOAD`, an `OKU_` variable or another variable that controls the shell,
  and an included list with `[env]`.
- B313 [7] `oku env --json` prints each variable the directory sets, with
  `null` for one it unsets, and `oku env --dotenv` prints them as a `.env`
  file.
- B314 [7] In a shell that an older oku's hook set up, the next prompt takes
  over the old hook's state, and leaving the project removes what the old hook
  added.
- B315 [7] A project whose list has `[env]` and no packages applies without an
  `oku.lock`.
- B316 [7] `[[env.file]]` loads `.env` files in order before `[env]`, a
  later file over an earlier one and `[env]` over both. A file takes
  `export`, `#` comments, bare values that end at ` #`, single quotes as they
  are, and double quotes over several lines with escapes. Bare and
  double-quoted values expand `${NAME}`, `${NAME:-default}` and `$NAME`.
- B317 [7] A missing `.env` file prints a hint and makes `oku exec` refuse,
  unless it has `optional = true`. `unless = [names]` skips the file while one
  of the names is set and not empty, and `oku exec` then leaves out what the
  shell's hook set from it.
- B318 [7] `oku allow` covers each `.env` file of the project that git
  tracks, and says for each file whether git tracks it. A change to a
  tracked file, or git starting to track a file, stops the hook until a new
  allow. The hook applies an untracked file's changes at the next prompt.
- B319 [7] oku refuses a whole `.env` file that sets a variable a list may
  not set, such as `LD_PRELOAD`, with a hint.
- B320 [7] `secret = true` decrypts an `[[env.file]]` with age or with sops
  before oku reads it as a `.env` file. A file that does not decrypt prints
  the reason as a hint and makes `oku exec` refuse.
- B321 [7] An `[[env.file]]` with `scope = "exec"` loads for `oku exec`
  alone. The hook and `oku env` leave its variables out.
- B322 [7] `OKU_ENV=<env>` applies the `[env]` of the project's
  `oku.<env>.toml` over its `oku.toml`, and `oku.local.toml` applies over
  both, in the hook, `oku exec` and `oku env`. A missing `oku.<env>.toml`,
  `OKU_ENV=local`, or an overlay that holds anything but `[env]` prints a hint
  and makes `oku exec` refuse.
- B323 [7] `oku allow` covers every overlay that git tracks, whatever
  `OKU_ENV` names. An untracked overlay, and the `.env` files it loads, change
  without a new allow. Asking git runs no program the repo names, such as its
  `core.fsmonitor`.
- B471 [7] In a project whose own `oku.toml` names a package, include or
  runtime from a source the user has not trusted, `sync`, `update` and `add`
  name each source and ask once on a terminal. A no installs nothing, and
  without a terminal they refuse and name `oku allow` and `--yes`. A source is
  a forge owner or top group, the host of a URL or git ref, an npm scope, or
  the package of any other registry. `localhost` and `127.0.0.1` need no trust.
- B472 [7] `oku allow`, `--yes`, a ref typed in `oku add`, and `[trust] sources`
  in `config.toml`, as an owner or one forge repo, trust a source. oku keeps
  what the user trusted in `trust/sources.toml` in the data directory.
- B473 [7] The global list's entries need no trust, and neither does what a
  trusted source names in turn, a dep or an include of its own.
- B474 [7] `outdated`, `list` and the other commands that read an untrusted
  project's list refuse with the same message.
- B477 [7] For a package that the project's `oku.lock` pins, the trust
  question names who serves its downloads for this machine when that is not
  its source: the host, or on a shared host such as `github.com` the host and
  owner. Registry packages get no such line.
- B625 [7] In a project's list, and in a manifest file that it names, a
  `git+file://server/x` ref has the source `server`. On Windows a path on a
  network share, such as `\\server\share\x`, has the same source, unless the
  project is on that server. oku does not open the path before the user trusts
  the source.
- B626 [7] A remote manifest may not depend on a path or a `git+file://` repo,
  and a remote list may not name one.
- B612 [7] An inferred manifest in a project's `oku.lock`, or in one of its deps,
  needs its own trust when it names a download, a version source, a git repo or
  a dep of another owner, host or registry package. So does one with a command,
  a service, a variable, a `[host]` package or a build step that inference does
  not write. `sync`, `update` and `add` name each of these and ask, also when
  the user trusts the source. `oku allow` and `--yes` trust the manifest and
  print the same lines. A dep on a `[runtimes]` entry of the project's list or of
  `config.toml` needs no question. A dep on a runtime that only an included list
  names needs one. The answer covers that exact manifest for that ref, and oku
  keeps a sha256 of both in `trust/sources.toml`. A manifest that oku inferred on
  this machine needs no question.
- B615 [7] For a manifest file that a project's list names, the trust question
  names each source in the file: a download, a checksum file, a version source,
  a git repo, a registry package or a dep. It covers an included list file too,
  and each manifest or list file that such a file names. A URL on a forge counts
  as its owner. A URL of npm, PyPI, crates.io or the Go module proxy counts as
  its package. A source the user trusts needs no question. `oku add` of a
  manifest file trusts the sources in it.
- B614 [7] In a project, oku refuses a commit in `oku.lock` that is not on the
  default branch of its repo, for a manifest, a dep and an included list, with
  `--yes` too. The error names the commit and `oku update`. oku asks the host
  once per commit and keeps a yes in the cache. It asks nothing about a commit
  that it pinned itself on this machine, or about the global lock.
- B324 [7] The hook sets `OKU_PROJECT` to the project's directory while the
  project applies, and removes it outside one or when the project does not
  apply. `oku exec` sets it for its command in a project.
- B67 [7] Project packages shadow global ones on PATH while active.
- B68 [7] The hook exports `[env]` of global packages in every shell.
- B219 [7] The hook loads the completions under the global profile
  `share/completions` for bash, zsh and fish, and the completions of `oku`
  itself in every shell. In zsh the hook registers the package files by name
  once `compinit` has run, whether the hook line comes before or after it.
- B627 [7] No shell runs a completion file of a package before the user
  completes a program of that package. bash and PowerShell run the file named
  after the program. When no file has that name, they run every file of the
  package.
- B341 [7] In bash and zsh the hook clears the paths the shell remembers for
  programs before each prompt. After `add`, `remove`, `rollback` or `sync` in
  an open shell, a program runs from the new generation, and a removed program
  runs from the next directory on `PATH` that has it.

## Apps, fonts, services

- B427 [8] A system service runs as the user who installs it, from boot: a
  launchd `UserName`, a systemd `User=`, or an S4U task on Windows.
  `run_as = "root"` on the entry runs it as root or SYSTEM, and `sync --system`
  says so before it asks. Any other `run_as` is an error.
- B459 [8] Every edit oku makes to a list entry keeps its `run_as`. `oku add`
  of a listed package keeps it while the entry stays in system scope.
- B417 [8] A systemd unit that oku writes holds each argument and variable on
  its own line: a control character becomes a `\xNN` escape, and `$` in an
  argument becomes `$$`.
- B70 [8] A package `app` appears in the OS launcher for the current user.
  `remove` and `rollback` take it away again.
- B175 [8] A `font` or `man` entry may be a pattern such as `fonts/*.ttf` or
  `**/*.otf`. `*` and `?` match within one path segment and `**` matches any
  depth. oku resolves it once at install, and a pattern that matches no file is
  an error that names the pattern.
- B71 [8] A package `font` is usable by applications for the current user.
  `remove` and `rollback` take it away again.
- B379 [8] An app or a font that oku places is a clone of the file in the store
  where the filesystem clones, and a copy of its bytes elsewhere. The placed
  file is the user's own either way. Writing to it leaves the store path alone.
  It keeps the modes and the symlinks of the bundle it came from, and the owner
  can write in every directory of it.
- B72 [8] oku unpacks dmg, pkg, deb, rpm and AppImage downloads without
  executing anything inside them. `.msi` follows in step 9. A FIFO in a disk
  image is left out, and the copy does not wait on it.
- B301 [8] When the top of a `.dmg` holds a `.pkg` and no app, oku unpacks
  each package into a folder named after it, so `bin` and `app` name files of
  its payload. oku keeps the packages of an image with an app as files.
- B443 [8] When a `.pkg` component's install location names a bundle, such as
  `/Applications/Tool.app`, and its payload holds only the bundle's
  `Contents`, oku unpacks the payload into a folder of the bundle's name. A
  cask that installs such a package then translates with its app.
- B648 [8] In a `.pkg` a symlink to an absolute path under the package's install
  location names a file of the package. oku refuses a link to any other absolute
  path.
- B444 [8] When `sync --system` or `self uninstall` would remove an app in
  system scope while macOS has a system extension or driver of that app turned
  on, oku stops before any change and says to turn the extension off from the
  app. A rollback leaves system scope to the next `sync --system`, as B75 says. Once it is off the command goes through. An update that replaces the
  app is not stopped.
- B287 [8] A disk image that a killed oku process left mounted does not stop
  the next install of it. That install detaches it and unpacks the image, and
  `oku gc` detaches it too.
- B73 [8] A package with `service = true` in `oku.toml` is running after
  `sync` and after the next login. Without it, the service is installed and
  stopped.
- B184 [8] oku installs a `[[service]]` with `when` on the platforms that
  `when` matches and on no other. Two services of a package may share a name
  when their `when` tables match different platforms.
- B276 [8] A `[[service]]` `when` and a build step's `when` take one table or
  an array of tables, as a list's `when` does, and match a platform when any
  table does.
- B185 [8] On a Linux machine that systemd does not run, or without
  `systemctl`, oku installs a package that ships a service, installs no
  service, and says so once with the reason.
- B170 [8] The `args` and `env` of a service expand `{{home}}`, `{{config}}` and
  `{{data}}`. On macOS and Linux a service of the user finds the programs of
  the global profile on its `PATH`, unless its `env` sets `PATH`.
- B581 [8] A `[[service]]` with `schedule = { every = "15m" }` or
  `{ at = "03:00", weekdays = [...] }` is a job. With `service = true` the OS
  runs it on that schedule, through launchd, a systemd timer or a Task
  Scheduler trigger, and never at install or login. `service status` says
  `idle, runs every 15m`, `service start` runs it once now without reporting
  its end as a failure, and a changed schedule reaches the OS with the next
  update. A schedule with both `every` and `at`, with a `restart`, or with a
  value outside its form fails `manifest lint` and the install.
- B582 [8] A `[[service]]` with `interactive = true` gets the scheduling of an
  app. Its launchd plist has `ProcessType` `Interactive`, its Task Scheduler
  task runs at normal priority, and its systemd unit waits for the graphical
  session (B593). Without it
  the service keeps the manager's default. `interactive` with a `schedule`
  fails `manifest lint` and the install.
- B593 [8] On Linux an `interactive` user service has a unit with `PartOf`
  and `After` on `graphical-session.target`, no `Requisite`, and
  `WantedBy=graphical-session.target` in place of `default.target`. Without a
  graphical session `sync` enables it and starts nothing. `sync` and `service
  status` then say that it starts with the graphical session. An
  `interactive` service in system scope fails on Linux.
- B74 [8] `oku service start|stop|restart|status|logs` behave the same on all
  three OSes.
  `start` of a name that no package ships says so, and says when no package
  ships any service.
- B203 [8] `oku service start` and `restart` look at the service again one
  second after starting it. A program that has exited by then is reported as
  `<name> started and then exited` with where its log is, and the command
  fails. `status` reports what the manager says and never fails for that.
- B428 [8] `oku setup --system` refuses a root that exists and belongs to
  someone other than root, Administrators or the user, or is a link, before it
  elevates.
- B75 [8] System scope needs `--system`. oku names what it will write and
  prompts before elevating, and `--yes` answers the prompt. Without the flag
  oku never elevates. It leaves system scope unchanged and lists what is
  pending.
- B76 [8] Rolling back to a generation restores which services are enabled.

## Windows

- B80 [9] Profile `bin` entries are shims that exec the store binary with
  arguments, stdio and exit code passed through.
- B553 [9] On Windows oku turns the slashes of a `bin` table's `run` into
  backslashes. It does the same for each arg that holds `{{pkg}}`, `{{prefix}}`
  or `{{dep.<name>.prefix}}`. Any other arg, such as `/C`, reaches the program
  as written.
- B81 [9] A binary with DLL deps in other store paths, or beside its real file
  anywhere in its own download, starts from any working directory, and so does
  a build step that runs such a binary of a dep.
- B430 [9] On Windows each DLL of a runtime dep has a hard link beside the
  package's programs in the store, unless the package ships a file of that
  name, so a DLL of the same name in the working directory does not load first.
  The profile leaves these links out of its `bin`, so two packages with one dep
  install together. A dep at another version gives the package another store
  path, whose links hold the new DLLs.
- B288 [9] On Windows, two `.msi` downloads in one sync both unpack, one
  after the other.
- B269 [9] On Windows, a build step with `shell = "pwsh"`, and oku's own steps
  for `npm:`, `pypi:`, `go:` and `cargo:` refs, run PowerShell 7 when it is on
  `PATH` and the Windows PowerShell 5.1 that Windows ships otherwise. The
  Windows live test builds a `go:` and a `pypi:` ref with PowerShell 7 off
  `PATH`.
- B598 [9] On Windows, a `vendor` step of every kind runs through PowerShell
  and needs no `sh` among the build's tools. `npm` runs npm's own script with
  `node`, and `pip` runs `python -m pip`.
- B599 [9] On Windows a build step runs a dep's program from its real file in
  the dep's download. A program that runs or reads the files beside it, such as
  the `gcc.exe` of llvm-mingw, then finds them.
- B630 [9] On Windows a file or a folder of a package opens in the profile,
  also when the user may create symlinks and the store holds one for it.
- B429 [9] Outside Windows, and for oku itself under its own name, a `.shim`
  file beside the binary runs nothing.
- B432 [9] On Windows `oku run` counts the programs of a package without the
  `.shim` spec beside each, and starts the file that the spec names.
- B82 [9] `oku hook pwsh` gives B61 to B68 in PowerShell, on Windows, macOS
  and Linux, and keeps `$LASTEXITCODE` across the prompt.
- B412 [9] `oku hook pwsh` and `oku env --shell pwsh` double every single
  quote PowerShell reads in a value, U+0027 and U+2018 to U+201B.
- B366 [9] On Windows, `oku gc` deletes old generations and unused store paths
  while a program that oku installed runs, through its shim or from the store.
  What Windows keeps in use moves to `<data>/oku/trash` or the store root's
  `trash`, and a later `gc` deletes it once nothing uses it.
- B367 [9] Stopping a Windows shim stops the program it started. A process
  that the program starts keeps running.

## Cache and signing

- B424 [10] An artifact with a `signing_key` installs only when the signed
  comment names its file as `file:<name>` or holds the version as a word of
  its own. A signature for another file or version fails.
- B85 [10] With a cache configured and its key trusted, a package present in
  the cache is substituted and no build step runs.
- B86 [10] A cache entry with a missing, invalid or untrusted signature is
  ignored and the package builds locally.
- B87 [10] `oku cache push` writes the signed closure of the named packages
  into a directory. It takes every build, one from a source archive too, and
  leaves out downloads. Impure packages are refused.
- B365 [10] `oku cache push` writes each shared file with the mode it had
  before the store shared it, so an entry does not depend on what else the
  store held.
- B88 [10] A non-relocatable entry built under a different store root is never
  substituted.
- B89 [10] A manifest with `signing_key` has its artifacts verified against
  it. The key is pinned in the lock, and a changed or dropped key stops `sync`
  and `update` until `--accept-key`. When the manifest drops its last signer
  and the lock recorded a signature check, the refusal names
  `--accept-weaker-check` too.
- B539 [10] The lock records the time in a download's minisign signature as
  `signed_at`. `update` to a newer version stops when the new download's
  signature is older, and neither its signed comment nor its file name names
  the version. `--accept-weaker-check` takes it.
- B496 [10] Each platform entry of the lock records in `verified` what oku
  checked its download against: `minisign`, `manifest`, `checksum-file`,
  `published` or `first-use`. A sync that reuses the pin writes the same lock.
- B497 [10] `update` and `add` stop when they would pin a download of the same
  ref that oku checks more weakly than the lock recorded, and name the
  platform and both checks. `--accept-weaker-check` takes it. A checksum file
  and a published digest rank the same.
- B590 [10] When only its source publishes the digest of a build's source
  archive, the lock records `published` for that archive on every platform it
  pins, never `manifest`.
- B591 [10] When several platforms of the lock pin the same file, `update` and
  `add` compare the new download against the weakest check any of them
  records.
- B594 [10] `update` writes the `verified` of every `[lock]` platform again
  from what states the digest now, also where the version did not change.
  The lock then does not depend on which machine ran it, and a second
  `update` writes the same lock. It downloads nothing for it. A download that
  nothing states a digest for keeps its label. Such a build source gets
  `first-use`.
- B603 [10] `update` warns when a download has another digest than the lock
  pinned for the same version and URL. It names the package or the dep, and
  each platform in the lock where the digest changed. `--dry-run` warns too.
  When oku can check the new file only more weakly, `update` stops as it does
  for a new version.
- B498 [10] `add --dry-run` shows the check, with `verified` in `--json`, and
  `info` shows the check the lock recorded for the machine.
- B499 [10] With `[lock]` `unverified = "refuse"`, `add`, `update`, `sync`,
  `shell` and `run` do not trust a download that nothing states a digest for,
  on any platform they pin. A package that the lock holds stays at its locked
  version and the command goes on, saying so. `--accept-unverified` trusts it,
  oku never refuses a digest the lock pins, and another value is an error.
- B500 [10] `unverified = "warn"` asks `trust it?` on a terminal, once for
  every platform of the same version, and refuses without one. `"allow"`, the
  default, trusts the download and says so.
- B501 [10] An artifact with `sigstore_bundle`, or with `sha256_url_bundle`
  for its checksum file, installs only when the bundle shows that the
  manifest's `signer_workflow`, at any ref, signed those bytes in a run for
  the repo of the releases and for the release's tag. The lock records
  `verified = 'sigstore'`.
- B547 [10] oku refuses a Sigstore certificate that no certificate
  transparency log in Sigstore's trust root recorded, and nothing enters the
  store.
- B502 [10] With `attestations = true`, an artifact installs only when GitHub
  holds an attestation of its digest that `signer_workflow` signed in a run
  for the repo of the releases, at any ref.
- B503 [10] The lock pins `signer_workflow`, and a changed or dropped one stops
  `update` until `--accept-key`.
- B504 [4] An `aqua:` entry keeps a `cosign` check that names a GitHub Actions
  workflow and the release's tag, with a bundle or with a signature and a
  certificate, and its `github_artifact_attestations`, as `signer_workflow`,
  `attestations` and the bundle or signature keys.
- B505 [10] An artifact with `sigstore_signature` and `sigstore_certificate`,
  or the same pair for its checksum file, installs only when Rekor holds an
  entry of that signature and certificate, and the certificate passes the
  checks of B501.
- B506 [10] `sigstore_bundle` and `sha256_url_bundle` also take a bundle in
  cosign's older format.
- B507 [10] An artifact with `provenance` installs only when a line of the file
  shows that a builder of slsa-github-generator that slsa-verifier trusts, at a
  release of the builder, built the download for the repo of the releases and
  the release's tag. A line is a Sigstore bundle, or a signed envelope that
  Rekor holds. An `aqua:` entry keeps its `slsa_provenance` as `provenance`.
- B508 [4] A manifest inferred from a github.com release keeps the cosign
  bundle or signature and certificate of the checksum file or the asset, and
  the GitHub attestations of the asset, when their certificate names a run for
  the repo, with that run's workflow as `signer_workflow`. It keeps the
  release's provenance when a builder oku trusts made it for the repo.
- B522 [4] With no signature by a workflow of the repo, a manifest inferred
  from a github.com release that holds exactly one cosign public key keeps it
  as `signing_key`, with the bundle or signature of the checksum file or the
  asset, when the key made that signature.
- B509 [10] A `signing_key` on a package's entry in `oku.toml` applies to its
  manifest from the first install. oku checks every download against it, and
  refuses a manifest that names another key or a key that is neither
  minisign's nor cosign's. With a cosign key, an artifact that names no bundle
  or signature fails.
- B510 [10] A `signer_workflow` on a package's entry in `oku.toml` must be the
  manifest's. A manifest that names another workflow, or has an artifact with
  no Sigstore signature and no `attestations`, fails.
- B511 [10] `oku verify` names each file of an installed package or dep that
  changed, appeared or went away since oku installed it, leaves out
  `__pycache__` folders, and exits with code 1. `--repair` removes those
  packages, and the next `sync` installs them again.
- B634 [10] `oku verify` reports no change for an untouched package that has a
  tab or a line break in a file name. Such a name adds no line to the record of
  the package's files.
- B512 [10] `oku verify` notes a package that oku installed before it recorded
  files, and does not fail for it.
- B515 [10] `oku verify --record` records the files of each package that has
  no record, and later runs check it. It never replaces a record.
- B517 [10] On macOS and Linux a package's store path is read-only once oku
  has made it, so a program cannot write into it, and gc still deletes it.
- B519 [10] With a cosign `signing_key`, an artifact installs only when the
  bundle or signature it names, of the download or its checksum file, is by
  that key and in the transparency log, and `oku.lock` records
  `verified = "cosign"`.
- B521 [10] GitHub's own Sigstore signs the attestations of a private repo.
  oku checks such an attestation against GitHub's trust root, and it passes
  the checks of B502 only with a timestamp of GitHub's timestamp authority.
- B520 [4] An `aqua:` entry whose `cosign` check names `--key` becomes a
  manifest whose `signing_key` is that key, which oku reads from its URL at
  the newest release. Its artifacts name the bundle or signature with no
  certificate. A check that skips the log, or whose key oku cannot read,
  stays out.
- B513 [10] oku does not install a new version of an `npm:`, `pypi:`, `cargo:`
  or `go:` package that OSV lists with a `MAL-` advisory, and `add --dry-run`
  stops the same way. A package the lock holds stays at its locked version,
  and the command goes on, naming the advisory.
- B514 [10] When oku cannot reach OSV, it installs the version and warns that
  it could not check it. It warns about a dep too, and in `oku shell`,
  `oku run`, `oku manifest test` and `add --dry-run`.
- B516 [10] A build stops when OSV lists a package that its vendor step
  installed as malicious, before any install script or build step runs, and
  names the package and the advisory. When oku cannot reach OSV, the build
  goes on with a note.

## Tooling

- B90 [11] `oku shell <ref>...` opens a shell with those packages on PATH and
  leaves `oku.toml`, the lock and every profile unchanged.
- B628 [11] On Windows `oku shell` and `oku run` start a program that runs
  through another one, such as a program of an `npm:` package. They make its
  shim in a temporary directory and delete it when they end.
- B629 [11] A bare `oku shell` starts `$SHELL`. When that is not set it starts
  PowerShell on Windows, PowerShell 7 before Windows PowerShell, and `/bin/sh`
  elsewhere.
- B388 [11] `oku run <ref>` puts the package in the store, starts its app and
  exits with the app's code. It leaves `oku.toml`, the lock and every profile
  unchanged, and places no launcher, no copy of an app and no font.
- B389 [11] `oku run` takes the app from the package's store spec on Linux and
  Windows, and on macOS from a bundle under `apps/`. In a bundle it starts the
  program `CFBundleExecutable` names, or the only program in `Contents/MacOS`
  when the plist does not say.
- B390 [11] A package with no app and one program in `bin` runs that program.
  With no app and several programs `oku run` fails, names them and points at
  `oku shell <ref> -- <program>`. A package with neither fails naming the
  package.
- B391 [11] A package with several apps fails and names them. `--app <name>`
  picks one, ignoring case and a `.app` suffix, and a name the package does not
  have fails naming the apps it does have.
- B392 [11] Arguments after `--` reach the program `oku run` starts, and its
  standard input, output and error are oku's own.
- B393 [11] That program runs with the package's `bin` first on `PATH` and its
  `[env]` set, as in `oku shell`.
- B394 [11] `oku run` takes one ref. A second ref fails and points at
  `oku shell`.
- B395 [11] `--yes`, `--accept-key`, `--min-release-age`, `--accept-unknown-age`
  and `--verbose` work on `oku run` as on `oku shell`, and a download that
  publishes no checksum prints the same warning.
  A `--min-release-age` that does not parse names the flag.
- B396 [11] The package `oku run` installed stays in the store and no generation
  holds it, so `oku gc` deletes it.
- B399 [11] `--from-source` on `oku run` and `oku shell` builds the package even
  though a prebuilt download fits, as on `oku add`.
- B398 [11] `oku run` starts the file itself, not the link the store holds to
  it, so that macOS can issue a sandbox extension for a bundle and a program
  finds what sits next to its own file.
- B397 [11] `--asset` and `--bin` steer an inferred manifest on `oku run` and
  `oku shell` as on `oku add`, so a repo whose asset names no platform still
  runs. They describe one download, so `oku shell` fails when more than one ref
  comes with them.
- B91 [11] `oku doctor` reports store root, sandbox availability, hook status,
  PATH order problems and broken profile links. It finds the hook line in any
  file the user's shells read at startup, whether the line names `oku` or
  `oku.exe`. A commented line does not count. For PowerShell it reads
  `profile.ps1` and `Microsoft.<host>_profile.ps1` under `.config/powershell`,
  `Documents/PowerShell` and `Documents/WindowsPowerShell`, with `Documents`
  where Windows records it, which OneDrive may move.
- B606 [11] `oku doctor` writes two identical files in the store, shares them as
  an install does and deletes them, and notes when they did not become one copy
  on disk. It notes the store paths whose files `oku gc` can still share. It
  also notes when `oku gc` would delete at least 50 store paths and over half of
  all, and when only old generations use that many and `config.toml` has no
  `[gc]`. None of these is a problem, so none changes the exit code.
- B92 [11] `oku self update` replaces the oku binary after verifying its
  signature.
- B425 [11] `oku self update --nightly` checks the nightly's signed
  `checksums.txt`: the comment names the release's commit and a time newer
  than the running nightly, and the file lists the sha256 of the binary.
  Otherwise it fails and leaves oku as it was.
- B246 [11] `oku self update` refuses a binary whose signature the release key
  made for another release, and names both releases.
- B374 [11] `oku self update` takes the newest release made at least the
  global list's `min_release_age` ago, 1 day unless it says otherwise, and
  says which newer release waits and until when. It never takes a release
  older than the one that runs. `--min-release-age` replaces the age for one
  run, and `--to` and `--nightly` skip it.
- B111 [11] `oku self update --nightly` replaces the oku binary with the build
  of the `nightly` release after the same signature check, and changes nothing
  when the running binary is that build.
- B221 [11] On a nightly build, `oku self update` without a flag refuses and
  names `--nightly` and `--release`. `--release` goes back to the newest
  release. `--to <tag>` takes that release, older or newer, after the same
  signature check, and says so when the running binary is that release. After
  a replacement oku prints the link to the release's notes.
- B584 [11] `oku self man` writes a man page for each command into
  `share/man/man1` beside the `bin` that holds the oku binary, or into `man1`
  under `--dir`. A page holds what `--help` prints, with the whole synopsis.
  It first removes the pages it wrote before, and leaves a page of another
  program.
- B585 [11] On macOS and Linux, `oku self update` runs the new binary's
  `self man`, after removing the old binary's pages. When that fails, the
  update still replaces oku and prints why.
- B232 [11] While oku asks the user something, such as a build approval or
  the password for `sudo`, the rows and build logs of the packages that
  install in parallel wait, and appear below the answer once the user gives it. Two
  packages that need an approval ask one after the other.
- B436 [11] A yes or no question defaults to no. On a terminal one key
  answers it. `y` is yes, and `n`, Enter, Esc or Ctrl-C is no. The question
  then becomes one line with the answer. From a pipe each question reads its
  own line, and only `y` or `yes` is yes.
- B437 [11] With `NO_COLOR` set, a terminal prints no colour codes and keeps
  its glyphs, table headers, `~` paths, fitted widths and live wait lines.
- B595 [11] On a terminal, oku prints a path under the home directory from
  `~`. The lines that `sync` and `rollback` print for files, secrets, settings
  and apps do this too. A path that oku resolved through a link to the home
  directory also starts with `~`, such as `/private/tmp/you/.vimrc` when
  `HOME` is `/tmp/you`.
- B176 [11] While oku waits for a download, a lookup, a clone, an unpack, a
  cache or a build step, stderr says what it waits for and for which package.
  A terminal shows one line per package, from its first wait to its last, with
  the time and the bytes so far, which goes away when the wait ends. A URL shows
  as the file it names, and a download of known size gives a percentage.
  Anything else gets one line for each wait.
- B554 [11] On a terminal a package's line shows once one of its waits has run
  for 0.2 s, so a wait that the cache answers draws nothing. After that the
  package's next waits show at once, so its line stays from one wait to the
  next.
- B559 [11] On a terminal, a request that runs for 1 s shows
  `waiting for <host>` when its package has no other wait running. A slow host
  then never leaves the screen blank. While the package has a wait of its own,
  such as a download, its line shows that wait instead. A pipe gets no line for
  a request.
- B567 [11] `oku -v` on its own prints the version, as `oku --version` does.
  Before a command, `-v` is that command's `--verbose`, so `oku -v sync` is
  `oku sync -v`.
- B573 [11] `hook`, `env --shell` and `completion` take PowerShell as `pwsh`
  or `powershell`. `oku completion` of a shell it does not know fails, as
  any group of commands does with a subcommand it does not have.
- B566 [11] Shell completion reads files on the machine only. It offers the
  packages of `oku.lock` for `remove`, `update`, `info`, `why` and
  `--rebuild`, and the generations for `rollback`. It offers the services for
  `service`, and the sources, caches and keys of `config.toml` for their
  `remove` and `revoke`. It offers the shells for `hook` and `--shell`, and the
  ref schemes and source aliases for `add`, `run` and `shell`.
- B574 [11] Under its table, `oku outdated` says `oku update` takes the
  newest versions only when a package's newest is newer than its locked
  version, and names the packages whose `version` in `oku.toml` keeps them
  below the latest.
- B565 [11] `--exit-code` makes `oku outdated` exit with 2 when `oku update`
  would take a newer version. `sync --dry-run` and `update --dry-run` exit
  with 2 when something would change, `oku.lock` included, and `self update --check` when a newer
  release exists. A failure still exits with 1, and without the flag each
  exits with 0. On `sync`, `update` and `self update`, `--exit-code` needs
  `--dry-run` or `--check`.
- B562 [11] With `OKU_TRACE` naming a file, every command appends a line to
  it for each request and each wait: when it started, how long it took, the
  package, what it was, and for a request the answer. A URL's query and user
  part stay out.
- B93 [11] The install script puts one static binary in place, has it write
  its man pages, and prints the hook line for the user's shell. It needs no
  root and edits no existing file.
- B220 [11] The install script prints the installed version, and ends with the
  next commands: `oku doctor`, a first `oku add`, `oku self update`. When a
  startup file loads the hook already, it says so instead of printing the line
  again. On Windows that is any of the four files `$PROFILE` names.
- B601 [11] When Group Policy sets PowerShell's execution policy to
  `Restricted` or `AllSigned`, the Windows install script prints no profile
  line. It prints one command that puts the global profile's `bin` and oku's
  directory in front of the user `PATH` in `HKCU\Environment`, keeps that value
  `REG_EXPAND_SZ` and its other entries, and changes nothing when run again.
  Once the user `PATH` has both, the script says so. When the policy is
  `Restricted` without Group Policy, the profile command starts with
  `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned`.
- B602 [11] On Windows, when Group Policy blocks PowerShell profiles as in
  B601, `oku add` and `oku doctor` give the B601 command in place of the hook
  line, and `oku doctor` counts the global `bin` on `PATH` as set up, without
  completions or project environments. `oku self uninstall` then names both
  folders to remove from the user `PATH`.
- B403 [11] With `minisign` on `PATH`, the install script checks the release
  signature and its signed comment: `oku <OKU_VERSION>` when a release is
  named, else an `oku v` release. `OKU_REQUIRE_SIGNATURE=1` refuses when
  `minisign` is missing. A failed check installs nothing.

## Transactions

- B130 [12] An `add`, `remove`, `sync`, `update` or `rollback` that fails at
  any point leaves the active generation, `oku.lock` and every app, font,
  service, file and setting as they were before the command.
- B131 [12] oku finds every failure it can before the first change: a
  download, a checksum, a build, a template, a target it does not own, a
  setting of the wrong type.
- B167 [12] `sync --dry-run` and `update --dry-run` run every check of a real
  run, print what would change, and change nothing: no generation, no lock, no
  file, no service, no setting. They fail where the real run would fail.
  In a pipe they print only the `would` lines, and no row of a real change.
- B605 [12] A dry run of `sync`, `update`, `remove` or `rollback` prints what
  would change in `oku.lock` for each package, dep and included list that no
  other line names. It says `already in sync` only when `oku.lock` stays the
  same too. With `--json`, such a change has the
  `kind` `lock` and its `oku diff` row in `lock`.
- B578 [12] `--diff` with `--dry-run` on `sync`, `update`, `remove` and
  `rollback` prints, under each file oku would write, the lines that change
  with two lines of context, and `--json` gives each such file a `diff`. A
  secret prints as `{{secret.<name>}}` and never as its value. A file with
  secrets that is written again reads as one `would change` line. `--diff`
  without `--dry-run` fails before it does anything.
- B579 [12] `sync` on an `oku.lock` with git merge conflicts reads both sides
  from git's index, merges them, says which side it took for each package
  whose versions differ, and syncs. A package on one side stays, a package on
  both takes the newer version, and at the same version the platforms and
  deps of both. A dry run or a failed sync puts the conflicts back,
  `--locked` refuses to merge, and a lock whose sides git no longer holds is
  refused. Any other command that reads the lock says to run `oku sync`.
- B132 [12] When a step of the apply fails, oku undoes the steps it made and
  reports the error of the failed step.
- B133 [12] After an oku process was killed during a change, the next command
  puts the machine back first, and says so.
- B134 [12] When oku cannot undo a step, it names what is left, and
  `oku doctor` reports it until the user resolves it.
- B243 [12] While one oku process changes the machine, another command that
  changes it waits, prints `waiting for oku process <pid> to finish`, and runs
  once the first one ends. A command that only reads, such as `list`, does not
  wait.
- B527 [12] A command that undoes a change that did not finish keeps an
  `oku.toml` or `oku.lock` that the user edited since, unless oku was killed
  while it wrote them, and says so.
- B528 [12] A generation that a killed oku left without its state file does not
  stop `oku generations`, and `oku gc` deletes it. A store path that a delete
  left half done is replaced, not used.
- B533 [12] A change stops and names a `text` or `render` file that the user
  edited in place, or a `link`, `text`, `render` or `secret` entry whose link the
  user replaced with a file of their own, and writes nothing. When a `link`,
  `text` or `render` entry with a replaced link leaves the list, oku keeps the
  user's file and says so. A file with a writable mode gets its own copy in each
  generation.
  The decrypted copy of a secret goes when its target and its entry are gone.
- B534 [12] A Linux desktop entry runs a program whose store path holds a space
  or another character that the Desktop Entry spec reserves. The step that
  runs as root refuses a service name that a manifest could not have.
- B530 [12] `oku gc` keeps a store path that an app, font, service or
  launcher in the ledger runs from, with its deps, and one that a running
  `oku shell` or `oku run` uses. It deletes the record of a session that
  ended.
- B244 [12] `oku gc` deletes a temporary directory that a killed install left
  in the store.
- B286 [12] `oku gc` deletes the entries in the system's temporary directory
  that an oku process made, named `oku-<kind>-<pid>-<number>`, whose process
  has ended, and keeps those of a process that runs and any other name that
  starts with `oku-`. `--dry-run` names them and deletes nothing.

## Files

- B414 [13] A `[files]` target must stay inside its location after oku fills
  in the list's variables. One that leads out, typed or through a variable,
  is an error, and `sync` changes nothing.
- B415 [13] `oku system-apply`, which runs as root, takes only an app or font
  target directly inside the system apps or fonts directory. It refuses a path
  that cleaning changes, such as one with `..` or `.` in it.
- B135 [13] A `link` entry makes the target a link to the source. An edit to
  the source shows at the target without a sync.
- B136 [13] A `text` entry writes that text to the target, with `mode` when
  given.
- B137 [13] oku refuses a target that exists and that it did not write, names
  it, and changes nothing. The target of a `merge` entry may exist (B653).
- B138 [13] A target whose entry leaves the list is gone after `sync`.
  `rollback` brings it back with the bytes it had.
- B139 [13] A target starts with `{{home}}`, `{{config}}`, `{{data}}`,
  `{{appdata}}` or `{{localappdata}}`. One that this OS lacks is an error,
  unless `when` excludes the entry.
- B140 [13] A link source may start with `{{pkg.<name>}}`, and follows that
  package to its new version on `update`.
- B141 [13] On Windows a linked directory is a junction and a file is a copy.
  oku stops before any change when a copy was edited by hand, and names it.
- B192 [13] A `text` or a `render` entry may hold `vars`, a table of strings
  that overrides `[vars]` for that entry. Two entries may share a target when
  their `when` clauses differ. `vars` on a `link` or a `secret` entry is an
  error.
- B653 [13] A `merge` entry sets the keys of its JSON source in the JSON file at
  the target. An object adds its keys to the object of the same name, and any
  other value replaces the whole value. Every other key, the comments and the
  mode of the target stay as they were. oku creates a target that does not
  exist. Strings of the source take variables, locations and
  `{{pkg.<name>}}`.
- B654 [13] When something other than oku changed or deleted a merged key,
  `sync` and `update` write it again and name it, as B149 and B651 say for a
  setting. Another layout or another form of the same number is no change.
- B655 [13] A merged key that leaves the source gets back the value it had before
  oku first wrote it, or is deleted when it had none. An object that this leaves
  empty goes too, unless a line above it has a comment. oku removes a file that
  holds only `{}` after that. Both hold when the object or the file was empty
  before oku.
  `rollback` and `self uninstall` do the same.
- B656 [13] oku stops before any change and names the file when a merge source or
  target is not a JSON object, when either has a key twice on the path of a
  merged key, or when a value above a key to set is not an object. A key to
  remove does not exist in that case, and oku goes on. A source with an empty
  object or `{{secret.<name>}}` is an error, and so is a `merge` entry with
  `mode`.
- B657 [13] A merged key may change from a plain value to an object and back.
- B587 [13] A `[files]` entry with `also` places the same file at each target
  of `also` too, with every other key of the entry. Each target is a file of
  its own, which a later sync removes alone. A list names each target once. It
  is an error when two of its entries name the same target, when one entry
  names it twice, or when `also` is empty.
- B204 [13] A directory that oku creates above a `text`, `render` or `secret`
  target is `0700` when the entry is a `secret` or has a `mode` that gives
  group and others nothing, and `0755` otherwise. An existing directory keeps
  its mode. Modes do not apply on Windows.
- B205 [13] A `text`, `render` or `secret` entry with `mode = "0755"` is a file
  the user can run, and a sync that changes only the mode applies it.
- B171 [5] An artifact's `lib`, `include` and `share` entries, files or
  directories, fill those directories of the package, and a build that depends
  on the package finds its headers and libraries there.
- B166 [13] An artifact with `data = true` exposes nothing and puts nothing on
  `PATH`, and a link source reaches its files with `{{pkg.<name>}}`. An
  artifact with no output and no `data` key is an error that names the key.
- B142 [13] A project list with `[files]`, `[vars]` or a settings table is an
  error.

## Variables and templates

- B143 [14] A `render` entry writes its template with each `{{name}}` replaced
  by the value from `[vars]`. The file is read-only.
- B144 [14] A name that is not set fails before any change, with the file and
  the line.
- B145 [14] A table under `[vars]` gives names joined by a dot, and
  `{{ name }}` with spaces is the same as `{{name}}`.
- B146 [14] Changing a variable re-renders every file that uses it in one
  generation. `rollback` restores the bytes of the generation before.
- B147 [14] `[vars]` of an include are overridden by a later include and by
  the user's own list.
- B148 [14] The same template and variables give the same bytes on every OS.
- B457 [14] A `text` or a template may name `{{pkg.<name>}}`, the files of a
  package of the list, and `oku update` of that package writes the file again
  with the new version's path.
- B458 [14] A name of `[vars]` that starts with `pkg.` or `secret.` is an
  error.

- B224 [13] `add`, `sync`, `update` and `rollback` print one line for each
  file, secret, setting, app, font or service the change wrote, changed,
  removed or restored, and `sync` ends with the packages, files and settings
  the profile holds.
- B225 [13] `oku generations` counts the files and settings of each
  generation and lists which came, went or changed beside the packages.
  `--json` lists them, and `rollback` reports the same way.
- B226 [13] `oku list --files` shows each file entry for this machine with
  its kind, source and the list that declares it. `oku list --settings` shows
  each setting of this OS with its value and the value the key had before oku
  wrote it, and each merged key the same way. Both take `--json`.

## Settings

- B416 [15] A `[defaults]` domain with `/`, `\` or a leading `~` is an error,
  since it names a plist file and not a domain.
- B149 [15] After `sync` a key under `[defaults.<domain>]` has the value and
  the type from the list: boolean, integer, float, string, array or table.
  When something other than oku changed or deleted the value, `sync` and
  `update` write it again and name the key. They make no new generation for it.
  A value that the OS prints in another form, such as `0.10000000000000001` for
  `0.1`, has not changed.
- B651 [15] When something other than oku changed or deleted a setting,
  `sync --dry-run` and `update --dry-run` list it as a change and do not write
  it. With `--exit-code` they exit with 2.
- B168 [15] A key under `[defaults-currenthost.<domain>]` is set for this Mac
  only, the way `defaults -currentHost` does, and leaves the domain of the user
  alone. B149, B150, B651 and B652 hold for it.
- B150 [15] A key that leaves the list gets back the value it had before oku
  first wrote it, or is deleted when it had none. `rollback` does the same.
  When a setting of the generation changed outside oku, `rollback` writes it
  again. After oku wrote a setting again, it still gets back the value from
  before the first write.
- B151 [15] oku skips the settings tables of another OS without an error.
- B588 [15] oku fills the locations and the names of `[vars]` into every
  string of a setting's value, also inside an array or a table, as it does
  for a `text` entry. `{{pkg.<name>}}`, `{{secret.<name>}}` and a name that is
  not set are errors that name the setting, and `sync` changes nothing. oku
  skips a table of another OS before it fills anything in it.
- B652 [15] When a key gets another value in the list, `sync`, `update` and
  `rollback` write the new value once. They do not restore the value from
  before oku first.
- B152 [15] A `[registry]` key outside `HKCU` is an error.
- B153 [15] `[registry]` on Windows and `[dconf]` on Linux behave as B149,
  B150, B651 and B652 describe.

## Secrets

- B154 [16] A `secret` entry writes the decrypted value of `key` to the target.
  Without `key` it writes the whole decrypted file.
- B155 [16] oku decrypts an age file with no other program installed, and a
  sops file through `sops`. It tells the two apart by the file's content.
- B156 [16] A `text` or a template may use `{{secret.<name>}}` for a value that
  `[secrets]` names. A name that `[secrets]` lacks is an error.
- B157 [16] A file that holds a secret can be read by the user alone: mode
  `0600` unless `mode` is given, and on Windows an access control list with the
  current user only.
- B158 [16] The generation holds the encrypted file. No generation, ledger
  entry, output or error holds the decrypted bytes.
- B159 [16] A secret that cannot be decrypted fails before any change. The
  error names the encrypted file and the `key`.
- B160 [16] After the encrypted file changed, `sync` writes the new value.
  `rollback` writes the value of the generation it returns to.
- B161 [16] A secret whose entry leaves the list is deleted with its target.
  `self uninstall` deletes every decrypted secret.
- B162 [16] oku finds `sops` in the packages of the list before `PATH`, so the
  sync that installs sops can also decrypt.
- B163 [16] oku reads the age identities from `SOPS_AGE_KEY_FILE`, else from
  `{{config}}/sops/age/keys.txt`, on every OS and for both formats.
- B164 [16] `oku doctor` reports a list with secrets on a machine without an
  identity file, or without `sops` when a secret is a sops file.
- B165 [16] A project list with `[secrets]` or a `secret` entry is an error.

## Host requirements

- B445 [2] `oku sync` checks each `[host]` entry whose `when` matches the
  machine: a `command` on `PATH`, a `path` that exists, and the package that
  the entry names for the distribution's package manager. It installs nothing
  for them, finishes the sync, and prints each missing entry with the package
  manager's command or the entry's `install` text.
- B446 [2] A `[host]` entry with an unknown key, a value that is not a string,
  or nothing to check is an error that names the entry.
- B447 [11] `oku doctor` checks the `[host]` entries of the active generation
  and counts each missing one as a problem.
- B448 [2] An entry that names packages only for other package managers, and
  no `command` or `path`, is reported as one oku cannot check on this machine.
  `oku doctor` makes it a note, not a problem.
- B449 [5] A manifest's `[host]` entries, and those of its deps, belong to the
  package. `oku add`, `oku sync` and `oku doctor` check them like the list's
  and name the package in each missing one. `oku remove` drops them.
- B450 [5] A build that fails ends its error with each `[host]` entry of the
  package that the machine lacks.
- B451 [4] `oku manifest lint` reports a `[host]` entry oku cannot read.
- B452 [5] A missing `[host]` entry that more than three packages need names
  the first three and counts the others.
- B453 [2] With dnf, zypper and pacman, a `[host]` package counts as installed
  when an installed package provides its name.
- B609 [2] A `[host]` package is the name of a package, or of what one
  provides, such as `pkgconfig(gl)`. Any other text, such as one that starts
  with `-`, is an error that names the entry. oku does not ask the package
  manager about it. The install command that oku prints quotes a name that
  holds characters a shell reads, such as `(`.

## Uninstall

- B94 [1] `oku self uninstall` lists what it will remove, asks once, then
  removes every store path, profile, cache, trust record and the oku binary.
  `--yes` skips the question.
- B95 [8] Uninstall stops and unregisters every oku service, removes every
  exposed app, font, launcher entry and file, and restores every setting. Afterwards no file written by oku
  remains outside the project lists named in B97.
- B96 [1] Uninstall keeps the global `oku.toml` and `oku.lock` when given
  `--keep-list`, and says where they are.
- B97 [7] Uninstall never touches a project's `oku.toml` or `oku.lock`.
- B98 [8] With system-scope items or a shared root present, uninstall names
  them and prompts for elevation. Declining removes everything in user scope
  and prints what is left.
- B99 [7] Uninstall ends by printing the hook line to delete from the shell
  rc file, when `oku doctor` would have found one.
- B100 [7] A shell with a stale hook line and no oku binary starts without an
  error.
- B102 [1] When the global profile `bin` is on PATH, uninstall ends by
  printing that PATH entry for the user to remove.
- B586 [1] Uninstall lists the man pages of `oku self man` and removes them,
  and their `man1` and `man` directories when that empties them. A page of
  another program stays.
- B368 [9] On Windows, uninstall finishes while a program that oku installed
  runs. It moves the program's files into `oku-uninstalled` beside the data
  directory or the shared root, says so, and deletes them once the program
  has ended.
- B101 [9] On Windows the oku binary is gone from its path once the command has
  exited, and the renamed file a few seconds later.
- B105 [11] The one hook line in a shell's startup file is the whole shell
  setup. After it, `oku` and the programs of the global profile run by name,
  before any program of the same name elsewhere, also when `PATH` held their
  directories behind others already. Loading it twice changes nothing. The installer, `oku add` and `oku doctor`
  print that line with the file it goes into.
- B173 [5] In a build on macOS, pkg-config resolves zlib, bzip2, expat,
  libxml-2.0, sqlite3, libcurl and ncurses of the OS, with the version of the
  SDK on the machine. A dep of the same name comes first.
- B201 [1] A `sha256_url` file may be a JSON object that maps file names to
  sha256 digests, or a JSON array of objects with `name` and `sha256` fields.
  oku reads the digest of the download's file name from it, and a download
  that differs is rejected. In a text file, a line gives the digest of the
  file that one of its fields names, so a line for `kubectl-tool.tar.gz` does
  not give the digest of `tool.tar.gz`.
- B172 [5] A `build.source` archive takes `sha256`, or `sha256_url`, or
  neither. With neither, oku pins the digest of the first download in
  `oku.lock`, says so, and refuses another digest for that version until
  `oku update <name>`.
- B169 [5] A file that oku unpacks keeps the time its archive gives it, so
  `make` in a release tarball does not take a generated file for stale.
- B104 [5] A `patch` step applies a unified diff to the source, the same on
  every OS. A hunk that does not fit fails the build and names the file.
- B103 [11] With `--json`, `list`, `info`, `why`, `generations`, `search`,
  `source list`, `cache list`, `key list`, `service list`, `service status`,
  `du`, `doctor`, `verify` and `outdated` print JSON on stdout. An empty result is `[]`, and exit codes do not
  change.
- B541 [11] A command given too few or too many arguments says which, and
  prints its usage line.
- B548 [11] A command that groups others, such as `oku cache`, fails on a
  subcommand it does not have and names it, as `oku` itself does. Run alone,
  it prints its commands.
- B542 [10] `oku cache add` takes an http(s) URL or a directory that exists,
  and refuses anything else.
- B543 [11] An `oku.toml` or a manifest that does not parse fails with the
  line and column of the mistake. `list` prints that error above the packages
  the profile holds.
- B607 [11] An `oku.toml`, a manifest or a `config.toml` with two mistakes in
  one table gives the same error on every run. An artifact that names two files
  its archive does not have gives the same error on every install.
- B544 [11] Notes, the build and `[env]` approval text and its questions go to
  stderr, so stdout holds only what a command reports.

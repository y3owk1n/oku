# oku.toml and config.toml

This page lists every key of the two files you write by hand. `oku.toml` is a
[list](../how-oku-works.md#list): what a machine or a project should have.
`config.toml` holds your settings for oku itself. oku writes `oku.lock`, which
has [its own page](lock.md).

The global `oku.toml` and `config.toml` live in the config directory,
`~/.config/oku/` on macOS and Linux, see [paths](paths.md). A
[project](../how-oku-works.md#project) keeps its own `oku.toml` at its root.

## oku.toml

```toml
include = ["github:you/machines#base"]

[lock]
platforms = ["darwin-arm64", "linux-amd64-glibc"]

[runtimes]
node = "./packages/node.toml"

[packages]
ripgrep = "github:BurntSushi/ripgrep"
fd = { ref = "github:sharkdp/fd", version = "^10" }
prettier = "npm:prettier"
rectangle = { ref = "github:you/recipes#rectangle", when = { os = "darwin" } }

[vars]
email = "me@example.com"

[files]
"{{home}}/.config/nvim" = { link = "./files/nvim" }
"{{home}}/.ssh/allowed_signers" = { text = "{{email}} ssh-ed25519 AAAA\n", mode = "0600" }

[defaults."com.apple.dock"]
autohide = true
```

| Key | Type | Page section |
|---|---|---|
| `include` | array of refs or tables | [include](#include) |
| `[packages]` | table | [\[packages\]](#packages) |
| `[lock]` | table | [\[lock\]](#lock) |
| `[runtimes]` | table | [\[runtimes\]](#runtimes) |
| `[env]` | table | [\[env\]](#env) |
| `[vars]` | table | [\[vars\]](#vars) |
| `[files]` | table | [\[files\]](#files) |
| `[secrets]` | table | [\[secrets\]](#secrets) |
| `[host]` | table | [\[host\]](#host) |
| `[defaults]`, `[defaults-currenthost]`, `[registry]`, `[dconf]` | tables | [Settings tables](#settings-tables) |

oku refuses a list that has a table or key it does not know, at the top of
the file or in a package's entry. It also refuses a value of the wrong type,
such as `version = 22`. It names the line, or for a wrong type the key, and
changes nothing, so a misspelt
`[package]` cannot empty the list and `verison` cannot drop a pin. `when`,
`[lock]`, `[runtimes]`, `[env]`, `[host]`, `[files]` and `[secrets]` reject a key
they do not know too.

### Check it in your editor

Each release has a JSON Schema for `oku.toml`. An editor that reads it suggests
keys, shows what each one does, and marks a misspelt key or a wrong value as
you type. Put this comment on the first line of the file:

```toml
#:schema https://github.com/y3owk1n/oku/releases/latest/download/oku.schema.json
```

- [Taplo](https://taplo.tamasfe.dev) and [Tombi](https://tombi-toml.github.io/tombi/)
  read the comment, in the editor and on the command line. The Even Better TOML
  extension of VS Code uses Taplo.
- oku ignores the comment, and `oku add` and `oku remove` keep it.
- The schema also fits `oku.<env>.toml` and `oku.local.toml`, where oku takes
  `[env]` alone.
- oku checks more than the schema does, such as whether a file or a variable
  exists. `oku sync --dry-run` shows what it finds.
- A [manifest](manifest.md#check-it-in-your-editor) has a schema of its own.

### How oku edits the file

- `oku add` and `oku remove` edit `[packages]` as text. Your comments, the
  order of entries and every other table stay as you wrote them. A new
  package goes at the end of `[packages]`.
- A package written as its own table, `[packages.fd]`, makes `oku add fd` and
  `oku remove fd` stop and ask you to edit it by hand. `oku sync` reads it.
- `oku add` and `oku remove` carry `[files]`, `[vars]`, `[secrets]` and the
  settings tables over unchanged. Only `oku sync` and `oku update` read them
  again.
- You can edit the file by hand and run `oku sync`.
- `oku.toml` and `oku.lock` may be symlinks, such as into a dotfiles repo. oku
  writes the file a link points at, keeps its mode, and leaves the link as it
  is.

### [packages]

Each key is a package name, and it must equal the `name` in the manifest that
the [ref](refs.md) points at. A manifest oku infers takes the key as its
name. A name that contains `.` needs quotes, as in
`"node.js" = "..."`.

The value is a ref:

```toml
[packages]
ripgrep = "github:BurntSushi/ripgrep"
```

or a table:

| Key | Type | Meaning |
|---|---|---|
| `ref` | string | Required. The [ref](refs.md), without `@version`. oku refuses a ref with one, and names the `version` to write instead. |
| `version` | string | An exact version, a prefix such as `"22"`, or a range such as `"^1.4"`. See [Pin a version](refs.md#pin-a-version). `oku add <ref>@<version>` writes it. |
| `when` | table or array of tables | Installs the package only on matching machines. See [when](#when). |
| `service` | boolean | `true` runs the package's services now and at every login. `oku add --service` writes it. See [Services](../guides/services.md). |
| `asset` | string | For a repo with no manifest, the glob that picks its release asset. `oku add --asset` writes it. See [Fix a wrong pick](../guides/add-packages.md#fix-a-wrong-pick-with---asset-and---bin). |
| `bin` | array of strings | For a repo with no manifest, the programs inside the asset. `oku add --bin` writes it. |
| `from_source` | boolean | `true` builds the package from source at every version, even where a prebuilt download fits. oku also pins a build for each platform of [`[lock]`](#lock). It refuses a platform that the manifest's `[build]` leaves out, and names it. `oku add --from-source` writes it. |
| `min_release_age` | string | Replaces [`[lock]` `min_release_age`](#lock) for this package, such as `"0"` for a package you want as soon as it is released. |
| `signing_key` | string | The developer's minisign or [cosign](manifest.md#cosign-key) public key. oku checks every download against it from the first install, whether the manifest names a key or not, and refuses a manifest that names another. See [Pin a signer yourself](security.md#pin-a-signer-yourself). |
| `signer_workflow` | string | The GitHub Actions workflow that signs the releases, as `owner/repo/.github/workflows/<file>`. oku refuses a manifest that names another, or no Sigstore signature. See [Pin a signer yourself](security.md#pin-a-signer-yourself). |
| `system` | boolean | `true` puts the package's apps, fonts and services in [system scope](../how-oku-works.md#system-scope). A plain `oku sync` lists those files and skips them, and `oku sync --system` applies them. `oku add --system` writes it. See [System-wide](../guides/system-wide.md). |
| `run_as` | string | `"root"` runs the package's system services as root, or as `SYSTEM` on Windows. Without it they run as you, since their files are in your store. See [Choose who a system service runs as](../guides/system-wide.md#choose-who-a-system-service-runs-as). |

```toml
[packages]
fd = { ref = "github:sharkdp/fd", version = "10.2.0" }
postgres = { ref = "github:you/recipes#postgres", service = true, system = true }
atuin-server = { ref = "github:atuinsh/atuin", asset = "atuin-server-*" }
```

A relative file ref, such as `"./recipes/fd.toml"`, starts at the directory of
the list that holds it, not at your working directory. `oku add` writes a
file inside the list's directory this way, and any other file as its absolute
path. In a list that oku read from a repo or a URL, a relative path names a
file beside the list there, see [relative paths](refs.md#relative-paths-in-a-remote-list).

### when

`when` limits a package, a `[files]` entry or an [include](#include) to some
machines.

| Key | Values |
|---|---|
| `os` | `darwin`, `linux`, `windows` |
| `arch` | `amd64`, `arm64` |
| `libc` | `glibc`, `musl`. Linux only. oku reads which loader `/bin/sh` runs on. The musl loader means `musl` and any other means `glibc`, so a glibc system with the musl package installed is `glibc`. When `/bin/sh` is static, oku reports `musl` if `/lib/ld-musl-*.so.1` exists. |
| `host` | One machine's host name, as `hostname -s` prints it, in any case. [`OKU_HOST`](paths.md#environment-variables) sets another name. Only a list takes it, since a manifest describes every machine. |

- A missing key matches anything. Any other key is an error, and so is a
  value that is not a string.
- A value that Go knows no platform by, such as `os = "macos"`, is an error,
  and oku names the one to use. A platform oku does not run on, such as
  `freebsd`, is accepted and matches no machine of yours.
  `os = "macos"` fails and says to use `darwin`, and `arch = "x86_64"` says to
  use `amd64`.
- An array of tables matches a machine that any of them matches. An empty
  array is an error, because it matches nothing.
- A package for another host is pinned for this platform as well when
  `[lock] platforms` names it, so the shared lock holds it for that machine.

```toml
[packages]
rectangle = { ref = "github:you/recipes#rectangle", when = { os = "darwin" } }
patchelf = { ref = "github:you/recipes#patchelf", when = { os = "linux", libc = "glibc" } }
fd = { ref = "github:sharkdp/fd", when = [{ os = "darwin" }, { os = "linux" }] }
```

`oku sync` does not install a package whose `when` does not match the
machine. It pins it for the platforms of [`[lock]`](#lock) that `when` matches,
and prints `patchelf 0.18.0, pinned and not installed on darwin-arm64`.
`oku add` and `oku update` may write or narrow a `when`, see
[platform entries](lock.md#platform-entries).

### include

`include` merges other lists under this one. Each item is a ref to a list:

| Item | Reads |
|---|---|
| `./work.toml` | That file, relative to the including list. |
| `https://host/base.toml` | That URL. |
| `github:you/machines` | `oku.toml` at the root of the repo. |
| `github:you/machines#base` | `base.toml` at the root, else `lists/base.toml`. |
| `github:you/machines#dir/base.toml` | That file in the repo. |
| `git+https://host/repo` | `oku.toml` at the root of the repo. |
| `git+https://host/repo#dir/base.toml` | That file in the repo. |

Every forge of [refs](refs.md#ref-forms) works the same way. A list ref takes
no `@version`.

```toml
include = [
  "github:you/machines#base",
  "./work.toml",
]
```

An item may also be a table with `ref` and a [`when`](#when). Every package
and `[files]` entry of that list, and of the lists it includes, then takes
the `when` on top of its own:

```toml
include = [
  "github:you/machines#base",
  { ref = "./work.toml", when = { host = "work" } },
  { ref = "./home.toml", when = { host = "home" } },
]
```

Rules:

- Includes merge in order, so a later include overrides an earlier one when
  both have the same `when`, or neither has one. Your own list overrides every
  include, table by table and entry by entry.
- An included list may include others, up to 8 levels deep. A list included
  twice, or one that includes itself, is an error.
- oku never edits an included list, and `oku remove` refuses a package that
  only an include declares.
- oku uses only the `oku.lock` beside your own `oku.toml`, and ignores a lock
  beside an included list. It pins a list from a repo or a URL at a commit and
  a sha256, and does not pin a local file, see [the lock](lock.md#include-entries).
- A relative path in a list from a repo names a file of the same repo at the
  same commit. An absolute path, or one that leaves the repo, is an error.

With `when` on an include:

- oku reads and pins the list on every machine, so `oku.lock` is the same
  everywhere. On a machine the `when` leaves out, oku pins the list's packages
  and installs none of them.
- An entry whose own `when` can never hold together with the include's, such
  as `os = "darwin"` under `os = "linux"`, is left out. So is an include whose
  `when` can never hold with the one above it.
- `[vars]`, `[secrets]`, `[host]` and the settings tables of the list apply
  only on a machine the `when` matches.
- The list may not set `[runtimes]`, because a runtime changes what `oku.lock`
  pins.
- Two lists included under different `when` may both name a package. With
  the same settings, it applies on a machine that either one matches.
  Otherwise the merge is an error. A package in the list that includes both
  overrides both.
- A `[files]` entry overrides an earlier list's entry for the same target
  only when the two `when` values match after oku adds the include's `when`.

### [lock]

Says what `oku.lock` pins: the platforms besides the machine you run on, how
old a version has to be, and whether oku may trust a download on first use.

| Key | Type | Meaning |
|---|---|---|
| `platforms` | array of strings | Platform names: `darwin-amd64`, `darwin-arm64`, `linux-amd64-glibc`, `linux-amd64-musl`, `linux-arm64-glibc`, `linux-arm64-musl`, `windows-amd64`, `windows-arm64`. |
| `unknown_release_age` | string | What `add`, `update`, `sync`, `shell`, `run` and `manifest test` do with a new version whose source gives no release time: `"allow"` takes it and says so, `"warn"` asks on a terminal and refuses without one, `"refuse"` refuses it. The default is `"warn"`. A package that has a locked version keeps it when oku does not take the new one. See [Minimum release age](security.md#minimum-release-age). |
| `min_release_age` | string | How long ago a version must have come out before `add`, `update`, `sync`, `shell`, `run` and `manifest test` take it, as a whole number of hours, days or weeks: `"12h"`, `"3d"`, `"2w"`. The most is `"15250w"`, about 292 years. `"0"` takes the newest. The default is `"1d"`. See [Minimum release age](security.md#minimum-release-age). |
| `unverified` | string | What `add`, `update`, `sync`, `shell`, `run` and `manifest test` do with a download that nothing states a digest for: `"allow"` trusts it and says so, `"warn"` asks on a terminal and refuses without one, `"refuse"` refuses it. The default is `"allow"`. A package that has a locked version keeps it when oku does not trust the new one. See [Trust on first use](security.md#trust-on-first-use). |

```toml
[lock]
platforms = ["darwin-arm64", "linux-amd64-glibc", "linux-arm64-glibc"]
min_release_age = "3d"
```

Any other key is an error. Only the `[lock]` of your own `oku.toml` counts,
not one in an included list. Without it `add` and `update` pin your own
platform only. What oku writes for another platform is in
[platform entries](lock.md#platform-entries).

### [runtimes]

Names the package that provides an interpreter or a toolchain, for the
packages of registry refs.

| Key | Used by | Without it |
|---|---|---|
| `node` | `npm:` packages run through it. For an npm package with dependencies oku runs this package's `npm`, so on macOS and Linux it lists `bin/npm` beside `bin/node`. | The programs run the `node` on `PATH`, and `oku add` says so. `oku add` fails and names the key for a package that lists dependencies, and on Windows for every `npm:` package. |
| `python` | `pypi:` packages build and run with it. The package provides `python3`. | `oku add pypi:` fails and names the key. |
| `uv` | Installs `pypi:` packages. | `github:astral-sh/uv`, as a build dep. |
| `go` | Builds `go:` packages. | The `go` on `PATH`. |
| `rust` | Builds `cargo:` packages. It provides `cargo` and `rustc`. | The `cargo` on `PATH`, rustup included. |

The value is a ref, or a table:

| Key | Type | Meaning |
|---|---|---|
| `ref` | string | Required. The package's ref. |
| `version` | string | A constraint, written like the constraint of a [dep](manifest.md). oku picks the newest version it allows, when it adds a package and at `oku update`. |
| `when` | table | The platforms where a package gets the runtime, as the `when` of a dep. |

```toml
[runtimes]
node = "./packages/node.toml"
go = { ref = "./packages/go.toml", version = "1.26" }
```

- Each package that uses the runtime gets it as a runtime dep, or a build dep
  for `go`, `rust` and `uv`. A runtime dep does not appear on your `PATH`, and
  a program still finds it first on its own `PATH`.
- `oku.lock` pins the version oku picked, and copies the constraint into the
  manifest of each package that uses it. After you change a runtime, run
  `oku update <name>` for those packages.
- An included list may set `[runtimes]`, and a later list overrides an
  earlier one. A list included under a `when` may not. A relative path starts
  at the list that names it.
- `oku.lock` stores a runtime inside the list's directory relative to it, so
  the lock works in another checkout.
- [`examples/runtimes`](../../examples/runtimes) has manifests for node,
  python, go and rust.

How each registry uses its runtime is in
[npm, PyPI, Go and cargo](../guides/npm-pypi-go-cargo.md).

### [host]

Names what the machine must already have that oku does not install, such as
the Xcode command line tools or a package of the Linux distribution. oku checks
each entry and never installs, locks or rolls it back.

| Key | Checks |
|---|---|
| `command` | A program of that name is on `PATH`. |
| `path` | A file exists at that path. |
| `apt`, `dnf`, `pacman`, `apk`, `zypper` | The distribution's package manager has that package installed, with `dpkg-query`, `rpm -q --whatprovides`, `pacman -T` or `apk info -e`. With dnf, zypper and pacman a name that an installed package provides counts, such as `zlib-devel`, which `zlib-ng-compat-devel` provides on Fedora. oku picks the manager from `/etc/os-release` and uses only the key for it. |
| `install` | Nothing. The text oku prints to say how to get it. |
| `when` | Limits the entry to some machines, as for a [package](#when), so `when = { host = "work" }` checks it on that machine alone. |

```toml
[host]
xcode-clt = { path = "/Library/Developer/CommandLineTools/usr/bin/clang", install = "xcode-select --install", when = { os = "darwin" } }
docker = { command = "docker", install = "https://docs.docker.com/engine/install/" }
libgl = { apt = "libgl1", dnf = "mesa-libGL", when = { os = "linux" } }
```

- An entry needs a `command`, a `path` or a package, and must pass every check
  it gives.
- oku maps no package names between distributions. Give each one its own name.
- A package name starts with a letter, a digit, `/` or `_`. It holds no space,
  quote or `$`. `pkgconfig(gl)` and `/usr/bin/cc` are package names. oku refuses
  any other text.
- On macOS `/usr/bin/cc`, `clang` and `xcrun` exist without the command line
  tools, and running one opens an install dialog. Check a `path` inside
  `/Library/Developer/CommandLineTools` instead of a `command`.
- `oku sync` finishes without what is missing, then prints each missing entry
  with the package manager's command or your `install` text. An entry that
  names packages only for other managers says that oku cannot check it here.
- `oku doctor` checks the entries of the active generation again, and counts
  each missing one as a problem. An entry oku cannot check here is a note.
- An included list may set `[host]`, and a later list overrides an entry of
  the same name.
- A manifest may have a [`[host]`](manifest.md#host) of its own. oku checks it
  with the list's, and names the packages that need each missing entry, up to
  three and a count of the rest.

### [env]

`[env]` holds environment variables. The shell hook sets them, and so do
`oku exec` and `oku env`. The global list's apply everywhere, and a project's
apply inside the project once you [allow it](../guides/projects.md#why-you-have-to-allow-a-project).

```toml
[env]
AWS_PROFILE = "api-dev"
REGION = "${AWS_REGION:-eu-west-1}"
API_URL = "https://${REGION}.example.com"
PAGER = false
PATH = { prepend = ["scripts", "node_modules/.bin"] }
DEPLOY_TOKEN = { required = "ask ops for a token" }
```

| Value | Effect |
|---|---|
| a string | Sets the variable. |
| `false` | Unsets the variable. |
| `{ prepend = [...] }` | Puts the entries in front of a list variable such as `PATH` or `MANPATH`. A relative entry starts at the directory of the `oku.toml`. |
| `{ required = "hint" }` | Sets nothing. When the variable is unset or empty, the hook prints the hint once and `oku exec` refuses to run. |

- A string, or a `prepend` entry, may name a variable as `${NAME}`, or as
  `${NAME:-default}` for a default when `NAME` is unset or empty. `$NAME`
  without braces stays as it is, and oku runs no command.
- `${NAME}` reads another key of the same `[env]` as that key sets it, in any
  order, and fails on a cycle. A key that names itself, such as
  `GREETING = "${GREETING}!"`, reads the value from before.
- Later sources win, in this order: your shell, the `[env]` of global
  packages, the global list's `[env]`, the `[env]` of the project's packages,
  the project's `[env]`. The project's own `prepend` entries come before its
  `bin`.
- Leaving a project gives each variable back the value it had before, and
  removes the entries that `prepend` added. A list variable that was not set
  before is not set after. If you change such a variable by hand inside the
  project, leaving still restores the value from before you entered.
- The shell keeps those old values in a variable that it does not export. A
  program in the project therefore cannot read a value that `false` or a new
  value hid, such as a `GITHUB_TOKEN`. `oku exec` sees only which variables the
  hook changed, and unsets each one it does not set itself.
- A name holds letters, digits and `_`. oku refuses a list that sets `PATH`
  other than by `prepend`, or a variable that controls the shell or other
  programs: `HOME`, `SHELL`, `USER`, `IFS`, `ENV`, `BASH_ENV`,
  `PROMPT_COMMAND`, `PS1`, and any `LD_*`, `DYLD_*` or `OKU_*`.
- Only the list itself sets variables. oku refuses an included list with
  `[env]`.

#### [[env.file]]

`[[env.file]]` loads a `.env` file before the values of `[env]`:

```toml
[[env.file]]
path = ".env"

[[env.file]]
path = ".env.deploy"
optional = true
unless = ["CLAUDECODE", "CI"]
```

| Key | Type | Meaning |
|---|---|---|
| `path` | string | The file. A relative path starts at the directory of the `oku.toml`. |
| `optional` | bool | `true` lets the file be missing. Without it, a missing file prints a hint and `oku exec` refuses to run. |
| `unless` | array of names | oku skips the file while one of these variables is set and not empty. |
| `secret` | bool | `true` says the file is encrypted. oku decrypts an age file itself and a sops file with `sops`, then reads the `.env` text inside. |
| `scope` | `"shell"` or `"exec"` | `"exec"` loads the file for `oku exec` only. The shell and `oku env` never get its variables. Default `"shell"`. |

- oku loads the files in order, and a later file wins. The values of `[env]`
  win over every file and may read a file's variables as `${NAME}`.
- The file holds `NAME=value` lines. `export` in front, blank lines and `#`
  comments are fine.
- A value without quotes ends at the end of the line or at ` #`. Double quotes
  may span lines and take `\n`, `\t`, `\"`, `\\` and `\$`. Single quotes keep
  the value as it is.
- A value without quotes or in double quotes expands `${NAME}`,
  `${NAME:-default}` and `$NAME`, from the file's earlier lines and then from
  the environment.
- oku refuses a file that sets a variable a list may not set, such as `PATH`
  or `LD_PRELOAD`, and sets none of its variables.
- The hook reads the files at each prompt, so an edit applies at the next one.
  It decrypts a `secret` file of scope `"shell"` at each prompt too, which
  takes about 10 ms with an age key. A sops file encrypted to a cloud key
  service would call that service before each prompt, so give such a file
  `scope = "exec"`.
- oku finds `sops` in your global profile, then on `PATH`, and the age key
  where [the secrets guide](../guides/secrets.md#create-an-age-key) puts it.
  A file that does not decrypt prints a hint and makes `oku exec` refuse.
- In a project, `oku allow` covers each file that git tracks, and a change to
  one needs a new allow. A file that git does not track, such as a
  gitignored `.env.local`, is yours to change without one. See
  [Why you have to allow a project](../guides/projects.md#why-you-have-to-allow-a-project).

#### oku.\<env\>.toml and oku.local.toml

Two more lists beside a project's `oku.toml` set variables over it:

| File | When | Commit it |
|---|---|---|
| `oku.<env>.toml` | `OKU_ENV=<env>` is set, such as `OKU_ENV=staging` for `oku.staging.toml` | Yes |
| `oku.local.toml` | It exists | No, gitignore it |

```toml
# oku.local.toml
[env]
API_URL = "http://localhost:8080"

[[env.file]]
path = ".env.mine"
```

- Later lists win: `oku.toml`, then `oku.<env>.toml`, then
  `oku.local.toml`. A `required` variable of `oku.toml` counts as set when a
  later list sets it.
- They hold `[env]` alone. oku refuses one with `[packages]` or any other
  table, since packages belong in `oku.lock`.
- `OKU_ENV` takes letters, digits, `-` and `_`. `local` and `pkg` name no
  environment, since `oku.pkg.toml` is a manifest. When `oku.<env>.toml` does
  not exist, the hook prints a hint and `oku exec` refuses to run.
- `oku allow` covers each of them that git tracks, whatever `OKU_ENV` names,
  so a pull that changes `oku.prod.toml` needs a new allow. An untracked one,
  and the `.env` files it loads, are yours to change without one.
- They apply to a project only. The global list has none.

### [vars]

`[vars]` holds values that you name yourself, for `[files]` paths, `text`
entries, templates and the strings of [settings tables](#settings-tables).
Each one is available as `{{name}}`.

```toml
[vars]
font = "JetBrainsMono Nerd Font Propo"
email = "me@example.com"

[vars.theme]
base00 = "0c1410"
base05 = "c2d6ba"
```

- A value is a string. A table under `[vars]` gives names joined by a dot,
  such as `{{theme.base00}}`. Any other type is an error.
- A name may hold letters, digits, `_`, `-` and `.`.
- `{{ name }}` with spaces is the same as `{{name}}`.
- The locations of [`[files]`](#files), such as `{{home}}`, are variables too,
  and so is `{{secret.<name>}}` for a [secret](#secrets).
- `{{pkg.<name>}}` is the directory that holds the files of a package of the
  list, as in a `link`. oku writes a file that uses it again when the package
  changes version.
- A name of `[vars]` may not start with `pkg.` or `secret.`.
- A name that is not set stops the sync before it changes anything. The error
  gives the template and the line.
- `\{{` writes the two braces themselves.
- There are no conditionals and no loops. oku writes every other byte of a
  template as it is.
- An included list may set `[vars]`. A later include overrides an earlier one,
  and your own list overrides them all.
- Changing a variable and running `oku sync` writes every file that uses it
  again, in one generation.

See [Dotfiles](../guides/dotfiles.md) for templates in use.

### [files]

Places files in your home directory. Each key is the path to write, and it
starts with a location:

| Location | Path |
|---|---|
| `{{home}}` | Your home directory. |
| `{{config}}` | `$XDG_CONFIG_HOME`, else `~/.config`. `%APPDATA%` on Windows. |
| `{{data}}` | `$XDG_DATA_HOME`, else `~/.local/share`. `%LOCALAPPDATA%` on Windows. |
| `{{appdata}}`, `{{localappdata}}` | Windows only. An entry that uses one needs `when = { os = "windows" }`. |

Each value is a table with exactly one of `link`, `text`, `render`, `secret`
and `merge`:

| Key | Type | Meaning |
|---|---|---|
| `link` | string | The path becomes a symlink to this file or directory. A relative source starts at the directory of the list. `{{pkg.<name>}}/...` links into a package of the list, and follows it to a new version after `oku update`. |
| `text` | string | The path gets this content. oku keeps it in the generation, read-only, and the path links to it. |
| `render` | string | Like `text`, with the content from a template file beside the list. A `text` or a template may name `{{pkg.<name>}}`. See [\[vars\]](#vars). |
| `secret` | string | The path gets a value decrypted from a sops or an age file. See [\[secrets\]](#secrets). |
| `merge` | string | oku sets the keys of this JSON file in the JSON file at the path, and leaves its other keys alone. See [Merge into a JSON file](#merge-into-a-json-file). |
| `key` | string | With `secret` only. The path of one value in a sops file, with `/` between its parts, such as `ssh/id_ed25519`. Without it the whole decrypted file is the value. |
| `mode` | string | The permission of a `text`, `render` or `secret` file, such as `"0600"`, or `"0755"` for a script, up to `"0777"`. Without it the file is read-only, and a secret is `0600`. An error on `link` and `merge`. |
| `vars` | table of strings | Overrides `[vars]` for this `text`, `render` or `merge` entry, such as `vars = { font-size = "13" }`. An error on `link` and `secret`. |
| `when` | table or array | As for [packages](#when). |
| `also` | array of strings | More paths that get the same file, each starting with a location. Every other key of the entry applies to each of them. |

```toml
[files]
"{{home}}/.config/nvim" = { link = "./files/nvim" }
"{{home}}/.claude/skills/review" = { link = "./skills/review", also = ["{{home}}/.agents/skills/review"] }
"{{home}}/.config/ghostty/config" = { render = "./files/ghostty.tmpl" }
"{{home}}/.claude/skills/deslop" = { link = "{{pkg.cursor-plugins}}/skills/deslop" }
"{{home}}/.ssh/id_ed25519" = { secret = "./secrets/secrets.yaml", key = "ssh/id_ed25519" }
```

Rules:

- oku refuses a path that exists and that it did not write. It names the
  path and changes nothing. A `merge` may name a file that exists.
- A list names each path once, as a key or in an `also`. It is an error when
  two entries of one list name the same path.
- A path must stay inside its location. `"{{home}}/../../usr/local/bin/git"`
  is an error, and so is a `[vars]` value with `..` that leads out of it.
- A `{{pkg.<name>}}/...` link must stay inside that package.
- The next `oku sync` removes a path whose entry left the list. A file of
  your own that replaced oku's link stays.
- A `mode` of `"0600"` or tighter, or a `secret`, makes a directory that oku
  has to create `0700`. Other entries get `0755`. A directory that exists
  keeps its mode.
- `oku rollback` brings back the bytes of that generation.
- On Windows a linked directory is a junction, and a linked file or a `text`
  is a copy, see [Windows](../guides/windows.md).

#### Merge into a JSON file

```toml
[files]
"{{home}}/.claude/settings.json" = { merge = "./files/claude.json" }
```

- The source holds a JSON object with the keys to set. Both files may have
  comments and trailing commas.
- An object in the source adds its keys to the object of the same name. Any
  other value, such as an array, replaces the whole value in the target.
- A string in the source may name a variable, a location or
  `{{pkg.<name>}}`. `{{secret.<name>}}` is an error.
- oku keeps the comments, the order of the keys and the layout of the target.
  A new key goes to the end of its object.
- When a key changed outside oku, `oku sync` and `oku update` write the value
  of the source again and name the key.
- A key that leaves the source gets back the value it had before oku wrote it,
  and oku deletes a key that had none. `oku rollback` and `oku self uninstall`
  do the same.
- oku creates a target that does not exist.
- When oku deletes a key, an object that this leaves empty goes too, unless a
  line above it has a comment. oku removes a file that holds only `{}` after
  that.
- oku stops before it changes anything when the target is not valid JSON or has
  a name twice. It also stops when a value above a key to set is not an object.
  A key to remove does not exist in that case, so it does not stop oku.
- An empty object in the source is an error, because it sets no key.

### [secrets]

Gives a decrypted value a name, for `{{secret.<name>}}` in a `text` or a
template.

| Key | Type | Meaning |
|---|---|---|
| `file` | string | Required. A sops file (YAML, JSON, dotenv or INI) or an age file, relative to the list. |
| `key` | string | The path of one value in a sops file. An age file holds one value, so `key` with it is an error. |

```toml
[secrets]
github_token = { file = "./secrets/secrets.yaml", key = "github/token" }
```

A name that `[secrets]` lacks is an error. oku finds the age key in
`SOPS_AGE_KEY_FILE`, else `sops/age/keys.txt` in your config directory, see
[paths](paths.md#environment-variables). For the whole setup, see
[Secrets](../guides/secrets.md).

### Settings tables

Each table writes per-user settings through the mechanism of one OS. oku
skips the tables of another OS, so one list works on every machine.

| Table | OS | Writes through |
|---|---|---|
| `[defaults."<domain>"]` | macOS | `/usr/bin/defaults`. |
| `[defaults-currenthost."<domain>"]` | macOS | `defaults -currentHost`, for a setting of this one Mac in `~/Library/Preferences/ByHost/`. oku prints it as `currentHost:<domain> <key>`. |
| `[registry.'HKCU\...']` | Windows | `reg.exe`. A key outside `HKCU` is an error on every OS. |
| `[dconf."<path>"]` | Linux | The `dconf` tool. The table name is the directory of its keys, without slashes at the ends. |

```toml
[defaults."com.apple.dock"]
autohide = true
tilesize = 48
autohide-delay = 0.0

[defaults."com.apple.Safari".NSUserKeyEquivalents]
"Show Next Tab" = "^l"

[defaults-currenthost."com.apple.controlcenter"]
BatteryShowPercentage = true

[registry.'HKCU\Control Panel\Keyboard']
KeyboardDelay = "0"

[dconf."org/gnome/desktop/interface"]
color-scheme = "prefer-dark"
```

- Quote a domain that has a dot. `[defaults.com.apple.dock]` without quotes is
  a table `com` that holds a table `apple`.
- A `[defaults]` domain is a name such as `com.apple.dock`. A path, with `/`,
  `\` or a leading `~`, is an error, so a list cannot edit a plist that oku
  did not place, such as another app's launch agent.
- A string, also inside an array or a table, may name a location such as
  `{{home}}` and the names of [`[vars]`](#vars), as a `text` entry does.
  `NewWindowTargetPath = "file://{{home}}/Downloads"` works for any user.
  `{{pkg.<name>}}` and `{{secret.<name>}}` are errors, because a generation
  stores a setting's value in plain text. `\{{` writes the two braces themselves,
  and a lone `{{` is an error that names the setting.
- oku fills a value only on the OS of its table, so `{{appdata}}` in a
  `[registry]` string is no error on a Mac.
- Write a registry key in single quotes, so TOML keeps its backslashes.
- On Linux oku skips `[dconf]` when the `dconf` tool is not installed, and
  prints `[dconf] is skipped, because the dconf tool is not in /usr/bin or /bin`.

The type comes from the TOML value:

| TOML | macOS | Windows | Linux |
|---|---|---|---|
| `true`, `false` | boolean | `REG_DWORD` 1 or 0 | boolean |
| `48` | integer | `REG_DWORD`, or `REG_QWORD` above 4294967295. A negative number is an error. | `int32`, or `int64` outside its range |
| `0.5` | float. Write `0.0`, not `0`, for a float setting. | An error. | double |
| `"left"` | string | `REG_SZ` | string |
| `["a", "b"]` | array | `REG_MULTI_SZ`, of strings that are not empty | An array of one type. An empty array is an error. |
| a table | dictionary, which oku owns and writes whole | An error. Write the subkey as its own table. | An error. |

Before oku first writes a key it records the value the key had, or that it had
none. When a key leaves the list, oku writes that value back with its type,
or deletes the key again. `oku rollback` and `oku self uninstall` do the same.
When a key changed outside oku, `oku sync` and `oku update` write it again. What
happens after a write, such as the Dock restart, is in
[OS settings](../guides/os-settings.md).

### What each kind of list may hold

| Table | Global list | Included list, file or repo | Included list at a URL | Project list |
|---|---|---|---|---|
| `[packages]`, `include`, `[runtimes]`, `[host]` | yes | yes | yes | yes |
| `[env]` | yes | error | error | yes |
| `[lock]` | yes | ignored | ignored | yes |
| `[vars]`, settings tables | yes | yes | yes | error |
| `[files]`, `[secrets]` | yes | yes | error | error |

For a list from a repo, oku puts the repo's files at the pinned commit in the
store, and a `link` points there, read-only. A `link`, `render`, `secret` or
`merge` path of such a list must stay inside the repo.

## config.toml

`config.toml` sits beside the global `oku.toml`. oku commands write most of it,
and you may edit it by hand.

| Key | Type | Written by | Meaning |
|---|---|---|---|
| `[sources]` | table of strings | `oku source add`, `oku source remove` | Aliases for manifest collections, `alias = "ref"`. See [sources](refs.md#sources-and-aliases). |
| `caches` | array of strings | `oku cache add`, `oku cache remove` | Directories and http(s) URLs of [build caches](../guides/build-caches.md), in the order oku tries them. |
| `trusted_keys` | array of strings | `oku key trust`, `oku key revoke` | minisign public keys whose cache entries oku accepts. |
| `[runtimes]` | table | by hand | The same table as in [oku.toml](#runtimes). oku uses it when no list names that runtime. A relative path starts at the directory of `config.toml`, and a ref may be a source alias such as `core/node`. |
| `require_sandbox` | boolean | by hand | `true` refuses to run a package's commands on a host that cannot sandbox them. See [Refuse to build without a sandbox](sandbox.md#refuse-to-build-without-a-sandbox). |
| `[forge] hosts` | table of strings | by hand | Servers of your own and their kind, `"github"`, `"gitea"` or `"gitlab"`, such as `"git.example.com" = "gitea"`. oku sends `GH_ENTERPRISE_TOKEN`, `GITEA_TOKEN` and `GITLAB_SERVER_TOKEN` only to a host listed here. See [tokens per host](refs.md#tokens-per-host). |
| `[network] deny_private` | boolean | by hand | `true` by default. oku does not connect to a private address, such as `10.0.0.5`, `192.168.1.2` or `169.254.169.254`, unless the URL names this machine or `private` lists the host. See [Where oku connects](security.md#where-oku-connects). |
| `[network] private` | array of strings | by hand | Hosts that may resolve to a private address, such as a mirror on your network. `"*.corp.example"` takes its subdomains. The hosts of `caches` and `[forge] hosts` are on it already. |
| `[network] allow` | array of strings | by hand | The only hosts oku connects to, in the same form. Empty or unset means every host. The hosts of `caches` and `[forge] hosts` are on it already. |
| `[trust] sources` | array of strings | by hand | Sources a project may install from without asking, such as `"github:acme"`, `"github:acme/tool"`, `"example.com"` or `"npm:@scope"`. See [Trusted sources](security.md#trusted-sources). |
| `[gc] keep` | integer | by hand | How many of the newest generations of each profile `oku gc` keeps. It deletes the older ones, and never the active one. At least 1. See [`oku gc`](commands.md#oku-gc). |
| `[gc] older_than` | string | by hand | An age such as `"30d"`. `oku gc` deletes the generations older than it, and keeps the one that was active then. It takes hours (`h`), days (`d`) or weeks (`w`). With `keep` too, a generation stays when either key keeps it. |
| `store_root` | string | `oku setup --system` | The shared store root, such as `/opt/oku`. Delete the line to go back to the store in the data directory, then run `oku sync`. |

```toml
store_root = '/opt/oku'
caches = ['https://example.com/oku-cache']
trusted_keys = ['RWRICenwB0kA6NZY/uo0EqhV0q1L4PIRu5svVTC7aZKX8n3URx0QbjmF']

[sources]
core = 'github:you/recipes'

[runtimes]
node = 'core/node'

[network]
private = ['mirror.corp.example']

[gc]
older_than = '30d'
```

`signing.key`, the secret key of `oku cache push`, is a separate file beside
it.

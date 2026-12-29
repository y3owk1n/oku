# Inferred manifests

An [inferred manifest](../how-oku-works.md#inferred-manifest) is one that oku
writes itself. `oku add github:owner/repo` on a repo with no `oku.pkg.toml`
writes a manifest from the repo's newest release and installs from it.
`--verbose` prints it. To get it as a file you can edit and commit:

```
$ oku manifest init --from owner/repo
✓ wrote oku.pkg.toml
```

| Ref | Inferred `version.from` |
|---|---|
| `github:` | `github-releases` |
| `codeberg:`, `gitea:` | `gitea-releases` |
| `gitlab:` | `gitlab-releases`. Its assets are the links of the release, not the source archives GitLab adds. |
| `npm:`, `pypi:`, `go:`, `cargo:` | `npm`, `pypi`, `go`, `crates`, see [Registry packages](#registry-packages) |
| `cask:`, `scoop:` | the recipe's own rule, see [Recipes of other package managers](#recipes-of-other-package-managers) |
| `aqua:` | `github-releases` of the repo, see [Recipes of other package managers](#recipes-of-other-package-managers) |
| `winget:` | `github-releases` for a download from GitHub releases, else a fixed `value` |
| a URL of a download | a fixed `value`, see [A URL of the download](#a-url-of-the-download) |

With `@version` oku reads that version's release. It tries the tag `version`,
then `v<version>`. With any other tag prefix it reads the newest release.

In each URL, oku writes the release's tag as `{{tag}}` and its version as
`{{version}}`, so the manifest follows later releases. GitHub's URLs write the
`+` of a tag such as `v1.37.1+k3s1` as `%2B`, and oku turns that form into
`{{tag}}` too. A version that is one number, such as `2`, stays as written when
a letter comes before it, so the repo name `tool2` keeps its `2`.

The lock pins an inferred manifest like any other. `oku.lock` stores its full text,
so `oku sync` on another machine installs from the same text and does not infer
again. `oku update` infers again.

## How inference picks an asset

- oku matches asset names to platforms by the words in them. The table below
  lists the words. On macOS an asset for your arch comes before a universal one.
  `gnu` names a libc on Linux only, so `x86_64-pc-windows-gnu` is a Windows
  asset.
- On Linux oku writes the glibc build first, and the musl build second with no
  `libc` in its `match`. A glibc machine with no build of its own then uses the
  musl build. When an arch has a musl build and an archive or binary that names
  no libc, as `bun-linux-x64.zip` beside `bun-linux-x64-musl.zip`, the one that
  names none is the glibc build.
- An asset that names an arch oku has no platform for, such as `ppc64le`,
  `s390x`, `armv6` or `i586`, fits no platform. Neither does an Android build.
- oku takes tar archives in any compression it knows, zip and 7z archives,
  single binaries, compressed or not, and the installers oku
  [unpacks](manifest.md#downloads-oku-can-unpack): `.deb`, `.rpm`, `.msi`,
  `.dmg`, `.pkg` and AppImage. It skips editor extensions (`.vsix`) and hash
  files such as `.sha1`, `.shasum`, `.md5sum` and `.sha512sum`.
- An installer's format names its OS, so `Tool1.2.dmg` is a macOS asset with no
  OS word, and `tool-aarch64.AppImage` is a Linux one. A `.exe` with no OS word
  is a Windows asset, as `sops-v3.9.0.amd64.exe`. With a desktop word such as
  `gui`, `setup` or `installer` it is an app or an installer, and fits no
  platform.
- An asset that names its OS and no arch fits amd64 and arm64 on macOS, where
  such a build is universal, and amd64 elsewhere. An installer that names no
  arch fits amd64 and arm64 of its OS.
- oku can open a `.dmg` or `.pkg` on macOS and an `.msi` on Windows only, so run
  inference for those on that OS. oku does not run Windows setup programs, the
  Inno Setup and NSIS `.exe` files. A platform whose asset is one gets no
  artifact. oku cannot tell a setup program by its name, so `oku add` leaves
  out a `.exe` with no OS word that it did not open.

When several assets fit one platform, oku prefers them in this order:

1. An asset named after the repo over one of another program in the same
   release, so `atuin-x86_64-apple-darwin.tar.gz` over
   `atuin-server-x86_64-apple-darwin.tar.gz`, and `kitty-0.49.1.dmg` over
   `kitten-darwin-arm64`, in any format and for any arch.
2. A build for the arch over a universal one.
3. A command line build over a desktop app, which is an asset with `desktop`,
   `app`, `gui`, `installer`, `setup` or `.app.` in its name.
4. A plain build over a variant. A variant's name adds a word to the program,
   the version and the platform, as `baseline` does in
   `bun-linux-x64-baseline.zip`. So `cosign-linux-amd64` wins over
   `cosign-linux-pivkey-pkcs11key-amd64`.
5. On Windows, an `msvc` build over a `gnu` one, so
   `fd-v10.5.0-x86_64-pc-windows-msvc.zip` over `...-windows-gnu.zip`.
6. A tar archive over a zip, both over a single binary, that over an installer,
   and a `.dmg` over a `.pkg`.
7. The smaller asset, when the host reports sizes.
8. The shortest name.

When one platform has an asset named after the repo, a platform that has only
another program's asset gets no artifact. An installer such as a `.deb` is
named after the distro's package, so its name does not count.

When other assets fit your machine as well, in any format, `oku manifest init`
lists them on stderr and `oku add --dry-run` lists them under `also fits`. The
manifest does not name them, so its text is the same on every machine. An
`oku update` on another machine does not change it in `oku.lock`.

| For | Words it looks for in an asset name |
|---|---|
| `linux` | `linux` |
| `darwin` | `darwin`, `macos`, `macosx`, `apple`, `osx`, `mac` |
| `windows` | `windows`, `win64`, `win32`, `win` |
| `amd64` | `x86_64`, `x86-64`, `amd64`, `x64`, `64bit`, `64-bit` |
| `arm64` | `aarch64`, `arm64` |
| `386` | `i386`, `i686`, `386`, `ia32`, `32bit`, `32-bit` |
| `arm` | `armv7`, `armv7l`, `armhf`, `arm` |
| `riscv64` | `riscv64` |
| any arch, on `darwin` | `universal`, `universal2`, `all` |
| `glibc` | `gnu`, `glibc`, `gnueabi`, `gnueabihf` |
| `musl` | `musl`, `musleabi`, `musleabihf` |

## How inference reads an asset

- The version starts at the first digit of the tag, and everything before it
  becomes `strip_prefix`. `v1.2.0` gives `"v"` and `jq-1.8.1` gives `"jq-"`.
- oku downloads assets and looks inside. It opens one asset per archive ending
  and OS, so a Windows zip gets its own layout, and the tar archives of one OS
  share one.
- `oku add` opens assets for your machine and for the `[lock]` platforms only.
  Another platform gets an artifact when its asset has the ending of one oku
  opened anyway, without an app of the other OS. Otherwise oku leaves the
  platform out, as it does when it cannot read the asset. `oku manifest init`
  opens one for every platform, because a published manifest serves them all.
- The program is the executable named after the repo, else the only
  executable. A repo's name may add a suffix to its program's, as
  `skhd.zig` does. When the asset for your machine is named after the part
  before the suffix, as `skhd-arm64-macos.tar.gz`, that part names the program
  and the package. In an archive with no executable files, which is what a zip made
  on Windows is, it is the file named after the repo.
- When every archive and single binary of the release is named after one
  program, oku looks for that program before the repo's. So `mvdan/sh`, whose
  assets have names such as `shfmt_v3.10.0_linux_amd64`, runs `shfmt`, and
  `neovim/neovim` runs `bin/nvim`. The package keeps the repo's name.
- A program may be named after its asset, as `gdu_darwin_arm64` in
  `gdu_darwin_arm64.tgz` is. oku writes a `bin` table that gives it the
  package's name, `{ name = "gdu", path = "gdu_darwin_arm64" }`. Each artifact
  names the file of its own asset. oku takes the file even when the archive
  gives it no exec bit. An asset whose name holds the version gets no such
  table, because a `bin` path takes no variables.
- Libraries (`.so`, `.dylib`, `.dll`) and scripts (`.sh`, `.ps1`, `.bat`,
  `.cmd`) are not programs, even when the archive marks them executable.
- A desktop entry is an `app` of a Linux artifact only.
- An executable next to the program is a program too when its name starts
  with the program's name and a `-`, such as `age-keygen` next to `age`. In a
  Windows zip an `.exe` of such a name counts.
- Other programs next to it stay out, such as `uvx` next to `uv`. `oku add`
  names them and prints the command that adds them, such as
  `oku add github:astral-sh/uv --bin uv --bin uvx`. `oku add --dry-run` lists them
  under `also holds`, and `oku manifest init` names them on stderr.
- With `--bin`, the programs are the files it names instead.
- A single top-level directory becomes `strip = 1`.
- Files ending in `.1` become `man`. With more than 8 of them, oku keeps only
  the program's own page.
- An asset that holds a macOS app bundle, `Name.app/Contents/...`, gives
  `app = ["Name.app"]`. A program of the bundle in `Contents/MacOS`, or in a
  `bin` directory under `Contents/Resources`, becomes `bin` when its name
  starts with the package's, as `omniwmctl` of `omniwm`. The program that opens
  the app, which `CFBundleExecutable` in the bundle's `Info.plist` names, stays
  out unless it has the package's name, as `kitty` does. A command replaces a
  program of the same name beside the bundle, so the command runs the app's
  own program.
- A Linux desktop entry, `*.desktop`, becomes `app` when it runs one of the
  programs and a desktop shows it in its menu. An entry with `Terminal=true`,
  `NoDisplay=true` or `Hidden=true` does not.
- A Windows program for the GUI subsystem, which opens no console, becomes
  `app` as well as `bin`. Its PE header says which subsystem it is for.
- oku opens one asset of each OS and ending, so an artifact never names an app
  of another OS.

## How inference finds a checksum

- oku uses `<asset>.sha256` or `<asset>.sha256sum` as `sha256_url` when that
  exists. Otherwise it takes a shared file, one with `checksum`, `sha256sum` or
  `shasums256` in its name, or `sha256.txt`. It skips signatures, every
  `.shasum` file, which holds a SHA-1, and the `.sha256` or `.sha256sum` file of
  another asset.
- A release may have one such file for each OS or platform, such as
  `tool-mac-checksums.txt` or `tool-linux-arm64-checksums.txt`. oku then takes
  the one that names the asset's OS and arch. Without that, it takes one that
  names its OS or arch alone, and last a generic file such as `checksums.txt` or
  `SHA256SUMS`. It never takes a file that names another OS or arch.
- When GitHub reports a digest for the asset, oku reads the checksum file and
  skips it if it states another digest. zellij's files do that, because they
  hash the program inside the archive. oku then checks the download against
  GitHub's digest.
- With no checksum file and no digest, oku trusts the package on first use, see
  [Security](security.md).

## How inference finds signatures

A release on github.com may carry [Sigstore signatures](manifest.md#sigstore-signatures)
and [SLSA provenance](manifest.md#slsa-provenance) of its files. oku looks for them beside
the checksum file and beside the asset:

| The release holds | The manifest gets |
|---|---|
| `<file>.sigstore.json`, `<file>.bundle` or `<file>.cosign.bundle` | `sha256_url_bundle` for the checksum file, `sigstore_bundle` for the asset |
| `<file>.sig` with `<file>.pem`, `.cert` or `.crt` | `sha256_url_signature` and `sha256_url_certificate`, or `sigstore_signature` and `sigstore_certificate` |
| A `.pub` file with `cosign` in its name, and a bundle or `<file>.sig` that its key signed | `signing_key`, and `sha256_url_bundle` or `sha256_url_signature` for the checksum file, `sigstore_bundle` or `sigstore_signature` for the asset |
| GitHub artifact attestations of the asset | `attestations = true` |
| `<asset>.intoto.jsonl`, or the release's one `.intoto.jsonl` file | `provenance` |

- oku reads the certificate of the first attestation, then that of the signature
  of the checksum file, then that of your machine's asset. It keeps the
  signatures only when the certificate names a GitHub Actions run for the repo
  itself, and takes the run's workflow as `signer_workflow`. A signature from
  another repo stays out.
- With no signature by a workflow of the repo, oku looks for a cosign public
  key. The release must hold one `.pub` file with `cosign` in its name. oku
  keeps the key as a [cosign `signing_key`](manifest.md#cosign-key) only when
  the key made the bundle or `.sig` of the checksum file or of your machine's
  asset. oku leaves out a key that is in the repo's files and not in the
  release.
- oku keeps provenance only when its certificate names a builder that
  slsa-verifier trusts, run for the repo.
- When oku infers a manifest, it does not check Sigstore's log. It checks the
  signatures and the log when it installs, and `oku.lock` pins the workflow or
  the key from then on. The files of the other platforms must come from the same
  workflow, which oku checks when that platform installs.

## A release for some platforms

A release for one OS, such as a macOS app shipped as a `.dmg`, cannot pin the
other platforms in `[lock]`. `oku add` pins that OS alone and writes
`when = { os = "darwin" }` on the package's entry in `oku.toml`, see
[New machine](../guides/new-machine.md). When the release has no asset for your
machine, oku infers the manifest from the first `[lock]` platform that has one,
and `oku add` pins the package without installing it.

## When inference picks wrong

When the install from an inferred manifest fails, the error says which asset oku
chose for your machine and which other assets fit. It also gives the
`oku add --asset` command that picks one. `--verbose` adds the manifest oku
inferred.

```
$ oku add github:owner/repo --asset 'tool-*-macos.zip' --bin tool-cli
```

- `--asset` is a glob that must name exactly one asset of the release, and oku
  uses that asset for your machine.
- `--bin` is the file name of the program inside the assets.
- Both apply to an inferred manifest only. `oku add` fails when you pass them
  for a ref that has a manifest.

Limits of inference:

- The repo has no releases, or no asset for your machine or a `[lock]`
  platform. The error lists the asset names it saw. Pass one to `--asset`.
- The archive holds several executables and none is named after the repo. Pass
  the right one to `--bin`.
- It names the package after the repo, so `github:cli/cli` installs a package
  called `cli` whose program is `gh`. Commit a manifest to choose the name.
- It writes no completions, and no `lib`, `include`, `share` or `font`. Commit
  a manifest for those.

## Registry packages

`oku add npm:@scope/name` infers a manifest from the npm registry. It has
`version.from = "npm"`, the registry's download as its artifact, and one
[`bin` table](manifest.md#run-a-program-through-an-interpreter) for each program in the
package's `bin`. A package that lists dependencies gets an
[npm build](manifest.md#npm-with-package) instead. `pypi:`, `go:` and `cargo:` refs always
get a build with a [vendor step](manifest.md#vendoring) and `package`. Where the runtimes
come from is in [Registry packages](../guides/npm-pypi-go-cargo.md).

## Recipes of other package managers

`oku add cask:<token>` and `oku add scoop:<name>` read the recipe of a Homebrew
cask or a Scoop manifest and translate it into a manifest of oku's own. The
manifest downloads from the vendor, the same URLs the recipe uses, and never
from Homebrew or Scoop. After that, only `oku update` reads the recipe, and
translates it again.

| The recipe says | The manifest gets |
|---|---|
| A download for each platform. For a cask, macOS arm64 and Intel, and Linux when it has a Linux build. For Scoop, each arch. | One `[[artifact]]` per platform, with a `match` |
| A URL with the version in it, `#{version}` or `$version` | `url` with `{{version}}` |
| A cask's `app`, `binary`, `font`, `manpage`, `app_image` | `app`, `bin`, `font`, `man`, and `bin` for an AppImage |
| A cask's `.pkg` or `suite` | The apps that the package installs into Applications, or the apps in the suite. The programs the cask links, found where the package puts them. With no app and no such program, the programs under its `bin` folders, or else the one program named after the cask. oku opens the download to find them, on macOS only. |
| A cask's `artifact` that moves a folder | The folder in the download, for a `binary` inside it |
| Scoop's `bin`, `extract_dir`, `shortcuts` | `bin`, `strip`, and an [`app`](manifest.md#apps-and-fonts) entry with the shortcut's name for each shortcut |
| Scoop's `bin` with arguments | A [`bin` table](manifest.md#run-a-program-through-an-interpreter) with `run` and `args` |
| Scoop's `env_add_path` | Every program in that folder of the download, which oku opens to find them |
| Scoop's `depends` | [`[runtime] deps`](manifest.md#runtime) on `scoop:` refs, without 7zip, lessmsi, innounp and dark, which Scoop needs only to unpack |
| A cask's livecheck, or Scoop's checkver, that reads GitHub releases | `from = "github-releases"` |
| One that follows a redirect | `from = "redirect"` with a `regex`. Without a regex, the regex finds the version in the file name of the download. |
| One that matches a regex at a URL, or reads one JSON key there | `from = "page"` with a `regex` |
| A `strategy :json` or `:xml` block that reads fields of the feed, of its items in a loop, or of a property list, and returns them joined with commas, or a block of one line such as `json["releases"]&.map { \|r\| r["version"] }` or `json.dig("full", "host_version")&.join(".")` | `from = "page"` with [`json`](manifest.md#read-fields-of-a-feed), and a `regex` when the block matches one. Any other Ruby in the block leaves the version pinned. |
| One that reads a Sparkle feed for its short version | `from = "sparkle"` |
| No rule at all, and a download from GitHub releases | `from = "github-releases"` of that repo |
| A part of a cask's version, such as `#{version.csv.first}`, `#{version.major}` or `#{version.no_dots}` | The matching variable, such as `{{version_part1}}`, `{{version_major}}` or `{{version_nodots}}`. A cask's version `1.2.3,45` becomes `1.2.3+45`. |
| A livecheck that joins its regex's groups with commas, or Sparkle's version with no block | `join = "+"` |
| Scoop's `$cleanVersion`, `$majorVersion`, `$minorVersion`, `$patchVersion`, `$underscoreVersion`, `$dashVersion` | The matching variable, such as `{{version_nodots}}` or `{{version_major}}` |

`oku add cask:owner/tap/token` reads a cask of another tap, the file
`Casks/<token>.rb` of the GitHub repo `owner/homebrew-tap`. The Homebrew API
has the official casks alone, so oku reads the tap's Ruby file for the values
it declares and never runs it:

- `version`, `sha256` with `arm:` and `intel:`, `url`, `desc`, `homepage`,
  `arch arm: ..., intel: ...`, `depends_on arch:`, and the stanzas that place
  files, such as `app` and `binary`.
- `#{version}` and its parts, `#{arch}`, `#{HOMEBREW_PREFIX}` and `#{appdir}`
  in those values.
- `on_arm` and `on_intel` blocks, and local variables that hold a string, as
  in `url_arm = "..."` and then `url url_arm`.
- oku does not count a `binary` whose target is a folder of shell completions as
  a program.

oku refuses a cask that picks a value with Ruby logic, such as `if`, or that
names another `#{...}`. The table above covers the rest of the translation.

`oku add aqua:owner/repo` translates the repo's entry in the
[aqua registry](https://github.com/aquaproj/aqua-registry), which names the
release file of each platform:

| The entry says | The manifest gets |
|---|---|
| The rule for the newest releases, the first whose `version_constraint` is `"true"` or only sets a lowest version, such as `semver(">= 5.2.1")` | Its asset, format, files and checksum. oku leaves out the rules for older releases. |
| `asset` with `{{.Version}}`, `{{.SemVer}}` or `{{trimV .Version}}` | `url` with `{{tag}}` or `{{version}}`. `{{.SemVer}}` is the tag without `version_prefix`, as aqua reads it, so it keeps a `v` that follows the prefix. |
| `{{.OS}}` and `{{.Arch}}`, with `replacements` and `overrides` | One `[[artifact]]` per platform, each with its own file name |
| `supported_envs`, `rosetta2`, `windows_arm_emulation` | The platforms it covers. Rosetta 2 and Windows emulation run the Intel build on arm64. |
| `files` with a `src` | `bin`. A folder named after the version at the top becomes `strip`. On Windows a program gets `.exe`. |
| `checksum` of type `github_release` with sha256 | `sha256_url` |
| `cosign` of the checksum, with a bundle from the release, or with `--signature` and `--certificate` | `sha256_url_bundle`, or `sha256_url_signature` and `sha256_url_certificate`, and its workflow as `signer_workflow` |
| `cosign` of the file, the same way | `sigstore_bundle`, or `sigstore_signature` and `sigstore_certificate`, and its workflow as `signer_workflow` |
| `github_artifact_attestations` | `attestations = true`, and its `signer_workflow` |
| `slsa_provenance` of type `github_release`, with no other `source_uri` or `source_tag` | `provenance` |
| `version_prefix` | `strip_prefix`, with what comes between it and the version in the newest tag, so tags such as `kustomize/v5.4.1` give `strip_prefix = "kustomize/v"`. With no `version_prefix`, a tag such as `knative-v1.23.0` gives `strip_prefix = "knative-v"`. |
| `type: http` with a `url` | That `url` as the download, and the repo's releases as the version source |

`oku add winget:Publisher.Package` reads the newest version of a package of
[winget's community manifests](https://github.com/microsoft/winget-pkgs).
winget records no rule for new versions, so the manifest follows the GitHub
releases its download comes from, or pins that version with its sha256.

| The installer says | The manifest gets |
|---|---|
| `Architecture` `x64`, `arm64`, `x86` or `neutral` | One `[[artifact]]` per arch, for Windows |
| `InstallerType: portable` | The program itself, named after its first command |
| `zip` with `NestedInstallerType: portable` | `bin` from `NestedInstallerFiles`, with `PortableCommandAlias` as the name. A folder named after the version becomes `strip`. |
| `msi` or `wix` | The programs that `Commands` names, or else the one named after the package. oku opens the MSI to find them, on Windows only. |
| `exe`, `inno`, `nullsoft`, `burn`, `msix`, `appx` | Nothing. These installers run when they install, so oku refuses an arch that has only them. |

When an arch has several installers, oku takes one it can place, then one for
the user's scope, then one for English.

```toml
# Translated from the Homebrew cask obsidian.
[package]
name = "obsidian"
homepage = "https://obsidian.md/"

[version]
from = "page"
repo = "https://raw.githubusercontent.com/obsidianmd/obsidian-releases/master/desktop-releases.json"
regex = "\"latestVersion\"\\s*:\\s*\"([0-9][0-9A-Za-z._+-]*)\""

[[artifact]]
match = { os = "darwin" }
url = "https://github.com/obsidianmd/obsidian-releases/releases/download/v{{version}}/Obsidian-{{version}}.dmg"
bin = [{ name = "obsidian", path = "Obsidian.app/Contents/MacOS/obsidian-cli" }]
app = ["Obsidian.app"]

[[artifact]]
match = { os = "linux", arch = "amd64" }
url = "https://github.com/obsidianmd/obsidian-releases/releases/download/v{{version}}/Obsidian-{{version}}.AppImage"
bin = ["obsidian"]
```

- oku reads the Ruby of a cask as text and never runs it.
- An aqua template that uses a function oku has no match for, such as
  `{{title .OS}}`, fails and names it.
- oku keeps a `cosign` check that names a GitHub Actions workflow and the
  release's tag, either as `--certificate-identity` ending in
  `@refs/tags/{{.Version}}`, or as `--certificate-identity-regexp` with
  `--certificate-github-workflow-ref refs/tags/{{.Version}}`.
- A `cosign` check with `--key` becomes a [cosign `signing_key`](manifest.md#cosign-key).
  When oku translates the entry, it downloads the key from its URL at the
  newest release and writes the key into the manifest. `oku.lock` pins that
  key, so a later translation that finds another key stops until
  `--accept-key`. A check with `--insecure-ignore-tlog`, or whose key oku
  cannot read, stays out.
- A URL template counts only when it gives back the recipe's own download
  for the recipe's version, on every platform. Other parts of the URL keep
  the value they have in that download, such as `arm64` for `#{arch}`.
- When the rule's URL differs by platform, each artifact gets its own
  [`version` table](manifest.md#a-version-for-each-platform).
- The manifest pins the recipe's version, URLs and sha256 digests when no
  template gives back the download. It does so too when oku has no source for
  the rule, such as a livecheck that runs Ruby, and when a file inside the
  download is named after the version. A comment at the top says why.
  `oku update` then moves when the recipe moves.
- A manifest that follows versions has no checksum, so oku trusts the first
  download of each version and pins its digest, unless GitHub reports one.
- oku runs no script of a recipe. It leaves out a script that only sets up the
  app, such as a cask's `postflight` or Scoop's `pre_install`, `post_install`
  and `persist`. A comment at the top of the manifest names it. A program whose
  Scoop arguments name a Scoop folder runs without them, and the comment says
  so.
- oku refuses a recipe whose files an installer makes: a cask's `installer`,
  a Scoop `installer` with a `file`, `innosetup`, and a Scoop script that
  unpacks the download. A Scoop arch whose download needs such a script gets
  no artifact. oku refuses a cask with a kernel extension too.
- oku refuses programs that come from two parts of one `.pkg`, because the
  installer puts the parts in one folder and oku keeps each part apart.
- `--asset` and `--bin` do not apply.

## A URL of the download

`oku add https://host/tool-1.2.3-linux-amd64.tar.gz` installs from a URL that is
the package itself. A URL whose path ends in `.toml` is always a manifest. oku
reads any other URL as a manifest first, and takes it as the download when it
does not parse as one or is larger than 1 MiB.

- The inferred manifest has one artifact, for the OS and arch of the machine
  that ran `oku add`. `oku sync` on another kind of machine fails with "no
  artifact".
- The package name is the file name up to its version, and the version is the
  first `1.2.3` in the file name. A file name with no version takes it from a
  folder of the URL, as `.../download/v1.19.0/tool-linux-amd64` gives `1.19.0`,
  and its name ends before the first OS or arch word. With no version in the
  folders either, the version is `0`.
- The version is fixed, so `oku update` never changes it. To get a newer
  version, add that version's URL, or write a manifest that
  [follows a download URL](manifest.md#follow-a-download-url).
- oku finds the program the way it does in a release asset, and `--bin` names
  it when that fails. `--asset` does not apply.
- A URL on its own has no checksum, so oku trusts the download on first use and
  pins its digest in `oku.lock`.

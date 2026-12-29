---
name: oku-write-manifest
description: "Write, fix and test an oku.pkg.toml so that oku can install a tool: release artifacts, a build from source, checksums, completions, services. Use when publishing a tool for oku, or when oku picks the wrong file of a release."
---

# Writing an oku manifest

A manifest is one TOML file that describes one package. It lives in the tool's
repo as `oku.pkg.toml`, or in anyone's repo as `<name>.toml` or
`packages/<name>.toml`.

Keys change between releases. Read them in `reference/manifest.md` at
`https://raw.githubusercontent.com/y3owk1n/oku/<ref>/docs/`, where `<ref>` comes
from `oku --version`: `v1.2.3` for a release, the commit at the end for a nightly
build, and `main` for anything else. The page is long, so search it for the
table you need.

## Steps

1. **Check that a manifest is needed.** `oku add <ref> --dry-run` shows what oku
   finds in a repo with no manifest: the asset, its programs, and the other
   assets that fit. When only the pick is wrong and the tool is not the user's,
   `--asset '<glob>'` and `--bin <program>` on `oku add` fix it.

2. **Start from what oku infers.** Run `oku manifest init --from <owner/repo>`, or
   give it another ref such as `codeberg:owner/repo`. It writes `oku.pkg.toml`
   with an artifact for each platform of the newest release. `-o -` prints it.
   When it fails because the release has no usable asset, write a `[build]`.

3. **Edit it.** `guides/publish-a-manifest.md` builds a complete manifest step by
   step. Look into the real release for each path you write.

4. **Lint.** `oku manifest lint` must print `ok`. Fix the warnings too, or tell the
   user why one stays.

5. **Test.** `oku manifest test` installs into a throwaway store and lists the
   files a user gets. It tests this platform alone. A manifest that runs commands
   prints them and stops when there is no terminal. Read them, show the user, and
   pass `--yes` after they agree. When it fails, `--keep` leaves the store so that
   you can look at the unpacked files.

6. **Cover the other platforms.** Run lint and test in CI on each OS the tool ships
   for. `guides/ci.md` shows how to get oku there.

## What the reference does not make obvious

- **The first `[[artifact]]` that matches wins.** Put an artifact
  with `libc = "musl"` above one for any Linux.
- **`{{tag}}` is the release's tag and `{{version}}` is the version in it.** For the
  tag `v1.2.3` they are `v1.2.3` and `1.2.3`.
- **`strip = 1` drops the archive's top directory.** Every path is relative to what
  is left.
- **A `run` step has no network.** Download with a `vendor` or `fetch` step, or name
  a `source`. `network = true` marks the package impure, so use it last.
- **A `run` step that can reach Windows needs `shell = "pwsh"` or `"cmd"`.** Limit a
  `sh` step with `when`, on the step or on `[build]`.
- **`needs` names tools the user must have.** oku does not install them. Put a tool that has an oku manifest
  in `deps`, and oku installs it for the build.
- **GitHub release files need no checksum key.** oku reads their digest from
  GitHub. For other hosts write `sha256_url`, or `sha256` from
  `oku manifest hash <url>`.
- **Compare a digest you paste with one the project publishes.** `hash` trusts the
  download it gets.
- **A fixed version needs a bump for each release.** `[version] from` follows
  releases by itself. `oku manifest bump` moves a fixed one.

## Completion

Done when all three hold:

- `oku manifest lint` prints `ok`, and the user knows of each warning left.
- `oku manifest test` lists every program, man page and completion the tool ships
  on this platform, and the program runs.
- The user knows which platforms you did not test.

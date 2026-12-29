---
name: oku-setup-config
description: "Change a user's oku.toml and apply it: packages, versions, dotfiles, templates, secrets, OS settings, projects. Use when an oku user wants to set something up on a machine or in a repo, or move to oku from another tool."
---

# Changing an oku setup

Edit the list, preview the change, get the user's yes, then apply it.

## Rules

- **The user approves what runs.** Without a terminal, oku refuses to run a
  package's commands, prints them, and changes nothing. Show the user that
  text. Pass `--yes` only after they agree to it. `--yes` also trusts new
  sources and takes changes to included lists, so read the whole message.
- **`--accept-key`, `--accept-weaker-check`, `--accept-unverified` and
  `--accept-unknown-age` each skip a safety check.** Say what the check found, and
  leave the choice to the user.
- **oku writes `oku.lock`.** Change `oku.toml` and run oku.
- **Secrets stay encrypted.** Keep plain secrets out of `oku.toml` and out of
  git, and do not print a decrypted one.
- **`--system` needs administrator rights.** Tell the user which command to run.

## Steps

1. **Find the list.** The global one is `~/.config/oku/oku.toml`, or
   `%APPDATA%\oku\oku.toml` on Windows. `$XDG_CONFIG_HOME` moves it. A repo with
   its own `oku.toml` is a project, and commands inside it use that list unless
   you pass `--global`. When the list has `include`, the entry to change may be
   in one of those files. Run `git status` in the directory, so that you can tell
   your edits from the user's.

2. **Read the keys.** `oku --version` gives the version. Read the section you
   need of `reference/oku-toml.md` at
   `https://raw.githubusercontent.com/y3owk1n/oku/<ref>/docs/`, where `<ref>` is
   `v1.2.3` for a release, the commit at the end for a nightly build, and `main`
   for anything else.

3. **Make the change.**

   | Want | Do | Guide |
   |---|---|---|
   | A package | `oku add <ref> --dry-run`, then `oku add <ref>` | `guides/add-packages.md` |
   | Another version | Edit `version`, a string such as `"22"` or `"^1.4"` | `reference/refs.md` |
   | A package on some machines | `when = { os = "darwin" }`, or `arch`, `libc`, `host` | `reference/oku-toml.md` |
   | A dotfile or a template | `[files]` and `[vars]` | `guides/dotfiles.md` |
   | A secret | `[secrets]`, or a `secret` entry of `[files]` | `guides/secrets.md` |
   | An OS setting | `[defaults]`, `[registry]` or `[dconf]` | `guides/os-settings.md` |
   | A daemon or a scheduled job | `service = true` on the package | `guides/services.md` |
   | Tools and variables for a repo | An `oku.toml` in the repo, `[env]`, `oku allow` | `guides/projects.md` |
   | A move from another tool | The table for that tool | `guides/coming-from.md` |

   `oku add` edits the list and installs in one step. For anything else, edit
   the file and keep the user's comments and order.

4. **Preview.** `oku sync --dry-run --diff` checks everything and prints each
   change, with the lines that change in each file. It installs nothing. Fix an
   error it prints and run it again. For a script, `--json` gives the same data.

5. **Apply.** Show the user the preview. After their yes, run `oku sync`, or
   `oku update <name>` for a newer version within the constraint.

6. **Check.** `oku sync --dry-run --exit-code` exits with 0 when nothing is left
   to do. Then try the thing itself: run the program, or open the file.

`oku rollback` puts back the generation before. Rollback does not edit
`oku.toml`, so revert that edit too.

## What the reference does not make obvious

- **No catalogue exists.** Look up the project's own repo and use its `github:`
  ref, or `npm:`, `pypi:`, `go:`, `cargo:`, `cask:`, `scoop:`, `winget:` or
  `aqua:`. Check the owner, since a wrong one installs someone else's program.
- **A ref in the list takes no `@version`.** The version goes in `version`.
- **A path in the list starts at the list's own directory**, so
  `./files/nvim` works in every clone of the repo.
- **A `[files]` target starts with a location**, such as `{{home}}`. oku stops
  when a file is already there that it did not place. Move the user's file into
  the list's directory first, as "Move an existing file under oku" in
  `guides/dotfiles.md` shows.
- **An unknown key is an error.** oku then changes nothing.

## Completion

Done when all three hold:

- `oku sync --dry-run --exit-code` exits with 0.
- The program, file or setting works as the user asked.
- The user knows which files changed, and that `oku.toml` and `oku.lock` belong in
  the same commit.

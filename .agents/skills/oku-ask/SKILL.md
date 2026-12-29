---
name: oku-ask
description: "Answer what oku can do and which command, flag or oku.toml key does it, from the installed version's own help and docs. Use when an oku user asks how to do something with oku."
---

# Answering questions about oku

oku sets up a machine from one file, `oku.toml`, which is called the list. The
list names packages, dotfiles, secrets and OS settings. `oku.lock` pins what oku
resolved. `oku sync` makes the machine match both, and each change is a
generation that `oku rollback` can undo.

Commands and keys change between releases, so answer from the installed version.

## Where to look

1. `oku --help`, then `oku <command> --help`. On macOS and Linux `man oku` has
   the same text, with a page per command such as `man oku-add`.
2. `oku doctor`, for the state of this machine and how to fix it.
3. The docs of the installed version, at
   `https://raw.githubusercontent.com/y3owk1n/oku/<ref>/docs/<page>`. Take
   `<ref>` from `oku --version`: `v1.2.3` for a release `1.2.3`, the commit at the
   end for a nightly build, and `main` for anything else.

| Page | What it covers |
|---|---|
| `reference/commands.md` | Every command and flag, its JSON and its exit codes |
| `reference/oku-toml.md` | Every key of `oku.toml` and `config.toml` |
| `reference/refs.md` | Every way to name a package, versions, tokens |
| `reference/manifest.md` | Every key of a package manifest |
| `reference/inference.md` | How oku writes a manifest from a release or a recipe. Up to v0.19.0 this is in `reference/manifest.md`. |
| `reference/paths.md` | Where oku keeps files, and its environment variables |
| `reference/security.md` | What oku checks and when it asks |
| `how-oku-works.md` | The list, the lock, the store and generations, and a glossary |
| `guides/coming-from.md` | Homebrew, chezmoi, nix-darwin and mise in oku terms |
| `README.md` | The list of guides, one per task |

The reference pages are long. Search a page for the command or the key, and read
that section.

## What oku does

| Ask | Answer with |
|---|---|
| Install a tool | `oku add <ref>`, such as `github:owner/repo`, `npm:name` or `cask:name` |
| Find a package | No catalogue exists. Find the project's repo and use its ref |
| See what a package would do first | `oku add <ref> --dry-run` |
| Try a tool without installing it | `oku run <ref>`, or `oku shell <ref>` |
| Pin or change a version | `version` on the package's entry, then `oku sync` |
| Get newer versions | `oku outdated`, then `oku update [name]` |
| Undo a change | `oku rollback` |
| Free disk space | `oku gc --dry-run`, then `oku gc` |
| Place dotfiles, set OS settings, keep secrets | `[files]`, `[defaults]`, `[registry]`, `[dconf]` and `[secrets]`, with `oku-setup-config` |
| Give a repo its own tools | An `oku.toml` in the repo, then `oku allow` |
| Publish a tool | `oku manifest init`, with `oku-write-manifest` |

Things a user often does not know:

- **A directory with an `oku.toml` is a project.** Inside it, commands act on that
  list and print `project <dir>`. `--global` picks the user's own list.
- **`sync` keeps versions and `update` moves them.** `sync` installs what the lock
  pins. Only `update` looks for a newer release.
- **A new release waits a day.** oku takes a version once it is a day old.
  `min_release_age` changes that.
- **Rollback leaves `oku.toml` alone.** The next `sync` can move the machine
  forward again, and `rollback` prints what to edit.

## Routing

- A change to the list goes to `oku-setup-config`.
- A manifest for a tool goes to `oku-write-manifest`.
- Something that fails goes to `oku-troubleshoot`.

When that skill is not installed, follow the matching guide in the docs.

## Completion

Done when the answer names the command, flag or key, and each one appears in the
installed version's `--help` or docs. When it does nothing on the user's OS, the
answer says so.

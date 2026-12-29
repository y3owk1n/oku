---
name: oku-troubleshoot
description: "Find out why oku fails or a program does not run, and end with a fix or a bug report. Use when an oku command stops with an error, an installed program is missing or the wrong one, or a sync, build or download fails."
---

# Troubleshooting oku

Find the cause before you change anything. Get the user's yes before each
change to their setup.

## 1. Read the state

```sh
oku --version
oku doctor
```

`doctor` exits with 1 when it finds a problem, and names the fix for each. When
the user gave no error text, run the failing command again and read all of
stderr. The lines after `oku: <reason>` say what to do.

`add`, `remove`, `sync`, `update` and `rollback` revert themselves when they
fail, so the machine is as it was before the command.

## 2. Find the entry

Search the troubleshooting page for the message or the symptom:

```sh
curl -fsSL https://raw.githubusercontent.com/y3owk1n/oku/main/docs/troubleshooting.md | grep -n -i '<words>'
```

Read `main`, which has the answers added since the last release. Check a flag it names
against the installed `--help`. The table "Error messages" in
`docs/reference/commands.md` explains the common ones.

## 3. Narrow it down

| Symptom | Run | What it tells you |
|---|---|---|
| A program is not found, or is the wrong one | `oku which <program>` | The package it comes from, and what hides it on `PATH` |
| oku uses a list you did not expect | The command again, and read stderr | `project <dir>` names the project. `--global` picks the user's list |
| oku took the wrong file of a release | `oku add <ref> --dry-run` | The asset it picked, and the others that fit |
| A build fails | The command with `--verbose` | The full output of the step |
| A build works outside oku and fails in it | Nothing. Read `reference/sandbox.md` in the docs | A build has no network and cannot read the home directory |
| A package broke after a change | `oku diff`, then `oku verify` | What the last change moved, and whether a file in the store changed |
| Something is slow | The command with `OKU_TRACE=<file>` | Each request and wait, with its time, in that file |

## 4. Safety checks are not bugs

A checksum mismatch, a changed signing key, a weaker check or a malicious version
means that a download is not what oku expected. Tell the user what oku compared
and what differs. The project's release page or issues may explain it. Use an
`--accept-*` flag, or `oku update` to take the new checksum, only when the user
decides to after that.

## 5. Act on the cause

- **A setting or a version**: change it with `oku-setup-config`.
- **The tool's manifest**: fix it with `oku-write-manifest`, or report it to the
  repo that holds the manifest.
- **oku itself**: search the open and closed issues of `y3owk1n/oku` first. When
  none matches, draft a report with the version, the OS, the command, its full
  output, and the list entry involved. Remove names, tokens and private hosts.
  An issue is public, so show the user the draft and wait for their yes.

## Completion

Done when one of these holds:

- The command that failed now works, and `oku doctor` shows no problem it did not
  show before.
- The user has a link to an issue, or a drafted report.
- The cause is unknown, and the user has the list of what you ruled out.

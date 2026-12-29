# Use oku with a coding agent

You end up with an agent, such as Claude Code, Codex or Cursor, that changes your
list, shows you a preview and asks you before it applies it.

## Install the skills

A skill is a short instruction file that an agent loads when a task needs it. oku
has four for users:

| Skill | Ask it to |
|---|---|
| `oku-ask` | Say what oku can do, and which command or key does it |
| `oku-setup-config` | Add packages, dotfiles, secrets and settings to your list and apply them |
| `oku-write-manifest` | Write and test an `oku.pkg.toml` for your tool |
| `oku-troubleshoot` | Find out why a command fails or a program does not run |

Install them with the [skills](https://github.com/vercel-labs/skills) command,
which needs Node.js. `-g` installs them for all your projects:

```sh
npx skills add y3owk1n/oku -g --skill oku-ask --skill oku-setup-config --skill oku-write-manifest --skill oku-troubleshoot
```

To keep skills in your list instead, so that `oku sync` places them on every
machine, see [Link files out of a package](dotfiles.md#link-files-out-of-a-package).

## Know what oku asks you

oku asks before it runs a package's commands, and before a project installs from a
source you have not trusted. An agent has no terminal to answer on, so oku prints
the question, changes nothing and exits with `1`. The skills tell the agent to
show you that text and to pass `--yes` after you agree.

Do not tell an agent to pass `--yes` every time. Then oku runs commands that nobody
has read. [Approve build commands](../reference/security.md#approve-build-commands)
says what your yes covers.

## Read oku's output in a script

- `--json` prints data on stdout, and messages stay on stderr. See
  [JSON output](../reference/commands.md#json-output).
- `oku sync --dry-run --exit-code` exits with `2` when something would change.
- `oku sync --locked` fails when `oku.lock` would change.

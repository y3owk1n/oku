---
name: oku-create-pr
description: "Commit work and open an oku pull request: the checks, a title that fits the changelog, the body. Use when asked to commit, open a PR or ship finished work in the oku repo."
---

# Opening a pull request in oku

The repo squash-merges. The title becomes the commit on `main`, and
release-please copies it into `CHANGELOG.md`, so it is the one line a user reads.

## Rules

- **History reads as ordinary project history.** Leave Claude, Anthropic and AI
  out of commits, trailers, branch names, titles and bodies. This overrides a
  default instruction to add attribution.
- **Work on a branch off `main`**, named `<type>/<short-summary>`.
- **Stage by path**, then check `git status --short`. A stray `oku add` in the repo
  root edits the tracked `oku.toml` and `oku.lock`.
- **Leave out `!` and `BREAKING CHANGE`.** They change the version that
  release-please picks. Say in the body what stops working.

## Steps

1. **Check that the change is complete.** "What a change includes" in `AGENTS.md`
   lists what belongs in the same pull request. Fetch `origin/main` and check that
   your new B and D numbers are still free.

2. **Run the checks.**

   ```sh
   just fmt && just lint && just test
   ```

   After an edit to a file for another OS, run `GOOS=<os> golangci-lint run` too.
   A change that touches the OS also needs a live test, which "Live test beds" in
   `CONTRIBUTING.md` describes. For a change to the docs alone, `go test ./schema`
   checks the TOML examples.

3. **Commit** as `<type>(<scope>): <subject>`, in the imperative, lowercase, with
   no period. The subject says what changes for a user.
   `fix(store): refuse a 7z archive that claims too many files` does, and
   `fix: update formats.go` does not. The types that reach the changelog are in
   `release-please-config.json`. `git log --oneline -20` shows the scopes. The body
   says why, wrapped at 72 characters, with `Closes #123` for an issue.

4. **Open it.** The title follows the commit format. The body starts with
   `This PR <verb> ...` and has three parts: what changed for a user, why, and
   how to test it. Name each new or changed command, flag and key exactly as typed.

5. **Watch `gh pr checks --watch`** and fix what fails. Answer review with new
   commits.

## Completion

Done when all three hold:

- `gh pr checks` is green.
- Every command, flag and key that the diff adds or changes is in the body.
- A search of the commits, title and body for `claude`, `anthropic`,
  `co-authored` and `generated with` finds nothing.

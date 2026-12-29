---
name: oku-add-config-key
description: "Add, rename or remove a key of oku.toml, config.toml or the package manifest in the oku repo, in the parser, the JSON Schema, the docs and the behaviours. Use when a change touches a key that users write."
---

# Changing a key that users write

## 1. Decide whether it should exist

Add a key only when no single default is right for everyone. Search `prd/decisions.md` for the topic first, since the idea
may already have an answer there.

## 2. Parse it

| File | Where |
|---|---|
| `oku.toml` | `internal/list/list.go`. `Parse` decodes strictly, so a key it does not know is an error. |
| Manifest | The types in `internal/manifest/manifest.go`, and the `schema` struct in `internal/manifest/lint.go`, which `oku manifest lint` decodes into. |
| `config.toml` | `internal/source/source.go`. |

Give a wrong type and a wrong value each an error that names the key and says what
to write.

## 3. Answer these for each key

- **Included lists.** May a list from another repo set it? "What each kind of list
  may hold" in `docs/reference/oku-toml.md` has the rule for each table. A key that
  weakens a safety check belongs to the user's own list.
- **Projects.** Does it work in a project's list, or in the global list alone?
- **The lock.** Does it change what oku installs? Then `oku.lock` or the store
  path has to change with it, so that two machines still agree.
- **Rollback.** Does it change the machine? Then the generation records it, and
  `oku rollback` reverts it.
- **Old files.** Does a list or a lock from the last release still work?
- **Editing.** For a key on a package entry, does `oku add` keep it when it writes
  the entry again?

## 4. Describe it

- **JSON Schema**: `schema/oku.schema.json` or `schema/oku.pkg.schema.json`, with a
  description. `config.toml` has no schema.
- **Reference**: `docs/reference/oku-toml.md` or `docs/reference/manifest.md`, with
  the type, the default and a TOML example. The schema test reads the examples in
  the docs, so it misses a key that has none.
- **Guide**: the page in `docs/guides/` for the task that needs the key.
- **Behaviour**: a line in `prd/behaviours.md`, and a decision in
  `prd/decisions.md` when a reader could question the choice.

## 5. Test it

Test through the CLI with `newMachine`, and name the test after its behaviour.
Test that the key works and that a wrong value fails. When the key changes the
machine, test that `oku rollback` reverts it.

## Completion

Done when all three hold:

- `go test ./schema ./internal/list ./internal/manifest` and the new CLI tests
  pass.
- `git grep -n '<key>' schema docs prd` finds the key in all three.
- Each question in step 3 has an answer in the code or in the docs.

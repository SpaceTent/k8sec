# Comment keys in the edit file

## Why

`#` lines in the edit file are dropped on save, so a Secret has nowhere to keep notes about
what its keys are for. Storing a note as an ordinary key (`_S3=what these are for`) keeps it
in the Secret itself, so the next person to open it sees it.

## What

A **comment key** is any key that starts with `_` and has at least one more character.
`_X` is a note about the key `X` and/or the keys starting with `X_`.

`secretToEnv` (the editor file and the `--backup` files) lays them out like this:

- `_X` sits on the line directly above its **target**: the first key, in sorted order, that
  is exactly `X` or starts with `X_`. No blank line between the comment and its target.
  - `_S3` → above `S3_BOB` (the first of the S3 group).
  - `_DATABASE_URL` → above `DATABASE_URL`.
  - `_DATABASE` → above `DATABASE_URL`, even when it's the only `DATABASE_` key.
- A commented key that would otherwise be in the shared "ungrouped" bucket gets its own
  block instead: the keys that comment `_X` matches (and that aren't already in a prefix
  group) form a group, with blank lines around it like any other group. If an `X_` prefix
  group exists, a bare `X` key joins that group instead, so `_S3` covers `S3` and `S3_*`.
- A comment's block is never split: it is printed at the position of its first key, even
  when a key such as `SERVICEX` sorts between `SERVICE` and `SERVICE_NAME`.
- Several comments with the same target are written in sorted order (`_S3` before `_S3_BOB`).
- **Orphan comments** (no matching key, e.g. `_NOTES`) go at the very top of the file, sorted,
  followed by a blank line if anything comes after them.
- A key that is just `_` is an ordinary key.

Nothing else changes: `readEnv`, change detection, create and update treat comment keys as
plain keys.

Example:

```text
_NOTES=owned by the platform team

_DATABASE=primary db
DATABASE_URL=postgres://...

LOG_LEVEL=info
PORT=8080

_S3=bucket credentials for uploads
S3_BOB=muppet
S3_PASSWORD=blah
S3_SERVER=blah
S3_USER=Mark
```

## Non-goals

- Multi-line comments, or rendering comment keys as `#` lines.
- Hiding comment keys from pods: with `envFrom` they become env vars, and a mounted Secret
  gets a file per comment. Documented, not prevented.

## Approaches

1. **Comment keys stored in `Secret.Data`, layout in `secretToEnv` (chosen).** The user's
   idea; survives round-trips with no extra storage and no change to parsing.
2. Store comments in a Secret annotation and render them as `#` lines. Hidden from pods, but
   needs parsing `#` lines back, more API surface, and isn't what the user asked for.

## Left to the builder

- Docs: update `docs/usage.md` (The edit file), `docs/architecture.md` (The edit format) and
  the README note, including the `envFrom` caveat. Add a CHANGELOG entry.
- Tests in `main_test.go` for each rule above.

# Comment Keys Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lay out `_X` comment keys directly above the key(s) they describe in the edit file and backups.

**Architecture:** All layout lives in `secretToEnv` in `main.go`. Split keys into comment keys and ordinary keys, compute groups as today, then let comments claim ungrouped matches as their own group and emit each comment before its target. Parsing (`readEnv`) and change detection are untouched.

**Tech Stack:** Go 1.27, standard library (`slices`, `maps`, `strings`).

**Spec:** `docs/superpowers/specs/2026-12-20-key-comments-design.md`

## Global Constraints

- A comment key is a key starting with `_` with length ≥ 2. `_` alone is an ordinary key.
- `_X` matches key `k` when `k == X` or `strings.HasPrefix(k, X+"_")`.
- No change to `readEnv`, `hasChanges`, create or update.

## Review Focus

- Secrets with no comment keys must render byte-for-byte as before (existing `TestSecretToEnv` stays green unchanged).
- A Secret containing only orphan comments: no trailing/leading blank line.
- Two comments with the same target (`_S3`, `_S3_BOB`): both appear, sorted, above `S3_BOB`.
- A comment whose matches are inside an existing prefix group (`_S3_USER`): sits inline in that group, no extra blank lines.
- Comment target is a bare key plus a lone `X_` key (`_SERVICE` with `SERVICE`, `SERVICE_NAME`): both form one block.

---

### Task 1: Comment-key layout in `secretToEnv`

**Files:**
- Modify: `main.go` (`secretToEnv`)
- Test: `main_test.go`

**Interfaces:**
- Produces: `secretToEnv(secret v1.Secret) string` (signature unchanged).

- [ ] **Step 1: Write failing test `TestSecretToEnvComments`** — table test over `Data` maps with `want` strings:
  - group comment: `_S3`, `S3_USER`, `S3_PASSWORD`, `S3_SERVER`, `S3_BOB`, `PORT` → `"PORT=…\n\n_S3=…\nS3_BOB=…\nS3_PASSWORD=…\nS3_SERVER=…\nS3_USER=…\n"`
  - single key: `_DATABASE_URL`, `DATABASE_URL`, `LOG_LEVEL`, `PORT` → `"_DATABASE_URL=…\nDATABASE_URL=…\n\nLOG_LEVEL=…\nPORT=…\n"`
  - prefix of a lone key: `_DATABASE` + `DATABASE_URL` (+ `PORT`) → same shape with `_DATABASE`
  - bare + lone `X_`: `_SERVICE`, `SERVICE`, `SERVICE_NAME`, `APP`, `Z` → `"APP=…\n\n_SERVICE=…\nSERVICE=…\nSERVICE_NAME=…\n\nZ=…\n"`
  - orphan: `_NOTES`, `PORT` → `"_NOTES=…\n\nPORT=…\n"`; only orphans `_A`, `_B` → `"_A=…\n_B=…\n"`
  - inline in group: `_S3_USER`, `S3_BOB`, `S3_USER` → `"S3_BOB=…\n_S3_USER=…\nS3_USER=…\n"`
  - shared target: `_S3`, `_S3_BOB`, `S3_BOB`, `S3_USER` → `"_S3=…\n_S3_BOB=…\nS3_BOB=…\nS3_USER=…\n"`
  - lone underscore: `_`, `A` → `"A=…\n_=…\n"` (ordinary byte order)

- [ ] **Step 2: Run** `go test -run TestSecretToEnv ./...` — expect `TestSecretToEnvComments` FAIL, `TestSecretToEnv` PASS.

- [ ] **Step 3: Implement in `secretToEnv`:**
  1. Partition sorted keys into `comments` (len ≥ 2, `_` prefix) and `keys`.
  2. Prefix groups for `keys` as today (count ≥ 2).
  3. For each comment `_X` (sorted): find matches in `keys`; none → orphan. First match is the target; append comment to `before[target]`. Every match still ungrouped gets group `"_" + X` (first comment to claim it wins, keeping the broadest since comments are sorted).
  4. Emit orphans, then for each key: blank line on group change (as today, including after orphans), then `before[key]` comments, then the key.

- [ ] **Step 4: Run** `go test ./... && make vet` — all PASS.

- [ ] **Step 5: Commit** `feat: lay out _KEY comment keys above the keys they describe`

### Task 2: Docs and changelog

**Files:** `docs/usage.md` (The edit file), `docs/architecture.md` (The edit format), `README.md` (edit-file note), `CHANGELOG.md` (Unreleased).

- [ ] **Step 1:** Add a "Comments" bullet + example to usage.md, one paragraph to architecture.md, one sentence to README, a changelog line. Include the `envFrom`/mounted-file caveat in usage.md.
- [ ] **Step 2: Commit** `docs: describe _KEY comment keys`

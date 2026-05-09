# Step X.6.0 — PhaseX Cross-Cutting Hardening and Production Closure Audit

## Goal

Perform the mandatory PhaseX closure audit across runtime wiring, SQLite, fallback, docs, OpenAPI, observability, audit, rollback, and deployment consistency.

## Mandatory files to read first

Confirm the exact files read in the final response. At minimum read:

```bash
git status --short
cat go.mod
cat Makefile
sed -n '1,260p' docs/scavium_faucet_public_features.md
sed -n '1,360p' docs/scavium-faucet/index.md
sed -n '1,360p' docs/scavium-faucet/implementation-roadmap-after-phase19.md
sed -n '1,360p' docs/scavium-faucet/phasex-extensions-roadmap.md
sed -n '1,240p' docs/scavium-faucet/token-registration.md
find cmd/scavium-faucet -maxdepth 5 -type f | sort
find docs/scavium-faucet -maxdepth 4 -type f | sort
find scripts -maxdepth 3 -type f | sort
```

Then read every code, test, migration, web, docs, deployment, and script file touched by this step before editing it.


## Non-negotiable guardrails

- The ZIP/worktree is the only source of truth.
- Keep changes small, production-safe, and backward compatible.
- Do not break `POST /api/v1/claim`, `GET /api/v1/tokens`, `GET /api/v1/faucet/tokens`, or normalized error envelopes.
- Do not introduce secrets, broad refactors, heavy dependencies, or unplanned features.
- Keep admin-only surfaces protected by the documented admin auth model.
- Keep wallet proof/challenge semantics replay-safe and do not reconstruct challenge messages client-side.
- Keep SQLite and in-memory fallback behavior semantically aligned for every runtime feature.
- Keep durable mutations transactional and roll back fully when critical audit persistence fails.
- Update OpenAPI, API docs, configuration docs, roadmap/index docs, tests, and deployment notes whenever behavior changes.
- Package only changed/new files into the partial ZIP.

## Scope

- Audit all PhaseX.2 through PhaseX.5 runtime behavior together, including frontend-admin, dynamic tokens, creator registration, owner campaigns, admin APIs, wallet APIs, and public APIs.
- Verify SQLite migrations are idempotent and tolerant of partially migrated databases.
- Verify fallback behavior matches SQLite behavior for every PhaseX feature.
- Verify rollback restores flags, timestamps, metadata, status, source, ownership state, campaign state, token state, budget state, and audit-critical mutations.
- Verify durable audit failure causes complete rollback for critical mutations.
- Verify HTTP semantics: auth, invalid content-type, invalid JSON, invalid methods, concurrent duplicates, replay/retry abuse, and controlled errors.
- Verify observability: structured logs, bounded metrics labels, safe redaction, and operational diagnostics.
- Verify OpenAPI, API docs, config docs, runbook, deployment templates, public features, roadmap, and index are synchronized with runtime behavior.
- Run full tests/build/script checks where toolchain permits and document any Go 1.24 limitation explicitly.
- Fix all gaps found in this step in the same iteration unless they require a new explicit feature scope.

## Explicitly out of scope

- Do not add new product features during closure unless needed to fix incomplete PhaseX behavior.
- Do not close PhaseX globally; only close completed sub-items. PhaseX remains an always-active track.
- Do not package full project.

## Required validation

Run all applicable focused tests for changed packages, then run the baseline when possible:

```bash
gofmt -w <go-files-changed>
go test ./... -timeout 300s
go build ./cmd/scavium-faucet
bash -n scripts/*.sh
```

If Go 1.24 cannot be downloaded in the environment, do not block the task. Report the toolchain limitation, run all non-Go validations, and perform static compile/review reasoning over changed Go packages.

Also run or statically verify, as applicable:

```bash
./scripts/scavium-faucet-backup.sh --plan
./scripts/scavium-faucet-operator-smoke.sh --help
```

## Git workflow

Use a dedicated branch and include the exact commands in the final response:

```bash
git checkout main
git pull --ff-only
git checkout -b <branch>

git status --short
git add <changed-or-created-files>
git commit -m "<message>"

git checkout main
git merge <branch>
git branch -d <branch>
```

Recommended branch name: `phasex.6-hardening-closure-audit`.

Recommended commit message: `phasex.6 harden phase x runtime closure`.

## Delivery

Return a partial ZIP containing only files changed or created by this step. The final response must include:

1. Files read.
2. Short analysis.
3. Implementation summary.
4. Validation commands and results.
5. Partial ZIP link.
6. Complete Git commands.

# Step X.3.0 — PhaseX Dynamic Token Catalog in SQLite and Admin API

## Goal

Implement a durable runtime-managed token catalog while preserving config-driven native/ERC20 tokens and legacy claim behavior.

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

- Audit current token config parsing, runtime token lookup, public token catalog, claim validation, metrics labels, SQLite store, migrations, admin audit, fallback service, API docs, and OpenAPI.
- Design and implement an idempotent SQLite migration for dynamic tokens.
- Add admin APIs to create, update, disable, and list dynamic tokens.
- Define and implement deterministic precedence between config tokens and SQLite tokens.
- Keep public token discovery claim-safe and aligned across `/api/v1/tokens` and `/api/v1/faucet/tokens`.
- Ensure claims accept enabled dynamic tokens and reject disabled/unknown tokens with controlled client errors.
- Implement in-memory fallback parity for token mutation behavior.
- Persist durable audit entries for token mutations and roll back mutations if critical audit persistence fails.
- Add HTTP, SQLite, fallback, and concurrency tests for duplicates, disabled tokens, invalid metadata, and migration idempotency.
- Update docs/OpenAPI/configuration/runbook/roadmap.

## Explicitly out of scope

- Do not implement wallet creator registration or owner campaign self-service in this step.
- Do not remove support for `SCAVIUM_FAUCET_TOKENS_JSON`.
- Do not leak internal config or admin-only metadata in public token responses.

## Required validation

Run all applicable focused tests for changed packages, then run the baseline when possible:

```bash
gofmt -w <go-files-changed>
go test ./... -timeout 300s
go build ./cmd/scavium-faucet
bash -n scripts/*.sh
```

If Go 1.24 cannot be downloaded in the environment, do not block the task. Report the toolchain limitation, run all non-Go validations, and perform static compile/review reasoning over changed Go packages.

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

Recommended branch name: `phasex.3-dynamic-token-catalog`.

Recommended commit message: `phasex.3 add dynamic token catalog`.

## Delivery

Return a partial ZIP containing only files changed or created by this step. The final response must include:

1. Files read.
2. Short analysis.
3. Implementation summary.
4. Validation commands and results.
5. Partial ZIP link.
6. Complete Git commands.

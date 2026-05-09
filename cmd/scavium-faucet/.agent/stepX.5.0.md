# Step X.5.0 — PhaseX Token-Owner Campaign Self-Service from Wallet

## Goal

Allow approved token owners to manage faucet campaigns for their own tokens through wallet-authenticated APIs.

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

- Audit existing campaign/budget/allowlist/invitation enforcement, PhaseX.3 token catalog, PhaseX.4 ownership records, wallet proof, admin override behavior, SQLite transactions, fallback behavior, docs, and OpenAPI.
- Implement owner-scoped campaign create/update/disable/list APIs.
- Enforce token ownership authorization on every owner mutation.
- Keep admin overrides authoritative and auditable.
- Ensure owner budgets cannot bypass global faucet safety limits or runtime policy.
- Keep campaign budget accounting transactional with claim insertion, idempotency, and daily budget accounting.
- Implement safe owner-visible metrics/status without leaking private campaign membership.
- Add durable audit for owner actions and admin overrides.
- Add HTTP, SQLite, fallback, concurrency, authorization, budget exhaustion, rollback, invite, and allowlist tests.
- Update docs/OpenAPI/configuration/runbook/roadmap and admin/frontend guidance if relevant.

## Explicitly out of scope

- Do not allow owners to mutate tokens or campaigns they do not own.
- Do not bypass existing admin campaign APIs or budget enforcement.
- Do not reveal private allowlist/invite membership through public errors.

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

Recommended branch name: `phasex.5-owner-campaign-self-service`.

Recommended commit message: `phasex.5 add owner campaign self-service`.

## Delivery

Return a partial ZIP containing only files changed or created by this step. The final response must include:

1. Files read.
2. Short analysis.
3. Implementation summary.
4. Validation commands and results.
5. Partial ZIP link.
6. Complete Git commands.

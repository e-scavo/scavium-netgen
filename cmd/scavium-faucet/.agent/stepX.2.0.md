# Step X.2.0 — PhaseX Minimal Frontend-Admin for Existing Admin APIs

## Goal

Build the smallest production-safe admin frontend over APIs that already exist, without changing backend semantics unless required for safe serving/wiring.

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

- Inventory existing admin endpoints, auth middleware, frontend embedding, static asset serving, OpenAPI, API docs, runtime policy APIs, campaign APIs, invitation APIs, allowlist APIs, queue APIs, metrics, and audit APIs.
- Implement a private/admin UI entry point or clearly separated frontend-admin asset bundle.
- Support bearer token entry without committing or hardcoding secrets.
- Expose dashboard/runtime/campaign/invitation/allowlist/queue/audit views only for already implemented endpoints.
- Display backend HTTP status, normalized error code/reason, auth failures, unavailable endpoints, and validation failures safely.
- Add tests for admin frontend routing/serving and any changed HTTP behavior.
- Update docs/OpenAPI only for real behavior added by this step.

## Explicitly out of scope

- Do not implement dynamic token mutation; leave token management disabled or read-only unless PhaseX.3 is completed first.
- Do not implement token-owner self-service.
- Do not expose admin tokens in public bundles, logs, docs examples, or repository files.
- Do not replace deployment templates automatically.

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

Recommended branch name: `phasex.2-minimal-admin-frontend`.

Recommended commit message: `phasex.2 add minimal admin frontend`.

## Delivery

Return a partial ZIP containing only files changed or created by this step. The final response must include:

1. Files read.
2. Short analysis.
3. Implementation summary.
4. Validation commands and results.
5. Partial ZIP link.
6. Complete Git commands.

# Step X.4.0 — PhaseX Wallet Creator Token Registration API

## Goal

Add wallet-authenticated token registration/review APIs for token creators or owners without weakening Phase 30 challenge/proof behavior.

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

- Audit wallet challenge/proof implementation, origin enforcement, abuse controls, token catalog from PhaseX.3, admin audit, chain/RPC helpers, docs, and OpenAPI.
- Design the ownership proof model before coding and document accepted proof paths.
- Implement token registration submission with replay-safe wallet proof and bounded metadata validation.
- Implement pending/approved/rejected states and admin review APIs if auto-approval is not safely provable.
- Validate token metadata from chain/RPC where possible and reject unsafe client-only metadata assumptions.
- Reuse or extend rate limiting/abuse controls for registration attempts by address/IP/fingerprint.
- Ensure challenge expiry, single-use consumption, origin handling, and retry/replay rejection match Phase 30 invariants.
- Add durable audit for submission, ownership checks, approval, rejection, and failure states.
- Add HTTP, SQLite, fallback, rollback, replay, and abuse tests.
- Update docs/OpenAPI/configuration/runbook/roadmap.

## Explicitly out of scope

- Do not allow registration without wallet proof or documented admin approval.
- Do not auto-approve tokens if ownership cannot be proven safely.
- Do not reconstruct wallet challenge messages on the client.
- Do not implement owner campaign self-service before registration/ownership is durable.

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

Recommended branch name: `phasex.4-wallet-token-registration`.

Recommended commit message: `phasex.4 add wallet token registration`.

## Delivery

Return a partial ZIP containing only files changed or created by this step. The final response must include:

1. Files read.
2. Short analysis.
3. Implementation summary.
4. Validation commands and results.
5. Partial ZIP link.
6. Complete Git commands.

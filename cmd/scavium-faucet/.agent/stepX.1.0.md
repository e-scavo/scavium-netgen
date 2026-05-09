# Step X.1.0 — PhaseX Documentation/Roadmap Closure and Baseline Contract

## Goal

Verify and complete the PhaseX documentation baseline without adding runtime behavior.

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

- Read the PhaseX roadmap, docs index, post-Phase-19 roadmap, token registration guide, public features doc, API docs, and OpenAPI docs.
- Ensure PhaseX is described as an always-active extensions/corrections track independent from Phase 31+.
- Clearly distinguish implemented Phase 30 behavior from planned PhaseX work.
- Ensure the Wallet guidance remains limited to existing token discovery and token-aware claims.
- Add or fix only documentation/agent files needed to make the PhaseX baseline coherent.

## Explicitly out of scope

- Do not implement backend APIs, migrations, frontend-admin assets, token catalog mutability, or creator self-service.
- Do not claim PhaseX.2+ features are implemented.
- Do not package unchanged files.

## Required validation

Run documentation and script validations:

```bash
git status --short
bash -n scripts/*.sh
```

Also manually verify markdown links and cross-document wording for every changed doc. If Go files are changed unexpectedly, run `gofmt -w <go-files-changed>` and the relevant Go tests.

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

Recommended branch name: `phasex.1-docs-roadmap-baseline`.

Recommended commit message: `phasex.1 document extensions roadmap baseline`.

## Delivery

Return a partial ZIP containing only files changed or created by this step. The final response must include:

1. Files read.
2. Short analysis.
3. Implementation summary.
4. Validation commands and results.
5. Partial ZIP link.
6. Complete Git commands.

# Step X.7.0 — Specification and policy

## Mandatory baseline

The user-provided full ZIP is the **only** source of truth. Read `docs/scavium-faucet/phasex7-onchain-authority.md`, `docs/scavium-faucet/phasex-extensions-roadmap.md`, `docs/scavium-faucet/token-registration.md`, `docs/scavium-faucet/implementation-roadmap-after-phase19.md`, the existing PhaseX agent rules, all affected code/tests/OpenAPI/deployment assets, before editing. PhaseX is independent of Phase 31+ and production is live.

## Scope

Read the entire ZIP and all PhaseX docs; confirm baseline and define supported chain IDs, trusted RPC, security/finality policy, response contracts, feature flag default off, threat model, migration strategy. Documentation only; no runtime enablement.

## Non-negotiable

Do not mistake wallet address control for token ownership. No auto-approval on ambiguous/failed RPC verification; only trusted configured RPC, correct chain, contract, positive allowed authority. Do not break legacy/native claims, manual admin review, existing APIs or auth. All critical SQLite mutations and audit must be atomic. Maintain safe in-memory semantics. Reject duplicate/replay/concurrent abuse with controlled errors. Never overwrite production configuration.

## Completion gate

Implement code, tests (positive/negative/fault injection), runtime wiring, migrations if needed, OpenAPI, documentation, configuration and observability together as applicable. Validate `gofmt`, `go test -count=1 ./...` where possible, `bash -n` on scripts, docs links and deployment smoke when safe. If tests cannot run, explicitly report that. Audit remaining gaps and fix in same iteration; deliver **partial ZIP of new/modified files only**. Do not claim this step or PhaseX.7 complete without evidence.

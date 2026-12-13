# SCAVIUM Faucet — Agent Commands After Phase 19

## Initial inventory for every phase

```bash
git status --short
git branch --show-current
cat go.mod
cat Makefile
sed -n '1,260p' docs/scavium_faucet_public_features.md
sed -n '1,460p' docs/scavium_faucet_public_phase-roadmap-post14.md
sed -n '1,260p' docs/scavium-faucet/implementation-roadmap-after-phase19.md
find cmd/scavium-faucet -maxdepth 5 -type f | sort
find docs/scavium-faucet -maxdepth 4 -type f | sort
find scripts -maxdepth 3 -type f | sort
```

## Focused package inventory

Admin persistence:

```bash
sed -n '1,260p' cmd/scavium-faucet/internal/admin/admin.go
sed -n '1,260p' cmd/scavium-faucet/internal/httpapi/handler.go
sed -n '1,260p' cmd/scavium-faucet/internal/store/sqlite/store.go
sed -n '1,260p' cmd/scavium-faucet/internal/domain/interfaces.go
find cmd/scavium-faucet/migrations -type f | sort -V
```

Observability:

```bash
sed -n '1,260p' cmd/scavium-faucet/internal/observability/metrics.go
sed -n '1,260p' cmd/scavium-faucet/internal/observability/logger.go
sed -n '1,260p' cmd/scavium-faucet/internal/httpapi/logging.go
sed -n '1,260p' docs/scavium-faucet/runbook.md
```

Blockchain/runtime:

```bash
sed -n '1,280p' cmd/scavium-faucet/internal/chain/chain.go
sed -n '1,280p' cmd/scavium-faucet/internal/chain/sender.go
sed -n '1,280p' cmd/scavium-faucet/internal/chain/watcher.go
sed -n '1,260p' cmd/scavium-faucet/internal/config/config.go
sed -n '1,260p' cmd/scavium-faucet/internal/app/app.go
```

Deployment/scripts:

```bash
find docs/scavium-faucet/deployment -type f -maxdepth 2 -print -exec sed -n '1,220p' {} \;
find scripts -type f -maxdepth 2 -print -exec sed -n '1,220p' {} \;
```

## Standard validation

```bash
gofmt -w <go-files-changed>
go test ./...
make build -B
```

If `make build -B` fails because of an unrelated existing tool, run and report:

```bash
go test ./...
go build ./cmd/scavium-faucet
```

For long SQLite-backed tests, the expected safe timeout is:

```bash
go test ./... -timeout 300s
```

## Focused validation examples

```bash
go test ./cmd/scavium-faucet/internal/admin/... -count=1 -timeout 300s
go test ./cmd/scavium-faucet/internal/store/sqlite/... -count=1 -timeout 300s
go test ./cmd/scavium-faucet/internal/httpapi/... -count=1 -timeout 300s
go test ./cmd/scavium-faucet/internal/app/... ./cmd/scavium-faucet/internal/faucet/... -count=1 -timeout 300s
```

## Packaging partial ZIP only

From repo root, after determining changed files:

```bash
git status --short
mkdir -p /tmp/scavium-partial
# Copy changed/created files preserving paths, then:
(cd /tmp/scavium-partial && zip -r /tmp/scavium-phaseXX.Y-name.zip .)
```

Never package the full project.

## Git commands template

```bash
git checkout main
git pull --ff-only
git checkout -b phase-XX.Y-short-name

git add <changed-files>
git commit -m "phase XX.Y short description"

git checkout main
git merge phase-XX.Y-short-name
git branch -d phase-XX.Y-short-name
```

## PhaseX step sequence

PhaseX is the permanent extensions/corrections track. It is intentionally named with literal `X`, independent from Phase 31+ numbering. Execute these steps only when the corresponding PhaseX scope is requested and keep each delivery as a partial ZIP:

```bash
cat cmd/scavium-faucet/.agent/stepX.1.0.md
cat cmd/scavium-faucet/.agent/stepX.2.0.md
cat cmd/scavium-faucet/.agent/stepX.3.0.md
cat cmd/scavium-faucet/.agent/stepX.4.0.md
cat cmd/scavium-faucet/.agent/stepX.5.0.md
cat cmd/scavium-faucet/.agent/stepX.6.0.md
```

PhaseX.1 is documentation/roadmap only. PhaseX.2 through PhaseX.5 are implementation steps. PhaseX.6 is mandatory hardening/closure before declaring PhaseX runtime features production-ready.

## PhaseX.7 — on-chain ERC20 authority extension (not yet implemented)

Run steps sequentially: `stepX.7.0.md`, `stepX.7.1.md`, `stepX.7.2.md`, `stepX.7.3.md`, `stepX.7.4.md`, `stepX.7.5.md` in `cmd/scavium-faucet/.agent/`. Auto-approval stays disabled until implementation and verification.

## Impl26 6568 — focused ACK, accounting and result recovery validation

```bash
GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6568.sh
python3 scripts/impl26/verify_impl26_delivery_6568.py --check-cut-6568
```

The runner executes local synthetic fixtures and builds the Faucet and the
accounting maintenance CLI. It does not contact production RPC, submit claims,
deploy, migrate a live database or apply a historical accounting repair. Use
the cut 6568 handoff for the separate read-only plan and explicit audited apply.

## Impl26 6568.1 — durable test fixtures and independent test timeouts

```bash
GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6568.1.sh
python3 scripts/impl26/verify_impl26_delivery_6568_1.py --check-cut-6568.1
```

Use this runner after applying 6568.1. It retains all 125 original focal tests
and their subtests, adds four fixture checks, compiles each selected package
once and gives every top-level test its own timeout. Two complete passes are
the default. A timeout, failure, skip, changed selection or missing completion
record fails validation. The elapsed time for a complete pass may exceed 180s.
The immutable 6568 runner and manifests remain historical evidence; current
validation uses the 6568.1 verifier, which reconstructs the earlier cuts.

This adjustment changes testing infrastructure only. It does not repair the
live claim, deploy the service, transmit transactions or change the Wallet API.
The original accounting/HTTP operational acceptance remains in the 6568 handoff.

## Impl26 6569.5 — remaining static cleanup and reviewed negative cases

Apply the single cumulative incremental to the complete, accepted 6569.4 base.
The earlier continuity ZIP is documentation and is not an installation prerequisite.

```bash
GO_BUILD_TIMEOUT=600s GO_TEST_TIMEOUT=600s bash scripts/check-impl26-functional-6569.5.sh
python3 scripts/impl26/verify_impl26_delivery_6569_5.py --check-cut-6569.5
```

The focal inventory is fixed at 95 main tests in nine packages, run twice.
The source classifier preserves 108 intentional nil-context diagnostics. Its
default output explicitly says that external analyzer reports were not checked.

After regenerating the normal Staticcheck and gopls reports with the operator's
fixed tool versions, validate their exact current locations:

```bash
python3 scripts/impl26/verify_warnings_6569_5.py \
  --staticcheck-report logs/staticcheck-report.txt \
  --gopls-report logs/gopls-report.txt
```

Expected raw residual: 108 SA1012 in Staticcheck and 108 unique gopls diagnostics
(216 lines if each is repeated with/without the darwin suffix). Staticcheck may
still exit 1. Preserve that raw result; report classification does not rewrite it.
No new warning, missing case, suppression, tool upgrade or malformed line is
accepted automatically. No integral suite or remote operation is part of this cut.

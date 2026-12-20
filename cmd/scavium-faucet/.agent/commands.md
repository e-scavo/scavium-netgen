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


## Impl26 6569.6 — complete suite and historical test fixtures

The commands in this section supersede the earlier 300s general-suite example.
Apply the incremental to the complete accepted 6569.5 source. Run from DEV with
its configured Go toolchain and nginx on PATH; no production service is started.

```bash
TEST_TIMEOUT=1800s TEST_PACKAGE_PARALLELISM=1 \
  bash scripts/check-impl26-functional-6569.6.sh
python3 scripts/impl26/verify_impl26_delivery_6569_6.py --check-cut-6569.6
```

For just the complete suite with a compiled inventory and explicit SKIP detection:

```bash
python3 scripts/impl26/run_go_integral_6569_6.py \
  --timeout 1800s --package-parallelism 1
```

The runner prints the new output directory containing inventory.json, test.jsonl
and summary.json. It runs ./... once per package, without test filters, retries
or per-test process isolation. A missing nginx binary is an explicit incomplete
acceptance, even if ordinary go test would return zero for the skipped test.
For the ordinary command, with live terminal output and a trustworthy exit code:

```bash
set -o pipefail
go test ./... -count=1 -p=1 -v -timeout=1800s 2>&1 | tee /tmp/go-test-v-6569.6.txt
go_test_status=${PIPESTATUS[0]}
printf 'go test exit: %s\n' "$go_test_status"
```

Do not redirect Go output to the same file before tee. The -v flag controls
reporting; both forms have the same per-package timeout. make test now uses
TEST_TIMEOUT (1800s default) and TEST_PACKAGE_PARALLELISM (1 default); its
GO_TEST_TIMEOUT applies to the canonicality guard only.

Current source/report classification (fresh reports required after changes):

```bash
python3 scripts/impl26/verify_warnings_6569_6.py
python3 scripts/impl26/verify_warnings_6569_6.py \
  --staticcheck-report logs/staticcheck-report.txt \
  --gopls-report logs/gopls-report.txt
```

The source-only mode does not execute analyzers. The 108 intentional SA1012
diagnostics remain; this cut introduces no suppression or analyzer upgrade.

## Impl26 6572.1 — focal DEV, queue contention and frozen contract

Apply only on the complete operator base 6572 with 6571.1 test fixes intact.
From repository root, using the existing local Go environment:

```bash
python3 scripts/impl26/verify_impl26_delivery_6572_1.py --check-cut-6572.1
set -o pipefail
FOCUSED_PASSES=2 GO_TEST_TIMEOUT=600s GO_BUILD_TIMEOUT=600s bash scripts/check-impl26-functional-6572.1.sh 2>&1 | tee /tmp/scavium-impl26-6572.1-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado focal: %s\n' "$resultado"
```

No integral suite is required during this correction. No write to TESTNET,
no new SCPROV1 claim, deposit, activation, or restart is authorized by this
runner. The historical 6572 and 6571.1 verifiers are not direct validators of
the combined current tree. See the 6572.1 handoff for the explicit audit gap.

## Impl26 6573 — TESTNET RC functional closeout

Read `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_TESTNET_RC.md` and the current
HANDOFF / PROXIMA_TAREA / X5. Apply only over operator base 6572.1. From root:

```bash
python3 scripts/impl26/verify_impl26_delivery_6573.py --check-cut-6573
set -o pipefail
FOCUSED_PASSES=2 GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6573.sh 2>&1 | tee /tmp/scavium-impl26-6573-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado focal: %s\n' "$resultado"
```

Node.js is required only for the frontend fixture tests. No production writes,
new claims, deposits, automatic deployment or integral suite in this runner.
If PASS, normal DEV build and separately authorized Phase30 deployment;
smoke read-only. Use an isolated, approved fixture for any later state-changing
acceptance, not the economically reconciled SCPROV1 pilot.

## Impl26 6574 — RC12 consolidation and RC3 Web CORS

Apply only on the confirmed complete 6573 base. Retain prior sealed assets and
the accepted RC12 evidence. No economic replay or automatic deploy.

```bash
python3 -B scripts/impl26/verify_impl26_delivery_6574.py --check-cut-6574
set -o pipefail
FOCUSED_PASSES=2 GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6574.sh 2>&1 | tee /tmp/scavium-impl26-6574-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado focal: %s\n' "$resultado"
```

If PASS, normal DEV build; optionally prepare the staging artifact using
`bash scripts/prepare-impl26-testnet-build-6574.sh /tmp/scavium-6574-candidate`
(new destination). Use approved Phase30 plan/execute, with backup and rollback,
to deploy the new Faucet binary. Do not alter live ENV/Nginx without approval.
Then run the no-write CORS / availability check with actual approved HTTPS
Wallet origin, replacing the placeholder (22 checks):

```bash
python3 scripts/accept-impl26-rc-web-readonly-6574.py --origin 'https://ORIGEN-WALLET-REAL'
```

Follow SCAVIUM_Faucet_Impl26_RC_MATRIZ_Corte6574.md and RC_RUNBOOK_Corte6574.md
for remaining isolated fixture, platform and final release acceptance. Do not
repeat SCPROV1, do not treat prepare as release, and do not run historical
integrals on every focal cut. At RC4 use run_go_integral_6569_7.py normal and
--race with strict inventory; log status and any incomplete tests.


## Coordinación documental 6575 — entrada vigente
Leer obligatoriamente `docs/scavium_coordination_register.md` antes de seleccionar cualquier tarea. Registro revisión 1 compartido Wallet 26.5.2 / Faucet 6575; los procedimientos y restricciones de seguridad históricos se conservan. En caso de estados históricos incompatibles prevalece evidencia más reciente únicamente en el alcance acreditado; nunca convertir diferidos en PASS. IDs permanentes, etapas, dependencias, criterios de retorno y protocolo de continuidad allí definidos. No reabrir Phase 10, no repetir SCPROV1/SCTEST1, no tags/deploy/publicación/operaciones económicas por este corte. Verificar el incremental documental con `python3 -B scripts/impl26/verify_impl26_delivery_6575.py`. Antes de modificar runtime identificar ID y autorización, actualizar estado con evidencia y reconciliar contraparte antes de acta conjunta. Las tareas anteriores son historia, no nuevas órdenes de ejecución.

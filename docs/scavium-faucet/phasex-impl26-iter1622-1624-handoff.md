# PhaseX implementation 26 — internal iterations 1622–1624

Base: user-provided full `scavium-netgen-phaseX.impl26.iter1619.prompts.zip` plus unapplied differential 1620–1621. This is a cumulative differential; **do not apply yet**.

- 1622: Admin queue action dispatch now strips at most one trailing slash; malformed double/leading empty path segments remain 404, valid resource with unsupported verb remains 405 with `Allow: POST`.
- 1623: Wallet owner campaign dispatch now parses route before optional service capability checks. Invalid route is 404, valid resource with incorrect method is 405 with resource-specific Allow (`PUT` or `POST`), and capability unavailability remains 503 for valid methods. A single trailing slash remains supported.
- 1624: Additional capability-ordering regression tests; corrected fixture path to actual `/api/v1/wallet/campaigns/` route.

Validation (local Go 1.23.2, offline cached dependencies):
- `go mod download` with file:// proxy: PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS after 1622–1623.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS after 1624.
- `go test -count=1 -timeout=900s ./...`: INTERRUPTED by external execution timeout, not a PASS; partial log had passing packages including httpapi; do not infer completion.
- Full acceptance 1576, full race, real EVM/browser: NOT RUN.

No on-chain or financial operations were executed. Historical functional estimate remains 82% implemented, 18% pending (not certified). 35/46 offline individual witnesses, 11 missing, zero fully certified contracts: inherited, not recalculated.

Remaining: audit 46-contract matrix, remaining 11 individual witnesses, admin and wallet integration, reconciliation/leases/finality/reorg, complete full and race suites, offline acceptance, and real EVM/browser/testnet validation when explicitly authorized.

# SCAVIUM Faucet PhaseX impl26 — cumulative checkpoint 1620–1626

Base: user-provided complete iter1619 ZIP with prompts. Apply unapplied 1620–1624 overlay before 1625–1626. The deliverable is a **single cumulative differential against iter1619**, not a patch on top of a separately applied 1620–1624. Do not apply until instructed by the user.

## Iterations
- 1620–1624: preserve prior handoffs and changes; admin token-registration, admin campaigns/queue, owner campaign route/method/capability ordering.
- 1625: admin claim dispatch now checks recognized `retry`/`cancel` actions before HTTP verb. Unknown action, empty action and extra separators return 404 instead of misleading 405; known action retains 405 with `Allow: POST` on wrong method. Regression matrix added.
- 1626: public address status/history handlers check path structure before HTTP verb. Invalid route returns 404, recognized route with wrong verb returns 405 `Allow: GET`. Regression matrix added.

## Local verification (Go 1.23.2, offline)
- Offline `go mod download` with local file proxy: PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/chain`: PASS.
- Full `go test ./...`, full race, acceptance 1576: NOT RUN in this checkpoint.
- Real EVM, browser, testnet and funds: NOT RUN; no authorization inferred.

## Remaining and scope
Historical functional estimate: 82% implemented / 18% remaining, **not recalculated or certified**. Inventory 46 PhaseX contracts; 35 individual offline witnesses and 11 missing inherited from prior handoff, not recounted; 0 fully certified. Audit outstanding contracts, SQLite/in-memory parity, recovery/fencing, restart/reorg/finality, authority on-chain, full acceptance and real integration under explicit authorization. Do not infer closure from targeted HTTP tests.

No Go dependency/toolchain changes, commits, deployments or on-chain transactions.

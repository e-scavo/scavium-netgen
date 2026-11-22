# SCAVIUM Faucet PhaseX implementation 26 — checkpoint 1627–1628

Source: user complete 1619 ZIP with prompts, overlaid with the single cumulative 1620–1626 differential. All changes in this checkpoint are cumulative relative to complete 1619. **Do not apply yet.**

## 1627 — token administrative dispatch regression

Audited `handleAdminTokenDispatch` for path / verb / optional capability precedence. Added `token_dispatch_iter1627_test.go`, covering invalid/empty ID, extra separators, unknown actions, `405`/`Allow` for update/disable/enable-verified and `503` for valid requests when the corresponding optional service is absent. No production defect was reproduced; therefore no production code was changed in this checkpoint. An initial test compilation failure (unused import) was corrected before PASS.

## 1628 — PhaseX evidence inventory audit

Executed `scripts/verify-impl26-iter1461-contract-evidence.py` using the restored offline module cache. PASS: 35 individual offline witnesses, 11 missing, 0 fully certified. The 11 entries with no individual evidence are:

- PX1.1 roadmap defined
- PX1.2 X.1–X.7 scopes documented
- PX1.3 no runtime behavior changes
- PX2.3 no secret editing
- PX6.1 all prior phases tested
- PX6.2 HTTP semantics validated
- PX6.3 SQLite/in-memory parity
- PX7.1 trusted RPC config
- PX7.7 no EIP-1271/deployer auto-approve
- PX7.14 admin override available
- PX7.17 bounded RPC timeouts

These entries are not necessarily unimplemented features; the ledger reports missing **individual evidence**, not functional failure. Do not mark any as certified based on this inventory alone.

## Local commands and results

- `go version`: go1.23.2 linux/amd64 — PASS.
- Offline `go mod download` using the provided dependency ZIP as a local file proxy — PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi` — PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi` — PASS.
- `python3 scripts/verify-impl26-iter1461-contract-evidence.py --root . --output ...` — initial run FAIL because environment omitted GOMODCACHE; rerun with offline GOMODCACHE and GOPROXY=off PASS.
- Full global normal/race and acceptance 1576 — NOT RUN for this checkpoint.
- Real Wallet/browser/EVM/testnet — NOT RUN; require explicit authorization.

## Remaining

Historical estimate 82% implemented / 18% pending remains **unverified**. Prioritize real defect reproduction in SQLite/in-memory parity, reconciliation/fencing and finality/reorg; provide individual evidence for the 11 contracts, then full offline acceptance and authorized real integration. Preserve Go 1.23.2, no commits, deployments, funds or dependency updates.

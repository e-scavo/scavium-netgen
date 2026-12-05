# Acceptance PX5.4 restart without additional SCAV — Impl26 Corte6488.22

## Proven and unproven claims

**Operator's real result at 6488.20 (2026-12-05 UTC):** third native payout was confirmed by the watcher and persisted in SQLite. Claim `claim_e982cdf56e6c1377e70b66174e33d115`, tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, block `8980223`, amount **1 SCAV**, two earlier operator quarantines intact. Testing service was active (PID 612140, zero restarts) at the point reported, not an assertion about its later uptime.

**6488.22 new offline coverage**: real migrated temporary SQLite database seeded with *a simulated* confirmed native claim and two legitimate operator quarantines. Three consecutive close/reopen startup cycles, both disabled/enabled worker paths, canonical signed recovery callback and polling preflight, queue checks, recipient blocking and exact transaction identity preservation pass. A third *new* ambiguous unsigned `sending` reservation stops startup and polling; no existing confirmed/quarantine state is altered. The chain interface in this test never broadcasts; no real on-chain restarts, reorgs or funds are exercised. Historical worker/terminal/Besu/reorg/quarantine tests pass alongside it. This proves the offline recovery state-machine behavior for this combination, **not VPS restart acceptance or production uptime**.

## Reproducible focused regression matrix on development

```bash
scripts/check-impl26-px54-restart-6488.22.sh
```

This invokes **only selected Go tests** (`-count=2`) and isolated Python tests (14), on temporary SQLite databases and mocked chain data. No general SQLite / race / `go test ./...` is invoked. Run after applying this delta in DEV. If the user keeps Go modules offline, point `GOMODCACHE` to the local module cache.

## Read-only independent inspection of the existing confirmed payment

The 6488.21 script, retained and strengthened in 6488.22, accepts two optional exact quarantine identities. Use from the testing VPS only after copying the Python script to `/tmp` (or from DEV with appropriately secured access to a *consistent* database backup), and with the RPC URL set from the service environment. It will never send funds or mutate SQLite:

```bash
RPC="$(sed -n 's/^SCAVIUM_FAUCET_RPC_URL=//p' /etc/scavium-faucet/scavium-faucet.env | tail -n 1)"
RPC="${RPC#\"}"; RPC="${RPC%\"}"
export FAUCET_ACCEPTANCE_RPC_URL="$RPC"
unset RPC

python3 /tmp/verify-scavium-faucet-confirmed-e2e.py \
  --database /var/lib/scavium-faucet/scavium-faucet.db \
  --claim-id claim_e982cdf56e6c1377e70b66174e33d115 \
  --expected-tx-hash 0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497 \
  --expected-recipient 0xC59cb44013B6671fe4d11A4257053d944Caa5aBB \
  --expected-sender 0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4 \
  --expected-amount-wei 1000000000000000000 \
  --expected-block 8980223 --expected-chain-id 1987374788 \
  --expect-quarantines 2 --min-confirmations 12 \
  --expected-quarantine claim_2d8e9d6bf2ab8e82844cd85625349dff:0xDd8889b868eDb8f11559f408AeCF923fbf78429A \
  --expected-quarantine claim_69294b98a7c5be57ddd06eae23e2011f:0x17B7f716Ad269fA2aeCBBe0ED3fB858f892A0639 \
  --base-url https://faucet.testnet.scavium.network

unset FAUCET_ACCEPTANCE_RPC_URL
```

If the configured RPC endpoint is private HTTP, add `--allow-http-rpc`; **do not reveal an RPC URL containing credentials**. The report checks expected quarantine identity/recipient/chain/immutable decision/evidence digests as well as the existing confirmed transaction and published Besu canonical block. It is not independent finality proof and does not verify production restart behavior. This verification is optional; do not restart the Faucet or initiate another claim to run it.

## Pending closure criteria

- **PX5.2**: nominal web/CAPTCHA/worker/EVM/watch flow PASS; close remaining Web/API behavior matrix and public state parity with read-only checks, without additional payouts unless specifically authorized.
- **PX5.4**: mixed-state restart regression **offline PASS**, live E2E payment confirmed; still need planned non-rebroadcast restart/failover acceptance on testing and fault/recovery closure evidence; protect both existing quarantines.
- **PX6.1**: canonicality/Besu and simulated reorg/finality regressions PASS; still need finality-provider and failover acceptance to the milestone's formal standard. No live chain reorg requested.
- **PX1 / PX5.1 / PX5.3 / PX5.5 / transversal**: SQLite restore/migrations, TLS/proxy/roles, signer rollover/hardware, deferred suite/race and other roadmap-specific criteria remain open or subject to existing evidence audit.

**No global milestone reweighting in this corte:** global 82% / outstanding 18% are historical estimates. X.5 percentage not re-audited. Do not equate this local regression PASS with closure of PX5.4 or PX6.1.

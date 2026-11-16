# SCAVIUM Faucet — implementation 26, iterations 733–735

## Scope

The persisted-payout reconciliation path (`InspectPersistedPayout`) performed a
second canonical receipt check, but compared only hash, block, status, and
`GasUsed`. It could accept conflicting execution metadata or event logs returned
between the independent post-inspection observations.

## Iteration 733 — independent frozen evidence

After `InspectSignedAttempt` returns, obtain an additional receipt and verify its
identity, execution status, gas and basic validity against the inspection.
Deep-copy the complete receipt (including nested log slices and big integers)
before another RPC call. A provider mutating the same receipt pointer cannot
retroactively alter the reference observation.

## Iteration 734 — comprehensive second-observation comparison

On the subsequent receipt read, compare cumulative gas, transaction index,
transaction type, contract address, effective gas price, blob metadata,
post-state, bloom, and full log contents. Independently validate the later
receipt before allowing final canonical header, chain-ID, and height checks.
Any discrepancy is fail-closed and does not authorize retransmission.

## Iteration 735 — adversarial regressions and integration notes

Added positive and adversarial receipt drift tests, including reuse of a mutable
RPC receipt pointer. Updated the legacy read-count assertion because the
persisted payout now makes four receipt reads (two inside `InspectSignedAttempt`,
then two in its independent persisted-payout verification).

## Validation and limitations

- `gofmt`: PASS on modified Go files.
- Cumulative ZIP integrity, baseline diff, and preservation of prior incremental:
  verify in packaging step.
- `go test`: **NOT RUN successfully**; available Go 1.23.2 cannot satisfy
  `go.mod` requirement >= 1.24.0.
- `go test -race`, build, RPC E2E, restart/reorg acceptance: **NOT VERIFIED**.
- No claim of production readiness. PhaseX 82%, X.5 97% remain estimates.

# PhaseX implementation 26 — iteration 932

## Baseline and packaging

The last confirmed applied complete baseline is 930. This incremental includes the seven files from 931 plus the further changes of 932; it is cumulative relative to 930. Implementation number remains 26. Dependencies and go.mod are unchanged.

## Changes

- Fail closed on signed journal tx hash that is not a 32-byte hexadecimal string.
- Fail closed on signed journal sender that is not a 20-byte hexadecimal address or is the zero address.
- Apply the same checks both when authorizing a manual review and when listing historical review inventory.
- Expand mutation tests for zero/nonhex sender, nonhex hash, non-integer nonce/chain, and malformed resolution storage type.
- Retain sending state and no mutation of payout on rejected review authorization.

## Executed locally (Go 1.23.2, isolated cache, GOPROXY=off)

- go mod verify: PASS.
- go test -count=10 -run 'TestReview(925|931)' on sqlite: PASS.
- go test -race -count=1 -run 'TestReview(925|931)' on sqlite: PASS.
- go vet ./...: completed without diagnostics.
- Full go test ./...: started, but timed out before SQLite package finished; **NOT PASS**.

## Remaining

Full suite acceptance, multiprocess crash windows, ambiguous RPC and reorg/finality evidence, cross-X.1–X.7 acceptance remain open. No double-payout safety guarantee is asserted by this focused change alone.

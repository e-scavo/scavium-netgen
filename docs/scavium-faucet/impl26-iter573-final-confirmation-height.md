# PhaseX / Implementation 26 / Iterations 571-573

## 571: final tip observation
After validating the durable signed transaction, two matching receipts, the configured chain, and the canonical header, `InspectPersistedPayout` now obtains a fresh block height. A cancelled context, RPC failure, or tip below the receipt height fails closed.

## 572: confirmation regression fence
If the latest observed confirmation depth is lower than the depth calculated during the initial inspection, reconciliation rejects the observation rather than publishing a potentially stale confirmation. If the depth is unchanged or increased, the result's confirmation count and confirmed/reverted flags are derived from the final tip. No automatic replay, requeue, or nonce reuse is introduced.

## 573: regression cases
`persisted_final_height_iter573_test.go` covers unchanged and advanced tips, regression, a tip below the receipt, RPC failure, and cancellation during the final height request. These tests have been added but have not been executed successfully in the current environment because the available Go toolchain is 1.23.2 while go.mod requires 1.24+.

## Remaining release gates
Cross-process exclusive ownership of the funded sender; durable recovery across restarts; ambiguous RPC/reorg acceptance; full Go test, race, build, and EVM acceptance suites. This change is a safety fence, not a substitute for atomic RPC snapshots or distributed sender ownership.

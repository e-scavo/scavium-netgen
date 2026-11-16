# PhaseX implementation 26 — incremental 673–675: malformed RPC fail-stop

## Incremental 673: receipt integrity

The watcher now rejects a receipt with a missing, negative or unrepresentable block number, a mismatched transaction hash or an empty block hash. Previously those cases were logged and skipped, allowing the watcher to silently continue polling a structurally inconsistent RPC source. A genuinely not-found receipt still leaves the claim pending. Canonical-chain mismatches remain nonterminal, since reorgs can legitimately invalidate an observed block.

## Incremental 674: canonical evidence integrity

An RPC source without canonical header support is rejected when a receipt reaches confirmation depth. A header RPC that returns a nil header, nil block number, negative block number or unrepresentable block number without error now fails closed, on both initial and repeated reads. A well-formed header from a different canonical block continues to defer finalization, preserving reorg handling. A receipt status other than EVM success or failure is rejected after canonical rechecks rather than silently ignored.

## Incremental 675: cancellation and regression coverage

Pending and stuck iteration now propagate context cancellation rather than silently treating it as a successful cycle. The watcher rechecks context immediately after its live-ownership guard before terminal writes. New `watcher_rpc_malformed_iter675_test.go` covers malformed receipt fields, malformed first and second canonical headers, missing canonical RPC capability, invalid receipt status, late cancellation and an ordinary canonical reorg that must remain nonterminal.

No automatic rebroadcast, nonce reuse, requeue or transaction retry has been added.

## Verification and limits

`gofmt` was executed. The local Go binary is 1.23.2 while `go.mod` requires Go 1.24.0; compilation, Go tests, race tests and EVM end-to-end tests could not be run here. ZIP CRC and cumulative file contents were verified. Do not apply to production until Go 1.24+ tests and live/simulated EVM acceptance pass. Remaining P0: ambiguous broadcast/restart recovery, multi-host signer exclusivity, reorg persistence E2E and toolchain validation. PhaseX 82%, X.5 97% remain unchanged pending acceptance.

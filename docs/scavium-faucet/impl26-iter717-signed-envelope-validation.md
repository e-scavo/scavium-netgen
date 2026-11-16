# Implementation 26 — internal iterations 715–717

## Iteration 715 — cryptographic signature preflight

`InspectSignedAttempt` now recovers the transaction sender from the signed EVM envelope before performing RPC observations. A chain-protected transaction with a matching hash but an invalid signature cannot be inspected as durable evidence.

## Iteration 716 — local journal envelope consistency

`validateSignedAttemptMetadata` now validates the journal chain ID, signed-byte size, recorded transaction hash, EIP-155 protection and chain ID of the signed transaction before recovering its sender. Invalid records remain per-claim errors in `InspectJournal`, preserving the established reporting contract.

## Iteration 717 — regression and review

` signed_recovery_envelope_iter717_test.go` covers an unrecoverable signature and mismatched or oversized journal envelopes. `gofmt` and ZIP integrity checks are performed. Go test/build/race cannot run here: installed Go 1.23.2 is below the module's Go 1.24 minimum, and toolchain download is unavailable due to DNS/network restrictions.

No retransmission, nonce reuse, or journal mutation is added. This block does not certify restart/reorg E2E acceptance or distributed signer exclusivity.

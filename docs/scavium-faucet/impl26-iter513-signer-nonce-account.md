# Implementation 26 — incremental 513: signer/nonce account boundary

## Iteration 511 — account identity

`EthSender.Send` now checks that the configured signer has a nonzero account and that the nonce manager still tracks that same account. This check happens before any RPC or nonce reservation. A signer whose account identity changes after construction must not consume a nonce associated with a different account.

## Iteration 512 — RPC balance sanity

Reject balances outside the EVM `uint256` domain before reserving a nonce. A malformed RPC balance is not evidence that the faucet has sufficient spendable funds.

## Iteration 513 — regression and cumulative packaging

Regression tests cover changed signer identity, oversized RPC balance, and stable signer-to-nonce-manager binding. No change to automatic retry, uncertain-broadcast handling, nonce release or reconciliation policy.

## Validation and limitations

Formatting and ZIP integrity are checked. Go tests, race tests and integration remain **unverified** in this environment (Go 1.23.2; project requires Go >= 1.24). Do not apply to production until compilation and end-to-end validation succeed.

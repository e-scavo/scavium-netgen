# PhaseX / Implementation 26 / Iterations 745-747

## Problem

`InspectSignedAttempt` validated the configured chain ID before reading the
receipt, but a provider or RPC load balancer could switch to a different chain
while returning canonical headers and confirmation heights. Even an internally
consistent receipt/header pair is not proof that the endpoint still serves the
configured network. Pending receipt observations without canonical-header
support had the same exposure during the height read.

## Changes

- **745**: validate chain ID again after the second canonical receipt/header
  and chain-head observation, before reporting finality.
- **746**: validate chain ID after the height read when the client lacks the
  optional canonical-header interface. Such clients remain unable to certify
  finality, regardless of network stability.
- **747**: adversarial and positive tests for network drift and stable network
  identity. No retry, nonce reuse, journal mutation or rebroadcast is added.

## Acceptance limitations

These are conservative RPC-observation guards, not atomic blockchain snapshots.
A malicious endpoint may lie consistently, and a network could theoretically
change and change back between observations. Real RPC, restart, reorg and
SQLite integration testing is still required. The packaging environment has
Go 1.23.2 whereas go.mod requires Go >= 1.24; Go tests and race checks remain
unexecuted here.

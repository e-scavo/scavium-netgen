# Implementation 26 — internal iterations 520–522: stable sender identity

Base: complete repository iteration 421 plus cumulative partial patch 519. No implementation renumbering.

## 520 — single sender identity snapshot

The sender previously checked `signer.Address()` before obtaining `sendMu`, then read the address again for balance, recovered-signature validation, durable journal metadata, and the returned transaction. An external Signer implementation may change its reported address during `Sign` (or concurrently). The same send must never mix those identities.

`EthSender.Send` now takes `sendMu` before reading the account and uses one captured address for the nonce-manager binding check, balance lookup, recovered signature comparison, journal metadata, and returned `Transaction.From`. The mutex protects concurrent `Send` calls, not arbitrary external signer mutation; the snapshot makes the send internally consistent and verifies the actual recovered signing identity.

## 521 — signer identity change regression

Added a signer fixture that changes `Address()` while signing. The first valid transaction remains attributed to the originally verified account; the next send fails before broadcast because the signer no longer matches the nonce-manager account.

## 522 — normal payout regression and cumulative verification

Added a normal-case assertion for the source account, destination, and transferred value. The cumulative ZIP is verified against iteration 421 and the prior 519 patch. Go test execution remains unverified in this environment because local Go is 1.23.2 while go.mod requires 1.24+.

## Remaining

Run `go test -count=1 ./... -timeout 300s`, `go test -race -count=1 ./... -timeout 300s`, production-mode restart/reconciliation tests and EVM integration with Go 1.24+. Review persistent nonce recovery, distributed single-emitter guarantees, and the other PhaseX workstreams. Do not deploy untested payment changes.

# Impl26 Iter2013–2014 — Signed Ack hash case compatibility

Subsystem: PhaseX SQLite persistence / signed transaction journal / acknowledgement (`Ack`).

## Defect and fix

`Ack` validated the journal's 32-byte hash using case-insensitive comparison, but the signed-payload verifier introduced in Iter2009 used case-sensitive string equality against the canonical Go-Ethereum `Hash.Hex()` output. A lower-case, otherwise valid journal was therefore rejected. Iter2013 changes the payload verifier to use `strings.EqualFold` on the full hash, retaining the checks on signed payload decoding, hash identity, nonce, protected chain ID and recovered sender.

## Adversarial evidence

- Iter2013: lower-case valid journal hash successfully acknowledges the correctly signed payload.
- Iter2014: with a lower-case journal hash, replacement signed bytes from a different valid transaction are rejected without changing `sending`; restoring the original bytes permits acknowledgement.
- Focused `go test -count=1` and `go test -race -count=1` for Iter2004–2008 and Iter2010–2014: PASS in offline Go 1.23.2 environment.

## Limits / next work

No claim of full SQLite suite, full Go/race suite, on-chain Wallet validation or formal X.1–X.7 E2E certification. Continue with signed-journal recovery/fencing and complete broad suites before recommending application. Historical estimate remains 82% complete / 18% pending, with 0/46 formal E2E certified.

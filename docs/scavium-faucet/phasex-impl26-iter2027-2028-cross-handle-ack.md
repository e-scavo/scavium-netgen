# PhaseX implementation 26 — iterations 2027–2028

Subsystem: signed transaction journal, SQLite Ack, cross-handle integrity and multiprocess reconciliation fencing.

- Iter2027: independent SQLite connection commits a corrupted journal sender. Ack must reject with ErrUnresolvedSignedTransaction, preserve `sending`, and succeed after repairing the committed row.
- Iter2028: independent SQLite connection commits changed signed RLP bytes without changing hash or textual metadata. Ack must reauthenticate payload, reject, preserve `sending`, and succeed after repair.
- Both scenarios exercise existing production defenses, rather than claiming new payout code changes.
- Verification: `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck202[478]|TestFence114[45]'` PASS using Go offline module cache; earlier non-race run of Iter2027 and multiprocess fencing tests PASS.
- Not certified: full SQLite suite, general Go/race, X.7 authority, finality/reorg, end-to-end blockchain/Wallet. Formal E2E remains 0/46.
- Decision: DO NOT APPLY pending broader subsystem closure.

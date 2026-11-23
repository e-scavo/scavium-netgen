# Iter2023–2025 — Ack signed transfer binding


## Iter2023–2025 — Ack signed transfer metadata binding

- **Iter2023 (production):** `Ack` now compares optional nonzero `From`, nonzero `To`, and non-nil `ValueWei` supplied by the caller against the cryptographically decoded signed transaction before transitioning `sending` to `sent`. Hash-only legacy acknowledgement remains supported. Contradictions fail closed with `ErrUnresolvedSignedTransaction`.
- **Iter2024 (adversarial regression):** three independent sender, recipient and value mismatches are rejected; claim stays `sending`.
- **Iter2025 (recovery regression):** each rejected mismatch is followed by acknowledgement with complete matching evidence; success verifies no irreversible mutation occurred during rejection.
- **Verification:** `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck2024|TestAck201[0-4]|TestAck200[4-8]'` PASS; corresponding `go test -race -count=1 -timeout=180s` PASS with Go 1.23.2 offline dependencies. Full general Go and race suites NOT run.
- **Scope:** signed journal / SQLite Ack, not multiprocess fencing or chain finality. Formal E2E 0/46.

**Application decision:** WIP / NO APLICAR until broader acceptance.

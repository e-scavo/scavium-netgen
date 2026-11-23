# Implementation 26 — internal iterations 1965–1968

Status: WIP / NO APLICAR. Base: complete 1955 plus cumulative internal 1956–1964.

- 1965 (production): `ListStuckSending` validates the canonical UTC RFC3339Nano encoding of non-NULL `next_attempt_at` on every unsigned sending reservation, including outside requested page and cutoff. This prevents alternate persisted text spellings from being interpreted differently by Go and SQLite temporal queries.
- 1966 (adversarial): offset and redundant fractional precision are rejected; repairing the persisted timestamp restores inventory.
- 1967 (adversarial): a BLOB retry deadline is rejected via SQLite `typeof` even when the driver coerces bytes to string; repairing it restores inventory.
- 1968 (compatibility): NULL retry deadline remains valid and recoverable.

Validation: Go 1.23.2, offline GOMODCACHE, `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestStuckSending(196|1968)'`: PASS. General suites, race, full acceptance: PENDING. Real RPC/Wallet tests deferred by user. No functional completion percentage change; historical 82% / 18% pending. Do not apply until broader functional closure.

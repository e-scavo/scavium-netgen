# Impl26 iterations 1782-1784: rate-limit chronology and exact windows

- Iter1782: derive epoch window seconds with integer duration arithmetic rather than float64 conversion.
- Iter1783: validate the persisted rate-limit bucket timestamps before changing the counter; reject invalid/future/reversed timestamps and SQLite non-text types. Keep the entire transaction rolled back on invalid evidence.
- Iter1784: regression tests for exact windows and corrupted chronology; focused normal and race matrix PASS.

Validation: `go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRateLimiter17|TestCooldownViaRateLimiter'` PASS. Full SQLite suite attempted but timed out without a conclusive result. Global normal/race and offline acceptance remain pending.

This is an incremental overlay on baseline 1619, accumulating 1620-1784. Do not apply until instructed.

# Iter2062–2063 — Verification and bounded race evidence

## Iter2062 — Integration package tests

With Go offline dependencies (`GOMODCACHE=/mnt/data/scavium-work/gomod`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`), `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet` returned PASS for both packages.

## Iter2063 — Race and timeout accounting

`go test -race -count=1 -timeout=240s` across `chain`, `faucet`, `app`, and `httpapi` returned PASS for `chain` before the enclosing execution reached its timeout. **Do not interpret this as PASS for the other three packages.**

A focused `go test -race -count=1 -timeout=90s ./cmd/scavium-faucet/internal/faucet -run 'TestParity(1881|1889|1893|1894|1895|1897|1903|1905|1909|1910)'` returned PASS.

These iterations add no production changes; they preserve the cumulative 1956–2061 code and record reproducible evidence. Outstanding: complete per-package race for app/httpapi/faucet; current SQLite suite after 2061; formal X.1–X.7 acceptance and E2E. Do not apply yet.

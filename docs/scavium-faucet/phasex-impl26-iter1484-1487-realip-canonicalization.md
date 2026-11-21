# PhaseX impl26 — Iter1484–1487: RealIP canonicalization

Base: cumulative differential iter1483 (against full repository iter1471). This document describes four additional internal passes, without applying to the user's repository.

- 1484: normalize syntactically valid X-Forwarded-For IP literals via net.ParseIP.String(). This prevents textual aliases of an IPv6 address from becoming separate RemoteIP identities.
- 1485: compare the direct peer and configured trusted proxy with net.IP.Equal, permitting equivalent IPv6 notation and IPv4-mapped IPv6 equivalents.
- 1486: keep the trust boundary strict: configured trusted proxy must be a literal IP, never a hostname, CIDR or host:port.
- 1487: apply the same canonicalization to the X-Real-IP fallback.

All changes are in `cmd/scavium-faucet/internal/iputil/iputil.go` and the new regression file `iputil_iter1484_1487_test.go`. Existing precedence, first-hop-only XFF parsing, untrusted-header rejection and fallback semantics remain intact. No go.mod or go.sum changes.

## Verification (Go 1.23.2, offline)

- `GOPATH=/mnt/data/go123offline GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 ./cmd/scavium-faucet/internal/iputil ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/abuse`: PASS.
- Same packages with `go test -race -count=1 -timeout=240s`: PASS.
- `bash scripts/verify-impl26-iter1479-offline-coverage.sh`: PASS.
- Full `verify-impl26-iter1396-full-acceptance.sh` on this accumulated patch: NOT RUN.
- Integration with actual reverse proxy: NOT RUN.

This does not change the historical 82% overall estimate, 20/46 individually mapped offline contracts or 0/46 fully certified contracts. Those figures describe different kinds of progress and must not be conflated.

## Continuity / environment

Keep the shared `scavium-go123-dependencies-impl26-v2.zip` separate from implementation patches. First locate it in project Sources, verify that its bytes are accessible and extract it as a local Go module cache/proxy before offline tests. Use Go 1.23.2, `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. If inaccessible, request attachment; do not recreate the 166-module bundle or change go.mod/go.sum. Continue cumulative implementation 26, historical static audit and per-hito PASS/FAIL/pending recording.

# Implementation 26 — iterations 1617–1619: admin token HTTP contract

## Functional fixes

- 1617: `GET/POST /api/v1/admin/tokens` now validates unsupported methods before resolving the optional `TokenAdminService`. Unsupported methods return HTTP 405 and `Allow: GET, POST`, even if that service is disabled. Valid methods with an absent service retain HTTP 503.
- 1618: `PUT /api/v1/admin/tokens/{id}` and `POST /api/v1/admin/tokens/{id}/disable` now validate route and method before resolving the optional service. Recognized resources reject unsupported verbs with HTTP 405 and the exact `Allow` value. Unknown resources return HTTP 404.
- 1619: token dispatch no longer trims *all* leading/trailing slashes before splitting path components. Internal empty components such as `/tokens//disable` remain invalid rather than being interpreted as a valid token identifier.

These changes do not modify token persistence, audit semantics, owner authorization or Wallet proof handling. The regression exercises ten independent scenarios using a nil optional admin service, and checks status plus `Allow` header. The test exposed the empty-identifier normalization bug on its first run, which was corrected and retested.

## Validation

- `go test -count=1 -timeout=120s -run TestAdminTokenMethods1617 ./cmd/scavium-faucet/internal/httpapi`: PASS after fixing the path bug.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS.

Full repository, multiprocess, live browser/Wallet and EVM finality/reorg acceptance are **not** certified by these focused checks. No PhaseX witness coverage number changes: 35/46 individually mapped offline, 0/46 fully certified. Historical 82% overall estimate is not recalculated by this patch.

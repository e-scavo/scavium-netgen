# Impl26 iterations 1723-1724: acceptance marker invalidation

## Reproduced risk

The iteration-1722 resumable package matrix previously considered the presence of
`<package>.pass` sufficient to skip a package. Reusing the log directory after
applying another incremental could therefore produce a misleading repository-wide
PASS based on tests executed against older source files.

## Fix (1723)

Each `.pass` now contains a source fingerprint, the `go list ./...` package
inventory fingerprint, and the mode (`normal` or `race`). A marker is reused only
when all three agree. The fingerprint covers Go sources, go.mod/go.sum, SQL,
embedded HTML/JS/CSS/JSON and shell verification scripts. Empty package lists
are rejected. On a mismatch, the package is rerun and the marker replaced only
on a successful test execution.

## Evidence (1724)

- `bash -n scripts/verify-impl26-iter1722-package-matrix.sh`: PASS.
- Isolated fake-Go harness: two packages executed on first invocation;
  second invocation skipped unchanged markers; editing a Go source invalidated
  both markers; race mode ran both packages separately: PASS.
- Real `go test` for `config`, `chain`, `frontend`: PASS.
- Real selected SQLite regressions 1698/1699/1705/1706/1717/1718: PASS.
- A full `go test -count=1 -timeout=900s ./...` was attempted, but the
  execution wrapper timed out without a conclusive global result. Do not
  interpret the partial output as global PASS.

## Scope and limitations

This is an acceptance tooling fix, not a new production payout feature.
It does not certify a complete normal/race global run or offline acceptance
1576. A file outside the fingerprinted extensions that affects compilation
must be added to the source fingerprint list if introduced later.

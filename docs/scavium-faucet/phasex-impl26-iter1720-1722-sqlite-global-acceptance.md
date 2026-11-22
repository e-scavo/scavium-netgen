# Impl26 1720–1722: complete SQLite suite and resumable package acceptance

## Verified evidence

- 1720: `go test -json -count=1 -timeout=70s ./cmd/scavium-faucet/internal/store/sqlite` finished with package-level `pass`, elapsed 52.761 seconds, on the accumulated 1620–1719 tree. Individual events are recorded in `sqlite1720-json.log` in the verification environment. The normal full SQLite suite is **PASS**.
- 1721: The non-JSON SQLite run did not yield a conclusive captured result; it is not evidence of failure or success.
- 1722: `go test -count=1 -timeout=180s ./...` produced successful output for many packages, but no final command exit result was captured and the SQLite package did not appear in the captured output. This is **NOT** global PASS.

## Reproducible follow-up

`scripts/verify-impl26-iter1722-package-matrix.sh normal` runs every package discovered by `go list ./...` sequentially and writes one log and one `.pass` marker per successfully completed package. Rerun resumes completed packages. Run `... race` separately for race detection. Use a stable `SCAVIUM_VERIFY_LOG_DIR`, with enough disk and time. The script stops on the first failed package and never reports a global PASS while a package remains unverified.

Offline environment: `GOMODCACHE=/path/to/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.

The markers are valid only for an unchanged source tree, dependencies, toolchain and test settings. Delete the log directory after any source or environment change. This script is an acceptance aid, not a certification of PhaseX, EVM/testnet, or on-chain finality.

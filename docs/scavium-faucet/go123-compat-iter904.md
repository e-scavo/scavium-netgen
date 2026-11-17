# SCAVIUM impl26 / iter904 — Go 1.23.2 compatibility experiment

This package is **not** implementation incremental 905. It contains a reproducible, non-destructive candidate test. Run from the repository root:

```bash
bash scripts/try-go123-compat.sh
```

The script copies the repository into a temporary directory, tests a candidate `go-ethereum` 1.15.11 and `golang.org/x/sys` 0.35.0, runs `go mod tidy`, requests Go 1.23.2 via Go's toolchain selector, and runs all tests and vet. It writes `go123-compat-results/compat-run.log` and, on success, candidate module files. It does not change the original `go.mod` or `go.sum`.

The candidate versions are **hypotheses**, not certified compatible versions. If dependency resolution fails, inspect the log for other minimum-Go requirements. Go 1.23.2 toolchain availability and network access are required. Do not apply candidate files to production until test results are reviewed. The full regression suite passing is necessary but not sufficient for a release; blockchain signing and SQLite persistence must retain their intended behavior.

# Implementation 26 — iterations 1573–1574

## 1573 — concurrent acceptance isolation

The resumable normal/race runner obtains a nonblocking exclusive `flock` for the
specific evidence directory and mode before reading or modifying any cached
results. A second invocation fails rather than racing to rewrite per-package
JSONL files or aggregate evidence. The lock stays held for the process lifetime.

## 1574 — stronger source/environment identity

The source fingerprint includes Go, SQL, scripts, module metadata, and JSON,
YAML and TOML files. It also includes `go version` so a toolchain change
invalidates cached results. This prevents reusing evidence from a different Go
compiler or changed test fixtures. Cache invalidation does not substitute for
running the entire acceptance suite.

## Verified in this increment

- Adversarial resumable runner: initial run, verified reuse, truncated JSONL,
  toolchain change, concurrent lock contention — PASS.
- Acceptance JSON parser: 12 adversarial scenarios — PASS.
- Go `worker` and `faucet` suites — PASS with Go 1.23.2 and offline modules.
- Full 1396 acceptance and complete normal/race evidence — NOT CERTIFIED.

## Handoff

Base is full implementation-26 repository iteration 1471 plus cumulative
incremental iteration 1574 (this ZIP includes all changed/new paths since 1471).
Do not apply yet; continue accumulating milestones. Next focus: complete normal
and race acceptance, then cross-process and SIGKILL verifications, and map the
remaining 26 PhaseX contracts. Historical estimate: 82% / 18%, not recertified.

# PhaseX impl26 — iter1338–1340, cross-phase certification cut

## Scope and evidence

- `scripts/verify-impl26-iter1338-crossphase.sh` runs admin, chain, faucet and HTTP tests as a single JSON-attested suite. A Python checker rejects missing packages, skipped or failed top-level tests, missing completions, and duplicate test runs. It then executes a targeted SQLite authority/activation/recovery suite, requiring at least ten completed tests. Optional `SCAVIUM_ACCEPTANCE_RACE=1` runs a focused SQLite race suite.
- `scripts/verify-impl26-iter1339-multiprocess.sh` executes the three named SIGKILL/fencing regression scenarios three times each, checking JSON events for exactly three passes per scenario and no skip/fail.
- Both scripts honor an operator-provided `GOMODCACHE` and use offline module resolution; no RPC transaction is broadcast.

## Evidence obtained during implementation

- Cross-phase: 950 top-level tests, 4 packages, zero skips/fails; repeated with focused race enabled.
- SQLite cross-phase: 69 top-level tests, zero skips/fails; repeated with focused race enabled.
- Multiprocess SIGKILL: 3 scenarios, 3 passes each; PASS.
- The comprehensive `go test ./...` and comprehensive `-race ./...` must be certified separately for this exact source cut.

## Explicit certification boundary

The 46 requirements in `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md` remain an inventory, not 46 individual certificates. These checks do not certify browser operation, live EVM RPC, wallet UX, a real-chain reorg, or SIGKILL precisely inside the production COMMIT call. Do not infer those results from package-level PASS.

## Reproduction

```bash
bash scripts/verify-impl26-iter1338-crossphase.sh
SCAVIUM_ACCEPTANCE_RACE=1 bash scripts/verify-impl26-iter1338-crossphase.sh
bash scripts/verify-impl26-iter1339-multiprocess.sh
```

Evidence directories default to `/tmp/scavium-impl26-crossphase-1338` and `/tmp/scavium-impl26-crossphase-1339`; override using `SCAVIUM_ACCEPTANCE_LOGDIR`.

# Implementation 26 — iteration 1015: canonical evidence at activation

Base: complete 1004 ZIP plus cumulative 1014 ZIP. This incremental remains cumulative against complete 1004.

## Productive changes

- `validateActivationEvidence` now fails closed when the verified on-chain authority lacks nonzero `BlockHash`, nonzero `Block`, or positive `ChainID`, in addition to the preexisting timestamp and context checks.
- Token and campaign activation audit details now include `block_hash`, preserving the canonical block identity already verified by the RPC layer.
- Tests assert missing canonical identity is rejected, token activation audit includes nonzero hash, and campaign activation audit includes nonzero hash.

This closes the timestamp-only acceptance at the activation commit boundary. It does **not** establish a new RPC recheck inside the SQLite transaction or resolve all role/proxy governance cases.

## Verification performed locally

- Five repetitions of activation-focused SQLite tests: PASS.
- Normal tests for chain, faucet, httpapi: PASS.
- Race-focused SQLite activation tests: PASS.
- Combined chain/faucet/httpapi/sqlite run exceeded the command execution limit before reporting completion; not claimed PASS.
- Global `go test ./...`: NOT RUN.
- Real EVM tests: DEFERRED by user decision.

## Open

Finish end-to-end activation authority transitions and roles/proxies; multiprocess recovery/finality; X.1–X.7 acceptance and global/race suites. Historical PhaseX estimate 82% completed, 18% pending, not recertified. Do not deploy.

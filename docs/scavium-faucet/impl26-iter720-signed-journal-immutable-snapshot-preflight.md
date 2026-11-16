# PhaseX / implementation 26 / incremental 718-720

## Scope

- **718**: `InspectJournal` freezes each signed transaction byte slice immediately after the journal read, before any RPC call. A callback retaining a reference to the source's slices cannot rewrite later evidence during this inspection.
- **719**: validates every frozen envelope cryptographically before the first RPC call. Keeps existing per-claim error reporting semantics and global duplicate-identity rejection.
- **720**: adds regression tests for RPC mutation of the source's second envelope, invalid second envelope preflight, and source failure. Updates an older positive inspection fixture to use a genuinely signed EIP-155 transaction (the all-zero signature is no longer valid after incremental 715).

## Guarantees and limitations

This is a read-only inspection change. It does not retransmit, mutate the journal, reserve nonces, resolve payouts, or provide a distributed lock. Copying source bytes does not by itself make the journal's database read transactional: the source must still provide a coherent snapshot. Global duplicate detection remains based on journal metadata, with per-record cryptographic verification prior to RPC.

## Validation

- `gofmt` on changed Go files.
- ZIP cumulative against implementation 26 base 421 and incremental 717, with CRC and byte-for-byte checks.
- Go test execution **blocked** by the environment's Go 1.23.2; module requires Go >=1.24. Functional and race results are **not certified**.

## Remaining X.5 acceptance blockers

1. Full restart recovery, durable journal and ambiguous RPC end-to-end tests.
2. Cross-host signer exclusion or an explicitly enforced single-host deployment model.
3. Canonical reorganization and chain-client integration tests.
4. Successful `go test`, `go test -race`, build, and operational EVM test with a supported toolchain.

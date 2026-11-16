# PhaseX / Implementation 26 / Iterations 679-681

## Scope

- 679: The second canonical receipt read must match the initial receipt's execution transaction type and contract-creation address. A mismatch is ambiguous RPC evidence, not proof of a successful or reverted payout.
- 680: The same fence compares optional effective gas price, blob gas used and optional blob gas price. `nil` and a zero-valued `big.Int` are not equivalent, and numeric values are compared by value rather than pointer identity.
- 681: Added regression tests for all five mismatch classes, positive stable-metadata confirmation and optional-big-int equality. Reused the existing canonical watcher mock and normalized receipt fixture to ensure both reads carry the correct transaction and block hashes.

## Safety

The watcher leaves the claim pending if the second read differs, preserving the existing no-rebroadcast/no-retry policy. This is a narrower in-process consistency check, not a substitute for durable crash recovery, distributed signer fencing or reorg integration tests.

## Acceptance limitations

Go 1.24+ is required by go.mod. The available Go toolchain is 1.23.2, so the tests, race suite and build are not verified. PhaseX remains estimated 82%, X.5 97%. Do not deploy in production until tests and EVM acceptance pass.

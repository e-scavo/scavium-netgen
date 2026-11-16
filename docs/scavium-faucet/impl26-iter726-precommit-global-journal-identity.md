# PhaseX implementation 26 — cumulative iterations 724–726

## Risk and change

The first journal inspection rejects duplicate claim IDs, signed hashes, and
(chain ID, sender, nonce) identities across the entire unresolved snapshot.
Previously, the independent pre-commit inspection loaded the fresh journal but
filtered immediately to the selected claim, potentially overlooking a conflict
introduced elsewhere since the first snapshot.

The global identity validator is now reusable and invoked both before initial
RPC inspection and on the complete fresh journal snapshot before the selected
claim is reinspected. Conflicts fail closed without invoking RPC or performing
terminal SQLite updates in the reinspection path. The signed journal and nonce
reservations are not modified, and no automatic rebroadcast is added.

## Internal passes

- 724: extracted the existing complete-snapshot identity checks into a
  reusable context-aware validator.
- 725: required global identity validation on the fresh pre-commit journal
  snapshot before filtering to a single claim.
- 726: added positive/adversarial validator tests and a SQLite regression
  test using two genuinely signed transactions and corrupting the unrelated journal hash.

## Acceptance limits

Formatting and ZIP integrity checks do not replace executing the Go tests,
`go test -race`, build checks, restart/ambiguous-RPC integration scenarios, or
EVM reorganization tests. The local Go 1.23.2 toolchain is older than the
project's required Go 1.24 and cannot execute this module with
`GOTOOLCHAIN=local`. Do not deploy to production until acceptance passes.

# Implementation 26: iterations 1772-1774

## Iteration 1772: queued replay validation

`Enqueue` previously inspected canonical EVM evidence only when a request was `received`. An already `queued` request with malformed `amount_wei`, `token_decimals`, `retry_count` or chronology could return successful idempotent replay without validation. The read now covers both `received` and `queued` statuses, inside the same fenced transaction. Terminal/in-flight states continue to be rejected by the existing state guard.

Regression `TestEnqueue1772RejectsCorruptQueuedReplay` covers eight invalid storage and chronology cases. The request remains queued and no transition is committed.

## Iteration 1773: valid replay compatibility

`TestEnqueue1773ValidQueuedReplayRemainsIdempotent` verifies that a valid queued claim can be replayed twice without changing state. Focused `-race -count=2` matrix including historical enqueue and fence tests: PASS.

## Iteration 1774: cumulative packaging and verification

This incremental ZIP is cumulative relative to installed implementation 1619 and includes the prior 1620-1771 changes. It is not a complete repository replacement. Do not apply before the user requests deployment. Global normal/race and offline acceptance remain uncertified until independently verified.

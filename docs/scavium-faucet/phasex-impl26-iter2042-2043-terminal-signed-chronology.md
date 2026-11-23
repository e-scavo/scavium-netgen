# Iter2042–2043 — Terminal signed journal chronology

Subsystem: PhaseX finality/reorg, SQLite terminal confirmation and signed journal.

## Changes

Terminal receipt evidence checks canonical UTC `prepared_at` and `resolved_at`, ordering and bounds against the captured terminal instant. Rejection rolls back both request and transaction terminal updates. Legacy claims without a signed journal remain supported.

## Evidence

- `go test -count=1 ... -run 'Test.*(203[0-9]|204[01]|Terminal)'`: PASS
- `go test -count=1 ... -run 'Test.*(Terminal|Observed|SignedPayload|ConfirmTransaction|FailTransaction)'`: PASS
- `go test -race ... -run 'Test.*(203[0-9]|204[01]|Terminal)'`: PASS
- `go test ... -run 'TestTerminalSignedChronology.*2043'`: PASS

No general Go or full race certification claimed.

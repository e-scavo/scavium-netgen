# Impl26 iteration 1809 — token registration chronology

The admin token registration inventory previously sorted by the literal `created_at` string, which misordered timestamps with different RFC3339 timezone offsets. This change orders by SQLite unix epoch seconds plus the fractional component, with stable `id` tie breaking. The new focused test checks nanosecond precision, cross-offset chronology, status isolation and `LIMIT/OFFSET` pagination.

Evidence: `TestTokenRegistration1809NanosecondOffsetPagination` PASS (offline Go 1.23.2). Selected tests for iterations 1802, 1806, 1807, 1808 and 1809 PASS. An attempted expanded `-race` execution timed out and is NOT counted as PASS. No live EVM tests were performed.

This does not close multiprocess fencing, signed-journal reconciliation, finality/reorg, X.7 authority or the PhaseX contractual E2E matrix.

# PhaseX implementation 26 — iteration 859 queue ordering review

- Received-claim recovery now chooses chronological `created_at` (SQLite `julianday`) with stable ID tie-breaking.
- Legacy dequeue uses the same chronological ordering, avoiding timezone-dependent FIFO inversions.
- Stuck-sending inventory uses chronological `updated_at`, rejects malformed timestamps conservatively, and validates store/context boundaries before querying.
- Signed-history and reconciliation-fence protections remain unchanged.
- Added regression coverage for recovery/dequeue ordering, stuck-sending ordering and invalid boundaries.
- Go 1.24+ validation remains required; this environment only provides Go 1.23.2.

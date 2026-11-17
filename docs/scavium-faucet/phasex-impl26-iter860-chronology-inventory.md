# PhaseX implementation 26 — cumulative incremental 860

Based on full 827 plus cumulative 859. Chronology and boundary consistency:

- Stranded sending reservation listing sorts timestamps by SQLite `julianday`, not textual RFC3339 offsets, and rejects nil/uninitialized stores and nil/cancelled contexts.
- Signed-attempt inventory sorts by timestamp instant, preserving claim ID tie-breaking and strict evidence validation; rejects invalid read boundaries.
- Sending reservation diagnostic in iteration 114 uses instant order.
- Campaign list pagination (all and owner-scoped) uses instant order and stable ID tie-breaking.
- New regression exercises sending reservation chronology and 8 invalid-boundary combinations.

**Limitations:** Go tests and race tests have not run in this environment (Go 1.23.2 vs go.mod 1.24.0). No live-chain acceptance. This is not a certified release.

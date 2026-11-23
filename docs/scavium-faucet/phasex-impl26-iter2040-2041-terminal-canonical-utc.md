# Iter2040-2041 — Terminal canonical UTC evidence

Subsystem: PhaseX / SQLite terminal finality-reorg.

Production: `validateTerminalChronology1698` rejects RFC3339 timestamps that parse successfully but differ from the canonical UTC representation produced by `formatTime`. This applies to request and transaction created/updated timestamps, before terminal UPDATE.

Regression: eight legacy and eight observed receipt cases verify rejection, no terminal mutation and successful retry after repairing the timestamp. Focused race PASS. Full suite and E2E not certified.

Decision: WIP / DO NOT APPLY until broad integration acceptance.

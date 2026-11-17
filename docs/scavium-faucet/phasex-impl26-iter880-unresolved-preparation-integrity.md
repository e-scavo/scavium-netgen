# Implementation 26 — iteration 880: unresolved signed preparation integrity

An unresolved signed attempt with an invalid `prepared_at` must never be silently accepted as reliable recovery evidence. The shared read-only gate rejects non-TEXT SQLite storage, empty strings, surrounding whitespace and dates unparseable by SQLite `julianday`.

The gate is checked before new signing (inside the SQLite transaction), startup unresolved count, individual signed-attempt lookup and batch listing (including bounded listings). No journal mutation occurs on rejection. The regression covers four corrupt representations across these paths and checks no new signed row is inserted.

Go 1.24+ functional/race execution and real-chain E2E remain pending. This is not a claim of completed P0 acceptance.

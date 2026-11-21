# PhaseX implementation 26: iterations 1584-1585

## 1584: revoke stale aggregate before revalidation

A previous `full.jsonl` was retained until the next run reached the assembly stage. A failed or interrupted rerun could therefore leave the prior global success artifact in place. The runner now removes the aggregate immediately after acquiring its exclusive lock, while retaining independently validated per-package evidence for resume. The adversarial fake-Go regression injects a package failure after a successful run and asserts the old aggregate is absent.

## 1585: publish aggregate atomically after all gates

The former implementation assembled `full.jsonl` before parser validation and source/inventory checks. It now assembles a PID-specific `.pending` file, validates JSON evidence and the final source/toolchain and package inventory, and only then atomically renames it to `full.jsonl`. An EXIT trap removes pending files after errors. Neither an incomplete aggregate nor a rejected result is published as a global success.

## Certification boundary

These are evidence integrity fixes, not completion of the full acceptance. Full normal/race SQLite and transversal/multiprocess/owner acceptance remain pending. Do not increase the functional-completion estimate on these changes alone.

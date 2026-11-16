# Implementation 26 — Iterations 595–597: orphan signed journal startup fence

- 595: The live startup post-recovery inventory now checks the unresolved signed-attempt journal in addition to the sending-reservation inventory. A journal record with a non-sending request remains unsafe; startup fails closed and requires operator reconciliation.
- 596: Added a regression fixture where a request is `confirmed` but its signed journal record is unresolved. The test verifies the reservation inventory is empty and the startup gate still refuses to proceed.
- 597: Extended the fixture through a real SQLite close/reopen boundary to ensure the refusal persists across restarts.

This gate is read-only. It does not rebroadcast, reuse nonces, requeue, or infer settlement from a missing receipt. The broader acceptance suite, distributed sender fencing, and live EVM integration remain pending. Tests require Go 1.24+; source-level formatting and archive integrity are not substitutes for executed tests.

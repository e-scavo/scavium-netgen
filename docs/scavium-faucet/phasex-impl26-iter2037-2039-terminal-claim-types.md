# PhaseX impl26 — Iter2037–2039



## Iter2037–2039 — Terminal claim storage-class fencing (finality/reorg)

- **2037 (production):** `validateTerminalEvidence637` now checks SQLite `typeof` for immutable claim `id`, `amount_wei`, `created_at` (`text`) and `retry_count` (`integer`) before terminal commit. This prevents `database/sql` from silently normalizing BLOB evidence into strings or numeric values. All four terminal entrypoints share this validation.
- **2038 (regression):** eight adversarial cases across observed/legacy confirmation/reversal and BLOB `amount_wei`/`retry_count`, checking fail-closed status and success after repair. SQLite INTEGER affinity converts numeric TEXT back into INTEGER; the regression uses BLOB to produce persistent storage-class corruption. PASS.
- **2039 (cross-handle):** a second SQLite handle observes committed BLOB `amount_wei`, refuses receipt confirmation without changing `sent`, and succeeds after repair. PASS.
- **Evidence:** targeted Go tests and targeted `-race` PASS, including historical 2034/2036 chronology tests. Full SQLite/general Go/race suites and real chain/Wallet E2E **not run** in this block.
- **Scope:** PhaseX finality/reorg and SQLite terminal evidence. No formal E2E certification; do not apply until broader closure.

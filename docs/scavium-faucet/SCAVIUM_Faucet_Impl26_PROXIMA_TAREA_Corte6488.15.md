# SCAVIUM Faucet Impl26 - PROXIMA TAREA Corte6488.15

1. Apply **6488.15 ONLY to development tree 6488.14** and compile (`make build`). Do not start/modify VPS testing service while ambiguous sending remains.
2. Operator completes read-only on-chain inspection of the original 1 SCAV claim and sender nonce/transaction history (prefer two independent RPC nodes). A missing explorer entry alone is not evidence that no transfer occurred. Preserve incident backups and SQLite reservation without any updates/requeue/rebroadcast/fence edits.
3. Determine evidence-backed, separately authorized recovery decision for `claim_2d8e9d6bf2ab8e82844cd85625349dff`; never auto-close this reservation or bypass the fail-closed startup gate.
4. Only when manual incident is explicitly resolved, deploy the updated Faucet to TESTING using Phase30 with backup, no env/nginx candidate, and monitor worker `NRestarts`, fence diagnostics, canonical receipts and DB state. No repeated claims during ambiguous outcomes.
5. Continue functional milestone closures with priority PX5.4 then PX5.2, followed by independent PX1/PX5.1/PX5.3/PX5.5/PX6.1/transversal. Keep general SQLite/race/full Go suites deferred for operator.
6. Preserve Impl26 numbering, cumulative ZIP-over-current-base protocol, multiple real internal cycles, static append-only audit, manifests, three continuity docs, SHA256, and status/% reporting. Historic global estimate 82%/18%; no new X.5 percentage without auditable denominator.

**Decision:** APPLY delta in DEV, **DO NOT DEPLOY OR RESTART testing** at this stage.

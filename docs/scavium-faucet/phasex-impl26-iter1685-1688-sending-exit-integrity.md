# Impl26 1685-1688: integrity of unsigned sending exits

Baseline: complete 1619 + cumulative differential 1620-1684. This handoff is cumulative; do not apply until instructed.

## 1685: ReleaseUnsentClaim

A new regression first demonstrated that a sending request with future updated_at, non-positive or noncanonical amount_wei, negative retry_count or a whitespace-padded ID was requeued. The release path now inspects the durable sending row in its existing reconciliation-fenced SQLite transaction, and rejects invalid identity, amount, retries, or chronology before mutation.

## 1686: chronology and race

Extended the release regression to future created_at, malformed updated_at and updated_at preceding created_at. The targeted release/dequeue/recovery regression group passed with Go race instrumentation twice.

## 1687: Fail

A new regression first demonstrated the same five corrupt sending cases being accepted by Fail (retry/dead-letter). Both unsigned exit paths now call one shared `validateSendingEvidence1685` helper inside their own fenced transaction. This prevents a malformed reservation from being laundered into queued or failed status. Signed-attempt exclusion remains in each original conditional UPDATE.

## 1688: verification

PASS: targeted release/fail/recovery/dequeue/enqueue SQLite tests, including `-race`; config, chain and frontend normal suites. The full SQLite package did not finish within the available execution window; do not claim it passed. Global normal/race and offline acceptance 1576 remain outstanding. No EVM/network/funds operations performed.

Estimate retained at 82% functional / 18% pending, not certified. Last witnessed PhaseX tally 42/46. Pending: cross-process recovery/fencing, SQLite/in-memory parity, finality/reorg, on-chain authority, four missing witnesses, full normal/race and acceptance. Installed baseline remains 1619.

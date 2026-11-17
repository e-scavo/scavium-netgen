# Implementation 26 / Iteration 867 — legacy dequeue full inventory

Base: full ZIP 864 plus cumulative 865/866. This cut is cumulative **relative to 864**, not relative to 866.

## Defect and fix

The iter866 legacy `DequeueBatch` queue scan stopped at the first eligible claim. A later malformed queued record could be hidden and the earlier claim transitioned to `sending`. The iter867 scan retains the first eligible claim but reads every queued row before writing, so decoding failures abort the transaction. This retains iter866 non-starvation for legitimate future retries.

## Evidence and limits

Added `TestLegacyDequeue867RejectsCorruptLaterQueuedRow` covering invalid retry time, update time, and amount in a later row, with rollback assertion. `gofmt` and Bash syntax checked. Go tests could not run in the packaging environment because Go 1.24 toolchain download is blocked. User must run `bash scripts/verify-impl26-iter867.sh` in Go 1.24+ before acceptance.

## Remaining P0

Full journal/nonce/fence/crash/restart/reorg/finality/double-payout adversarial audit remains open. Do not treat this as production acceptance.

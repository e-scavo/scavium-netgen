# Implementation 26: worker recovery cancellation, iterations 1555-1556

Base: cumulative 1554, itself relative to complete repository 1471. These changes are cumulative; do not apply until the operator approves.

- Iter1555: if received-claim recovery returns reconciliation-fence contention after canceling its context, worker must return context cancellation rather than silently declaring a healthy deferral. No payout reservation or broadcast is permitted.
- Iter1556: successful received-claim recovery followed by cancellation must not reserve or broadcast. Existing production cancellation check is verified adversarially.

Validation: `go test -count=1` worker/faucet/httpapi/iputil/abuse PASS; `go test -race` worker/faucet PASS; `scripts/verify-impl26-iter1339-multiprocess.sh` PASS (3 SIGKILL scenarios repeated 3 times). Full 1396 acceptance remains unexecuted for this cumulative version. Go 1.23.2 offline: GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local; do not change go.mod or go.sum. No real EVM sends were attempted.

Historical completion estimate: 82% implemented, 18% pending; not a newly certified estimate. X.1-X.7 complete acceptance, individual offline witnesses for 26 contracts, Wallet/browser/EVM and finality/reorg remain pending.

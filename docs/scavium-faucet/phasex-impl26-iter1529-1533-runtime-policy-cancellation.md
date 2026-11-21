# PhaseX impl26 - iter1529-1533: cancellation around runtime policy

## Base and compatibility

Cumulative working baseline: impl26 iter1531, itself differential from full repository iter1471. Go 1.23.2. No changes to go.mod, go.sum, schema, or module versions.

## Iterations

- **1529**: adversarial regression for cancellation during runtime budget-policy lookup before the claim writer. The existing post-budget context check rejects the write; persisted claim remains absent.
- **1532**: `PersistentReadService.runtimePolicy` rejects a canceled context even if the store does not implement `runtimePolicyProvider`.
- **1533**: `runtimePolicy` rejects a canceled context when a policy provider returns success after canceling the request. The policy is not used for budget/rate-limit decisions.

These checks are before the claim transaction; they do not reinterpret a committed claim as rolled back. The existing recovery behavior on enqueue failure is unchanged.

## Executed locally (offline)

- `GOPATH=/mnt/data/go123offline GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/iputil ./cmd/scavium-faucet/internal/abuse` - PASS.
- Same command with `-race` - PASS.
- New focused tests `TestIter1529CreateClaimBudgetPolicyCanceledBeforeWrite`, `TestIter1532RuntimePolicyCanceledWithoutProvider`, `TestIter1533RuntimePolicyCanceledByProvider` - PASS.
- Full `scripts/verify-impl26-iter1396-full-acceptance.sh` on this cumulative build - NOT RUN.
- Wallet/browser and live EVM finality/reorg certification - NOT RUN.

## Remaining

The historical estimate is 82% implemented / 18% remaining; it has not been recalculated from end-to-end acceptance. 20 of 46 PhaseX contracts have individually mapped offline witnesses; 0 are fully certified. Continue transaction recovery, wallet/browser integration, EVM finality/reorg, and full acceptance. Keep this ZIP unapplied until the user elects to merge more milestones.

# Impl26 cumulative work handoff - iter1533

- Last user-applied full repository: iter1471. Do not imply iter1533 has been applied.
- Latest **unapplied** cumulative differential: `scavium-faucet-impl26-iter1533-acumulativo-desde1471.zip`, includes all modified/new files from iter1472 through iter1533 relative to full iter1471.
- Iter1529 test closed; iter1532-1533 runtime policy cancellation guards and regressions.
- Go 1.23.2 and shared `scavium-go123-dependencies-impl26-v2.zip` (166 modules). Confirm actual bytes and restore local cache before offline tests; `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. Keep dependencies ZIP separate and do not modify go.mod/go.sum without a justified need.
- Tests on this cumulative worktree: focal faucet/httpapi/iputil/abuse PASS; same packages race PASS. Full 1396 acceptance NOT RUN on this cut. User's full 1396 acceptance on iter1471 was PASS.
- Historic completion estimate 82%, pending 18%; 20/46 individual offline witness mappings, 0/46 fully certified. Do not confuse witness coverage with certification.
- Keep incremental accumulation internal until user elects application. Preserve production contracts, idempotency, transactional guarantees, historical audit and handoff.
- Next focus: prove post-COMMIT recovery, wallet/browser and EVM finality/reorg, then full acceptance on applied cumulative state.

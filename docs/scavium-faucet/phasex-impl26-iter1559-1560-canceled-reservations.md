# PhaseX impl26 iter1559-1560 — Canceled payout reservations

- Base: complete repository 1471 plus cumulative 1558; this ZIP remains cumulative from 1471.
- Iter1559: release canceled reservation before metadata validation. Preserve bounded independent cleanup context, no sender invocation.
- Iter1560: missing ID fails closed, does not attempt a speculative release.
- Tests: two new adversarial tests, existing cancellation release tests, five-package suites and worker race PASS.
- Acceptance 1396: attempted, only structural inventory and 20 witness evidence PASS; full package JSON stream was interrupted and **must not** be called PASS. Run full acceptance including race and multiprocess before certification.
- Go 1.23.2 offline: GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local; do not modify go.mod/go.sum; dependency ZIP remains separate.
- Global progress: historical 82% estimated / 18% pending, not reassessed. 20 of 46 mapped witnesses, zero fully certified.
- Do not apply this incremental yet; accumulate further milestones.

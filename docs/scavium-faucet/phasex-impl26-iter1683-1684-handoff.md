# Implementation 26: iterations 1683-1684 (cumulative after 1682)

## 1683 - Direct Enqueue safety

A failing regression reproduced a real bypass: Enqueue promoted a `received` claim with `updated_at` in the future, although RecoverReceivedClaims rejects it. The direct path now validates the target received record inside the same fenced SQLite transaction before transitioning it. Validation includes canonical claim identity, positive canonical amount, nonnegative retry count, parseable chronology, `created_at <= updated_at`, and no timestamps after the single captured `now`.

## 1684 - Additional regression coverage

Added tests for zero and noncanonical amount, negative retry count, malformed identity, valid Enqueue, and idempotent repeat Enqueue. These cases passed. Focused recovery, enqueue, dequeue, and nil/zero replay tests passed under `-race`.

## Limitations

Full SQLite package test was attempted but did not finish within the execution limit; it is NOT a PASS. Global normal/race and acceptance1576 remain pending. No real chain transactions or deployment were performed. The overall historical estimate remains 82% implementation / 18% outstanding and 42/46 individual offline contract witnesses (not a new certification).

## Application

Do not apply yet. This ZIP is a differential cumulative patch relative to full base iteration 1619 and supersedes cumulative 1620-1682.

# Impl26 iter1820-1821 — Queue readiness probe isolation

- Iter1820: `PingQueue` is now a zero-row schema/accessibility query. Previously it used `COUNT(*)` with a `julianday(next_attempt_at)` scheduling predicate; that predicate rounds nanosecond deadlines, scans queued rows unnecessarily, and is not a valid readiness signal.
- Iter1821: tests verify an empty queue, a missing required scheduling column (fail closed), and a canceled context. These are local, offline tests; no blockchain activity.
- The probe never dequeues, retries, reserves, or authorizes a payment. Scheduling remains exclusively in the existing queue implementation.
- Focal `go test -run 'TestQueueReadiness182[01]'` PASS. The wider SQLite/ready package run timed out, and is not reported as passing.
- No functional contract closure or progress percentage change is claimed.

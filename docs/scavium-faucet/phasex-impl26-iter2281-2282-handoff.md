# SCAVIUM Faucet PhaseX — Impl26 handoff 2282

- Base aplicada 2242, diferencial acumulativo 2243-2282, **NO APLICAR**.
- 2281: Ack verifies complete typed signed-journal history, allowing only the exact resolution of its own journal row.
- 2282: adversarial cases sibling timestamp, signed bytes, BLOB hash and NUL suffix; rollback and legitimate retry; focused Ack -race PASS.
- Pending: Ack integrity for sibling transaction rows and request rows; multiprocess SIGKILL at journal/Ack boundary; finality/reorg, SQLite/in-memory parity, O(N) snapshot performance and X.1-X.7 integrated acceptance.
- Go offline: GOMODCACHE=/mnt/data/deps2242/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local. No go.mod changes or live RPC.
- Historical estimate 82% / 18% remains unverified as full-suite certification. Next 2283.

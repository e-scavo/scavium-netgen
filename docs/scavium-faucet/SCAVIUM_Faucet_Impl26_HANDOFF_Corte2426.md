# SCAVIUM Faucet Impl26 — HANDOFF corte 2426

Base de aplicación: 2404, incremental acumulativo 2405–2426.

Two new subiterations 2425-2426 add subprocess exit and actual SIGKILL before/after ACK. SQLite reopened, exactly one payout after recovery, no unresolved signed journal. Five race repetitions PASS. No production changes. In-commit kill, full multiprocess reconciliation, journal/RPC/finality, 46 contracts, and global suites remain pending.

See full historical documentation in Corte2404 and subsequent cuts included in this ZIP.

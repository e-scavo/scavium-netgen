# SCAVIUM Faucet — Impl26 WIP handoff at iteration 2255

- Applied complete base: iteration 2242. Do not apply WIP ZIP until a larger functional block is closed.
- Current cumulative differential: 2243–2255 relative to 2242. Do not apply 2243–2253 separately.
- New work 2254: preserve exact request/payout claim fields and physical SQLite types during durable RPC observation INSERT.
- New work 2255: preserve entire signed transaction journal, including unrelated historical claims, during the same INSERT.
- Focused normal and race Go tests passed; no full suite and no real blockchain or Wallet tests.
- Estimated progress remains historical 82% / 18% pending; not a certification.
- Outstanding: X.7 multiprocess crash/SIGKILL journal/Ack, double-payout, finality/reorg, SQLite/in-memory parity, X.1–X.7 acceptance and API/frontend crossphase checks.
- Next iteration: 2256. Preserve the static audit append-only, make several actual code iterations, use offline Go 1.23.2, and ship one cumulative ZIP relative to 2242.

# SCAVIUM Faucet - PROXIMA TAREA after 6560.2

1. Apply incremental 6560.2 over the operator's complete DEV 6560.1 tree; run the new focused runner plus verifier with exit status 0. No repeated functional Go suite needed for this format-only correction.
2. If PASS, build 6560 from verified code and plan a supervised Testnet deploy with binary SHA, consistent SQLite backup, rollback target and smoke gates. Do not copy private .env or SQLite into ZIP.
3. Upon authorization and deployment, inspect only sanitized `wallet proof storage diagnostic 6560` logs on a spontaneous 503. Identify challenge.create/read/consume and SQLite primary/extended code. Do not replay signatures, manipulate challenges, reapprove SCTEST1 or create campaigns just to trigger the error.
4. After causal proof, implement a focused fix only if required; wallet work continues in parallel. Maintain 82/18 historical until weighted audit.

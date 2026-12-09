# NEXT - Impl26 PhaseX Corte6561

1. Apply incremental 6561 on DEV 6560.2, run `scripts/check-impl26-functional-6561.sh` and `scripts/impl26/verify_impl26_delivery_6561.py --check-cut-6561`; require both PASS.
2. **Before repeating Wallet POST**, copy `scripts/impl26/inspect_owner_campaign_6561_readonly.py` to Faucet VPS, run against `/var/lib/scavium-faucet/scavium-faucet.db`, current service PID, `sctest1-pilot-01`. Read-only snapshot must verify actual live DB identity and absence/presence plus audit/receipt counts. If present or inconclusive: no POST; reconcile history.
3. If absent and validated, supervised deployment of 6561 Go binary with Phase30 --plan, backup, execute, HTTP smoke gates, rollback proof. Currently TESTNET bin 6560; do not assume installed by this ZIP.
4. From Wallet Phase10 impl16.2, signed owner POST one time only: campaign `sctest1-pilot-01`, token `sctest1`, scope `public`, budget `2000000000000000000`, enabled false, no schedule. Expect HTTP 201 and fresh signed GET that returns persisted disabled state. Verify nonowner denied, no funding, activation or distribution.
5. If HTTP 503 repeats, correlate request_id to `owner campaign storage diagnostic 6561` and numeric SQLite extended code, then make a new evidence-driven repair; do not retry blindly, weaken proofs or increase timeout.

No closure of this functional milestone until steps 2-4 completed. Historical 82/18 unchanged.

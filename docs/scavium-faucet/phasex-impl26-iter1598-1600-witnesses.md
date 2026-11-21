# Impl26 iterations 1598-1600: additional PhaseX offline witnesses

These changes extend the individually executed offline evidence map from 23 to 26 of the 46 PhaseX contracts. They **do not** certify any contract for live operation, wallet/browser integration, EVM finality or multiprocess deployment.

- 1598 / PX2.2: `httpapi` unauthorized admin bearer cases and not-found response.
- 1599 / PX4.4: `admin` registration review and atomic-store requirement.
- 1600 / PX3.5: `store/sqlite` disabled-token budget enforcement inside claim transaction.

Run `python3 scripts/verify-impl26-iter1600-new-witnesses-test.py` and `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local python3 scripts/verify-impl26-iter1461-contract-evidence.py --output /tmp/scavium-impl26-ledger.json` to verify exact Go JSON test lifecycles. The historical 1597 regression now checks a lower bound, so expanding the map does not break its original assertions. Do not treat this ledger as live acceptance. Full normal/race/transversal acceptance remains pending.

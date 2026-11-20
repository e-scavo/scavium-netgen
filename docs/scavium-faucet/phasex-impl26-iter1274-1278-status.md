# PhaseX impl26 iter1274-1278 — X.3 functional repairs

- **1274 (production):** `frontend/admin/admin.js` used `Number(tokDecimals.value||18)` and converted an explicit `0` to `18`. Preserve explicit zero for ERC20 create and update; blank continues to use legacy 18. A focused frontend regression reads the actual JS asset.
- **1275 (production):** explicit `SCAVIUM_FAUCET_TOKENS_JSON=[]` and `null` silently fell back to the native token. Reject empty explicitly supplied catalogs in `FromEnv`; preserve fallback only when the setting is absent. Focused negative tests reproduced the defect before the fix.
- **1276:** `config`, `frontend`, `faucet`, `httpapi` full package tests with `-race` PASS.
- **1277:** Node VM runs the actual admin JS to test create/update with zero decimals, blank default and six decimals. PASS. General Go compilation PASS.
- **1278:** consolidated verifier and cumulative package. No live EVM, wallet/browser integration, or SIGKILL during production COMMIT. The earlier SQLite 893/893 race certification was not rerun against this revision. No claim of full X.3 certification.

## Open scope

Historical global completion estimate: 82% implemented / 18% remaining (not measured coverage). Focused contract evidence remains 34/46; 12 unmapped and 0/46 fully certified. Remaining: full X.1–X.7 acceptance, production commit interruption, external integrations, and complete regression on the next consolidated baseline. **Do not apply yet**; retain as cumulative checkpoint relative to baseline 1050.

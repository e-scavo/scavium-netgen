# Handoff Impl26 / PhaseX — 6566

**Estado:** Endpoint firmado de conciliación por hash implementado en DEV desde la base 6565. No modifica POST 6564 ni la lógica canónica 6565. Ninguna operación financiera real ejecutada.

API final: `GET /api/v1/wallet/campaigns/{id}/funding/deposits/{tx_hash}?owner_address=...&wallet_challenge_id=...&wallet_signature=...&asset=erc20|scv`. Alias `/api/v1/faucet/wallet/campaigns/...`. Owner challenge se consume. Responde 200 con `status=credited|not_credited` y `credited_amount_wei`, 400 inválido, 401 proof, 404 owner ajeno, 409 `funding_deposit_attribution_conflict`, 503 almacenamiento no autoritativo. **Consultar contrato completo** `SCAVIUM_Faucet_Impl26_WALLET_RECONCILIATION_Corte6566.md`.

**Transacción original de piloto:** `0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122`, 2 SCTEST1 transferidos; ledger 0 al último reporte del operador; Wallet journal `confirmed`/`submittedUnknown`. Primera aceptación futura debe ser **GET signed `not_credited` en TESTNET 6566**. No repetir transferencia, no acreditar, activar ni reclamar sin autorización explícita. Si ya aparece `credited`, conciliar sin POST.

**Próximo:** aplicar incremental en DEV, ejecutar script focal y verifier; sólo con autorización separada plan/execute Phase30; luego Wallet impl21.3 ejecuta GET con nuevo challenge. Estado X.5 histórico 82% sin recálculo. La financiación SCV y reclamaciones se mantienen pendientes.

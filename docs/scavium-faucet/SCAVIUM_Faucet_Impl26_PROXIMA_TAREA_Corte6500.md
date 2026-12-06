# PRÓXIMA TAREA — Implementación 26 después de 6500

**Base efectiva DEV 6495 confirmada aplicada.** Nuevo delta 6496–6500 sobre 6495, no aplicado hasta confirmación expresa; TESTNET último código verificado 6488.24. Siguiente iteración principal **6501**. Regla normativa `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`.

1. Aplicar 6496–6500 en DEV sobre 6495 y ejecutar `bash scripts/check-impl26-functional-6496-6500.sh` + `make clean && make build`; suites integrales y race diferidas.
2. Para cierre PX5.2, diseñar despliegue controlado Phase30 con backup/rollback y posteriormente verificar **el pago histórico**, sin nuevo claim. Primero `--external` del script 6499 desde una red ajena a la whitelist admin (PX5.1); luego `--vps` desde Faucet con SQLite y RPC privado (PX5.2), y navegador real Wallet/CAPTCHA/manualmente, historial y resume. No mezclar pruebas de confianza/vantage.
3. Para PX6.1, habilitar un segundo nodo/operador verdaderamente independiente. Usar `FAUCET_ACCEPTANCE_RPC_URL` y `FAUCET_ACCEPTANCE_SECONDARY_RPC_URL` sin exponer direcciones privadas, ejecutar `python3 scripts/accept-impl26-px61-qbft-6500.py` en entorno confiable y después el verificador de pago dual RPC. El resultado `PASS` solo verifica coincidencia observable; independencia real y criterio de finalidad QBFT requieren evidencia externa adicional. No alterar emisor/rebroadcast.
4. Continuar en paralelo PX1 (copia SQLite legacy, 069–101 y restore), PX5.3 (dos custodios/hardware y promoción/revocación autorizada), PX5.4 (failover real supervisado sin nuevos fondos), PX5.5 (integrales/race solo cuando operador lo acuerde). Ante bloqueos externos, desarrollar otros cierres generales autónomos, sin volver al hardening marginal.
5. Mantener ZIP incremental diferencial acumulativo desde la última base **aplicada**, numeración principal 6501+, auditoría append-only, SHA256 e INTEGRIDAD, matriz, y tres archivos de continuidad. Hitos generales nuevos cerrados 0. Global histórico 82%/18%; X.5 no calculable con ponderación actual.

**Decisión hoy:** APLICAR en DEV el corte 6496–6500. No desplegar en TESTNET sin QA local del operador y plan de migración seguro.

# Handoff — Faucet 6564.1 / Wallet Phase10 impl19
Fecha: 2026-12-10.

## Implementado hasta 6564 (código productivo inalterado en 6564.1)
1. GET firmado owner funding incluye `deposit_policy` fiable: Chain ID, contrato, receptor SCV/ERC20, confirmaciones y caducidad/revisión.
2. GET público `/api/v1/campaigns/compatibility` permite preflight de par token/campaña sin divulgar datos privados.
3. POST de depósitos admite policy_revision/expiry y valida evidencia canónica independientemente.
4. No migraciones nuevas. DEV user informó pruebas Go focales PASS con timeout 180s.

## Correctivo 6564.1
- Única diferencia detectada contra 6564 original: tres timeouts de runner Go `120s -> 180s` en `scripts/check-impl26-functional-6564.sh`.
- Verificador original falla por SHA, no por syscall EXDEV; sin modificaciones a los .py por usuario.
- El archivo de runner 180s se preserva byte a byte; su antecedente 120s y el verificador original se archivan.
- El manifiesto 6564 no se modifica. El 6564.1 verifica SHA estrictos y reconstruye corte original 6564 con auditoría histórica.
- Nuevo runner `scripts/check-impl26-functional-6564-1.sh`, ajustar timeout **sin tocar archivos**:
  `GO_TEST_TIMEOUT=240s bash scripts/check-impl26-functional-6564-1.sh` (por defecto 180s).
- TESTNET continúa con binario Faucet 6563, NO se desplegó 6564/6564.1.
- Campaña `sctest1-pilot-1` deshabilitada y sin depósitos hasta la última lectura; no se efectuaron operaciones on-chain.
- No requiere cambio Wallet API. No se autorizan depósitos, reclamos, activación ni transferencia.

## Siguiente aceptación
- Aplicar ZIP incremental 6564.1 sobre ZIP completo 6564 del operador y ejecutar runner de 6564.1.
- Si PASS, cerrar corrección de SHA y preparar Phase30 de backend 6564 para test Wallet impl19.
- Mantener controles de financiación y autorizaciones financieras por separado.

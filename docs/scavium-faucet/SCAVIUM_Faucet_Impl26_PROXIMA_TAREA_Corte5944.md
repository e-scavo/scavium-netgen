# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5944

**Última base APLICADA 5822; acumulativo GENERADO 5823-5944 NO aplicado; siguiente iteración 5945.** Mantener nomenclatura y acumulación, auditoría append-only y tres documentos de continuidad por corte.

## Pendientes técnicos sin dependencia externa

1. Investigar con RED reproducible otras recuperaciones keyed y reconciliación/claims en fallos de auditoría, versiones y estados persistidos. Preservar semántica de recibos históricos y reversión de mutaciones.
2. Reforzar proof-IP/adaptadores internos solo con contratos claros; no suponer confianza de XFF ni modificar arbitrariamente modelo de proxy.
3. Verificar límites de bloqueos IPv6 históricos y rendimiento del índice parcial 071 en escenarios mayores; el plan focal PASS no equivale a benchmark productivo.
4. Focal de finality/reorg/receipt canónico simulado, sin llamar aceptación RPC externa.

## Dependencias externas y validaciones diferidas

PX1 snapshots y migraciones 069/070/071 con datos reales; PX5.1 firewall/XFF/roles; PX5.2 Flutter Wallet Web/Android y E2E; PX5.3 custodia/rotación Ed25519 independiente; PX5.4/PX6.1 RPC EVM externo/finality. SQLite integral concluyente, race general y E2E prolongados **siempre diferidos por acuerdo**. Histórico 82% global, 18% pendiente, X.5 sin ponderación. **NO APLICAR TODAVIA**.

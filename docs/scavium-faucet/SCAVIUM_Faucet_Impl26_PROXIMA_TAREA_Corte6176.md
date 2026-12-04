# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6176

**Último aplicado confirmado 6143; último generado 6144–6176 no confirmado aplicado. Próxima iteración 6177.** Próximo ZIP acumulativo 6144–N desde 6143 si no confirma 6176. Si confirma, 6177–N desde 6176. Mantener todos los archivos previos y auditoría append-only.

## Pendientes autónomos prioritarios

1. Probar recuperación por cancelación de journal/reconciliation con transacciones y snapshots, límites de claim/resolution, sintetizar fallos en los escenarios no cubiertos por 6163/6176; multiplicar pruebas acotadas RED/GREEN.
2. Revisar backfill histórico sin perder evidencia: herramienta CLI implementada y testada sintéticamente, pero falta operarla sobre copia real con backup, inspección de lineage/canonical IP. Nunca autoejecutar durante Open.
3. Revisar reparación `ALTER TABLE ADD COLUMN` para otras variantes legítimas de DEFAULT/CHECK como `NULL`, `DEFAULT` numérico con signos y comillas, sin asumir parser SQL universal; mantener cambios limitados y RED verdadero.
4. Reforzar RPC inspector/canonical receipt/reorg/finality con fallos simulados bien tipados, sin EVM externa.
5. Proof-IP / límites de confianza proxy y XFF / IPv6 / adaptadores y E2E focal; sin confundir con despliegue real.

## Requiere usuario o está diferido

PX1 upgrade real 069–101 backup/restore; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter/captcha/proof-IP/adapters/E2E y eventual backfill en DB real; PX5.3 custodios Ed25519 separados y rotación/hardware; PX5.4/PX6.1 EVM real/reorg/finality; PX5.5 SQLite integral/race general/E2E largos **DIFERIDOS por acuerdo**. Cross extensa del 6173 terminó por timeout tras 4 PASS; no considerar completa. Global 82%/18%, X.5 sin pesos auditados, ninguno general cerrado.

Recomendación de este corte: **APLICAR** acumulativo 6144–6176 sobre 6143, haciendo backup SQLite antes del primer arranque; NO ejecutar backfill hasta contar con copia y decisión operativa consciente. Retomar código de rama del último ZIP aplicado/generado, sin excluir cambios históricos.

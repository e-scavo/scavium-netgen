# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6260

**Último aplicado confirmado 6143, último generado 6144–6260 NO confirmado aplicado.** Próxima iteración 6261; si usuario aplica 6260 generar 6261-N desde 6260; de lo contrario continuar 6144-N desde 6143. Mantener código, manifiesto, auditoría y documentos históricos sin perder nada.

## Pendientes autónomos prioritarios

1. Revisar semántica y linaje de inspección ACK para reservas versionadas vs legacy y límites de post-commit/recovery con pruebas RED→GREEN; evitar rechazar historias legítimas. Contención multiproceso focal sintética, NO suite general.
2. Drift de tablas críticas fuera de abuso 003, especialmente journal/transactions/reconciliation/confirmations. Compatibilidad con DDL legacy y restricciones legítimas; no imponer hash general de SQL.
3. Revisar integridad de mantenimiento ante modificación concurrente de IDs existentes; `through-id` NO constituye snapshot y se requiere ventana exclusiva/copia para operación real. No ejecutar backfill automáticamente.
4. Faltan PX1 upgrade real 069–101 con backup/restore/rollback; PX5.1 firewall/proxy/XFF/roles desplegados; PX5.2 Flutter/captcha/proof-IP/adapters y E2E; PX5.3 custodia Ed25519 independiente/rotación; PX5.4 y PX6.1 RPC real/reorg/finality; PX5.5 integrales/race/E2E largos diferidos.

Global histórico 82% / 18%. PX5/X.5 y hitos individuales sin denominador ponderado, ninguno cerrado 100%. **APLICAR** paquete 6260 sobre 6143 con backup previo; no solicitar todavía tests integrales ni mantenimiento productivo.

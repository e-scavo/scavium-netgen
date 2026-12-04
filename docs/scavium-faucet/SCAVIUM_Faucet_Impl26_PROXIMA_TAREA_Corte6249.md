# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6249

**Último aplicado confirmado 6143; último generado 6144–6249 no confirmado aplicado. Próxima iteración 6250.** Si aplicado 6249, producir 6250-N desde 6249; de lo contrario continuar acumulando 6144-N desde 6143.

## Autónomos siguientes

1. Revisar journal, reconciliación y linaje de ACK/cancelación/commit con tests sintéticos RED→GREEN y contención focal multiproceso; no lanzar suite general.
2. Verificar límites de deriva en tablas críticas distintas de `abuse_signals`, especialmente restricciones de historial/confirmaciones. Distinguir equivalencias benignas; no imponer hash global de DDL legacy.
3. Evaluar que nuevas guardas de schema 003 no rechacen actualizaciones legítimas en copias reales, con tratamiento explícito de UNIQUE/FK/CHECK adicionales; validar migración 069–101 y rollback en DB real del usuario. Dependencia externa.
4. Mantenimiento IP histórico en copia consistente: preview, apply `--through-id` acotado y `--check-normalized` con ventana exclusiva y backup. No ejecutar automáticamente en Open. Persisten IP inválidas sin cambio.
5. Proxy/firewall/XFF/roles/proof-IP/IPv6 en infraestructura real, Flutter Web/Android/captcha/adapters/E2E, custodia Ed25519, RPC EVM/reorg/finality reales: dependencias externas.

Global histórico 82%/18%; X.5 y porcentajes por hito sin ponderación auditada. PX1, PX5.1–PX5.5, PX6.1 no cerrados general. Suites SQLite integral, race general, go test ./... y E2E largos diferidos. **APLICAR** recomendado sobre 6143 con backup previo; no solicitar todavía tests integrales ni backfill de producción.

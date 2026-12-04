# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6237

**Último aplicado confirmado 6143. Último generado acumulativo 6144–6237 NO confirmado aplicado. Próxima iteración 6238.** Si confirma 6237, siguiente diferencial 6238–N; de lo contrario continuar 6144–N. No reiniciar numeración.

## Pendientes autónomos prioritarios

1. Journal/reconciliación/linaje: revisar sucesores y doble ACK con fallos de persistencia/commit/cancelación y contención focal multiproceso en pruebas RED→GREEN sin suites largas; los tests ACK seleccionados actuales pasaron pero no certifican todas las rutas.
2. Schema drift más allá de migración 003 y guardas seleccionadas (CHECK, DEFAULT y constraints): ampliar gradualmente con compatibilidad legacy y casos reales, sin hashes globales que bloqueen equivalencias benignas. `Open` ahora falla ante índices/ID/columnas 003 alterados; no verifica todas las tablas.
3. Antifraude IP: validación operacional en copia consistente de SQLite real, preview, apply acotado y postcheck `--check-normalized --through-id`, con ventana exclusiva y backup. Valores IP inválidos siguen intactos. Evaluar preservación de pruebas de linaje en escrituras externas y del registro operativo.
4. Proxy/XFF/roles/proof-IP/adapters: pruebas sintéticas pendientes de límites IPv6/legacy y cadena confiada; despliegue firewall/proxy real bloqueado hasta entorno del usuario.
5. RPC/reorg/finality: fallos tipados y recuperación simulada; RPC EVM real/finality/reorg real requieren pruebas del usuario.

## Dependencias externas y pruebas diferidas

PX1: upgrade real 069–101 en copia SQLite y backup/restore/rollback. PX5.1: proxy/firewall/XFF/roles productivos. PX5.2: Flutter Web/Android/captcha/proof-IP/E2E y mantenimiento IP en copia. PX5.3: custodios Ed25519 independientes y rotación/hardware. PX5.4: RPC EVM real. PX5.5: SQLite integral/race/E2E largos diferidos. PX6.1: reorg/finality reales. Transversales: multiproceso sostenido, journal/lineage, drift fuera de controles nuevos. Global histórico 82%/18%; X.5 y porcentajes individuales no calculables sin ponderación; cero hitos generales 100%.

**Decisión de este corte: APLICAR** 6144–6237 directamente sobre 6143, backup consistente antes de primer arranque, sin ejecutar backfill productivo ni suites integrales todavía.

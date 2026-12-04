# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6329

**Base aplicada 6143; generado 6144-6329 no confirmado aplicado. Proximo numero 6330.** No perder ninguno de los cambios acumulados desde 6144 ni modificar documentos historicos. Mantener auditoria append-only, pruebas focales, ZIP 6144-N salvo aplicacion confirmada.

## Pendientes autonomos priorizados

1. **ACK/reconciliacion**: continuar contraste de identidad de transacciones y journal en el mismo snapshot; revisar verificaciones durante ACK writer y recovery ante cancelacion con tests RED-GREEN, preservando compatibilidad legacy. El corte 6329 solo asegura rowid positivo del recibo, no autenticidad ante control completo SQLite.
2. **IP/mantenimiento**: comprobar invarianza de datos en escenarios de contencion sintetica y reanudacion con dos procesos/varias conexiones, y asegurar rollback ante trigger. El corte 6329 revalida `sqlite_sequence` por pagina y tipo de evidencia, pero NO da snapshot multi-pagina ni autoriza backfill productivo.
3. **Esquemas historicos y proof-IP**: revisar puntos de drift fuera de migracion 003 y escenarios IPv6/XFF/legado. Mantener compatibilidad; no imponer hashes de todos los schemas legacy.
4. **RPC/reorg/finality**: reforzar inspectores con fallos simulados bien tipados, canonical receipt y recuperacion. EVM real y hardware requieren al usuario.

## Pendientes y bloqueos externos

PX1 upgrade real 069-101 en copia con backup/rollback/restore; PX5.1 despliegue proxy/firewall/XFF/roles; PX5.2 Flutter Web/Android/captcha/proof-IP/E2E y backfill en copia bajo ventana exclusiva; PX5.3 independencia custodios Ed25519/rotacion/hardware; PX5.4 y PX6.1 RPC/reorg/finality reales; PX5.5 suites integrales SQLite/race/E2E prolongadas DIFERIDAS. Transversal multiproceso sostenido, journal/lineage y drift residual.

**Global 82% / pendiente 18%, X.5 sin ponderacion, sin hitos generales cerrados.** Validaciones de corte 6329: RED->GREEN 10 subcasos, regresiones seleccionadas x2, vet y builds PASS; sin suites integrales ni pruebas del usuario. **NO APLICAR TODAVIA:** continuar acumulando desde 6143, siguiente 6330.

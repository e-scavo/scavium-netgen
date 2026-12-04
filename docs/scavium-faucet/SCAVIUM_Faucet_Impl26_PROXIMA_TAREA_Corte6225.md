# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6225

**Base aplicada confirmada: 6143. Último ZIP diferencial acumulativo: 6144–6225, no confirmado aplicado. Próxima iteración 6226.** Si aplica 6225, iniciar 6226–N; de otro modo acumulativo 6144–N. Auditar datos reales solo bajo autorización/backup y pruebas integrales diferidas.

## Pendientes autónomos priorizados

1. Reconciliación y journal/linaje: tests RED/GREEN para fallos de persistencia, recuperación tras commit/cancelación, doble ACK, validación de sucesor y contención focal multiproceso, sin ejecutar suites largas.
2. Migraciones/guardas SQLite no cubiertas: deriva histórica de CHECK, índices y constraints de otras tablas. Ampliar gradualmente sin imponer hashes globales que bloqueen legacy válidos. El preflight de IP no reemplaza `integrity_check` ni backup.
3. Antifraude IP: datos invalidos/IPv6 legacy y contador canónico antes de backfill; verificar plan real con `--preview --through-id`, luego `--apply --through-id --backup-confirmed` sobre copia consistente en ventana exclusiva; decidir si conviene automatizar verificación de conteos post-escritura, sin mutación implícita.
4. Proxy/XFF/roles y proof-IP/adapters: límites de confianza, IPv6/legacy y casos sintéticos; despliegue firewall/proxy real bloqueado hasta entorno del usuario.
5. RPC/reorg/finality: fallos simulados bien tipados, canonical receipt, recuperación; EVM RPC real y reorg real requieren pruebas del usuario.

## Pendientes externos/diferidos por acuerdo

PX1: upgrade 069–101 en copia DB real, backup/restore/rollback. PX5.1: proxy/firewall/XFF/roles reales. PX5.2: Flutter Web/Android/captcha/proof-IP/adapters/E2E y backfill real en copia. PX5.3: Ed25519 aprobación independiente/rotación/hardware. PX5.4/PX6.1: RPC EVM/reorg/finality reales. PX5.5: integrales SQLite/race/E2E largos diferidos. Transversal: multiproceso sostenido, journal/lineage, drift fuera de migración 003. Global 82%/18%; X.5 y porcentajes por hito sin denominador auditado; ninguno 100%.

**Recomendación de este corte: APLICAR** 6144–6225 directamente sobre 6143, conservando copia consistente SQLite antes de arrancar; no ejecutar mantenimiento real ni integrales todavía.

# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6163

**ÚLTIMA BASE APLICADA CONFIRMADA: ZIP completo 6143 proporcionado por el usuario, con sus correcciones 6143.1–6143.6.** El paquete 6144–6152 previo fue generado, pero **NO existe confirmación de aplicación**; por eso el presente diferencial es **6144–6163 acumulativo directamente desde 6143** e incluye el contenido completo del 6152. No aplicar el 6152 por separado si se aplica este ZIP. **Último generado: 6163; próximo: 6164.** Si el usuario confirma aplicado 6163, cambiar la base a 6163; en caso contrario seguir produciendo 6144–N acumulativo desde el mismo ZIP 6143.

## Cambios reales de 6153–6163 (además de 6144–6152 ya incluido)

- **6153 RED / 6154 GREEN:** pruebas de cuatro triggers históricos 021–068 manipulados con el mismo nombre pero SQL no-op. Cuatro fallos RED reproducidos. Nueva comprobación de **32 triggers históricos** de seguridad de payout firmado, recibos administrativos, política, revocaciones y snapshots, por DDL tokenizado de migraciones embebidas contra `sqlite_master`. Incluye migraciones con varias sentencias/triggers (048, 051, 057 y 058). Migrate/Open falla ante drift, no autorrepara histórico ni altera migrations SQL.
- **6155:** test del extractor SQL de múltiples triggers, comentarios, literales falsos y `CASE ... END`: PASS x2.
- **6156 RED / 6157 GREEN:** tres subcasos RED (índice único de reconciliación 018 ausente, reemplazo por no-único o columnas distintas); verificación explícita de DDL del índice `uq_reconciliation_review_actions_once` en `Migrate` y prueba GREEN x2.
- **6158:** validación de eliminación/reemplazo no-op para **los 32 triggers seleccionados**, cada uno, y reconstitución legítima de markers 018 y 024; formato equivalente admitido. PASS.
- **6159 RED / 6160 GREEN:** tres afirmaciones RED reales: variantes de IPv6 eludían agrupación de conteos de abuso, y las IPv4 mapeadas aumentaban falsamente IPs distintas. Nuevas escrituras de `abuse_signals` y consultas de IP se canonicalizan. Para filtros con IP literal antigua divergente se conserva ruta de búsqueda exacta adicional, sin broad scan ni manipulación de datos previos. GREEN x2.
- **6161:** test de compatibilidad con filas antiguas no canónicas para coincidencia literal y `EXPLAIN QUERY PLAN` de índice IP; PASS. **No se corrigen por arte de magia todas las variantes IPv6 almacenadas antes de 6160**; backfill histórico requiere estrategia separada.
- **6162–6163:** regresiones SQLite focales x2, pruebas cruzadas IP/abuso/faucet/HTTP/admin/app, `go vet` y `go build` PASS. Sin SQLite/race integral.

**Iteraciones con cambios reales de código o tests:** nueve (6153–6161). **Dos pasadas finales de QA:** 6162 y 6163 (sin presentarlas como cambios funcionales). **Ciclos RED/GREEN observados:** tres, diez afirmaciones/subcasos fallidos antes del correctivo (4+3+3) y resueltos. Los resultados detallados figuran en `VALIDACIONES_Corte6163.log` y `EVIDENCIA_Corte6163.log`. El paquete conserva los cuatro tests y dos componentes Go del corte 6152, el audit append-only y todos los documentos anteriores.

**Cambios productivos nuevos:** `sqlite/store.go` (encadenamiento de guardas, IP), `migration_legacy_guards_iter6154.go`, `migration_reconciliation_index_iter6157.go`, `abuse_ip_canonical_iter6160.go`. Sin nuevas migraciones (máxima 101), sin borrar ni renombrar archivos.

## Estado y límites

Global histórico **82% → 82% (+0 puntos)**; pendiente 18%. PX5/X.5, estado funcional granular y porcentajes individuales no tienen ponderación auditada, **no inventar %**. Ningún hito general queda 100% cerrado. Subbloques de drift SQL crítico y de identidad IP de nuevas señales cerrados **solo a nivel de pruebas focales**.

- PX1: falta upgrade real 069–101 y backup/rollback/restore comprobado sobre copia SQLite del usuario; drift en esquemas fuera de inventario no auditado.
- PX5.1: falta desplegar proxy/firewall, verificar XFF y roles en infraestructura real.
- PX5.2: Flutter Web/Android, captcha, proof-IP/adapters y E2E; pendiente tratamiento planificado de IPv6 antigua no-canónica en eventos previos.
- PX5.3: custodios/aprobadores Ed25519 operativamente independientes y rotación real.
- PX5.4: RPC EVM real, cortes de transporte e identidad de cadena.
- PX5.5: SQLite integral/race/E2E prolongados diferidos por acuerdo del usuario.
- PX6.1: reorg/finality con cadena real.
- Transversal: linaje/journal/reconciliación legacy fuera del inventario, contención multiproceso sostenida y crash/cancel recovery.

**APLICAR** incremental acumulativo 6144–6163 sobre el **6143** aplicado, sin aplicar primero 6152. Respaldar SQLite antes de reiniciar: los nuevos checks pueden rechazar DDL histórico alterado. Inspeccionar evidencia y schema divergente antes de cualquier intervención; no reconstruir tablas a ciegas. No pedir pruebas integrales generales todavía, el usuario decide su ejecución posterior. Conserva resultados de 6152 y entrega reconstruible verificable mediante manifiesto/SHA256.

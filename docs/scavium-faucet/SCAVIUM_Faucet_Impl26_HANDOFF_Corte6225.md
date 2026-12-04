# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6225

**BASE EFECTIVAMENTE APLICADA CONFIRMADA: ZIP COMPLETO 6143** (incluye 6143.1–6143.6). Último estado generado: **ZIP diferencial acumulativo 6144–6225**, aplicación NO confirmada. Incluye íntegramente los cortes intermedios 6152, 6163, 6176, 6188, 6200, 6215. Próxima iteración **6226**. Si usuario confirma aplicación del 6225, próximo ZIP 6226–N desde 6225; si no confirma, continuar acumulando 6144–N sobre 6143. No renumerar. Auditoría append-only, tres documentos originales por corte, manifest, diff, SHA256 y reconstrucción independiente.

## Iteraciones verificadas 6216–6225

- **6216 RED real**: API `NormalizeLegacyAbuseSignalIPsThrough` inexistente; un apply no podía compartir el high-water `through-id` de un preview. Test CLI RED funcional por `--through-id` no admitido.
- **6217 GREEN x2**: escritor SQL con límite `id<=throughID`, paginación y `Complete` al alcanzar el high-water; autorización CLI `--apply --backup-confirmed --through-id` opt-in, conserva modo anterior sin límite. Test valida que filas insertadas después de preview queden intactas.
- **6218 RED real**: tres índices 003 con colación NOCASE/RTRIM o DESC eran aceptados como equivalentes, pese a alterar semántica/rendimiento de consultas.
- **6219 RED real**: tabla `abuse_signals` reconstruida sin AUTOINCREMENT pasaba verificación pese al riesgo de reutilizar ID máximo. **GREEN x2 6219**: comprobar `coll=BINARY`, `desc=0` mediante PRAGMA y DDL de ID `INTEGER PRIMARY KEY AUTOINCREMENT` mediante tokenizer lexical 6148/6132.
- **6220 RED funcional → GREEN x2**: apply no informaba resumen final / estado incompleto por max-pages ni through-id en logs. Ahora reporta totales, cursor, complete y bound (si fue especificado).
- **6221 GREEN x2**: DDL con ID entrecomillado y comentarios cosméticos aceptado, AUTOINCREMENT simulado solo en comentario rechazado. Índices BINARY ASC equivalentes aceptados.
- **6222**: regresión focal SQLite/ACK/abuso PASS x2, pero CLI histórico 6209 FAIL x2 por contrato obsoleto que exigía rechazar apply con high-water.
- **6223**: test 6209 ajustado al contrato explícito manteniendo rechazo de apply sin confirmación backup; regresión SQLite/CLI/IP/abuso seleccionada PASS x2.
- **6224**: regresión IP/proxy/abuso/ACK/lineage seleccionada PASS x2; go vet (4 paquetes), go build faucet y CLI PASS.
- **6225**: auditoría append-only, tres archivos de continuidad, manifiesto, diff, CRC, SHA256 y reconstrucción independiente desde 6143.

## Estado y límites

Global histórico **82% → 82% (+0pp)**, 18% pendiente. PX5/X.5 sin ponderación numérica auditada; ningún hito general declarado 100% cerrado. Subbloques sintéticos cerrados en este corte: aplicación IP delimitada por high-water; guardas físicas de colación/orden e ID AUTOINCREMENT; resumen verificable de mantenimiento. `--through-id` estabiliza **altas nuevas con IDs superiores**, no congela UPDATE/DELETE a registros anteriores ni ofrece aislamiento multiproceso entre páginas. El mantenimiento requiere **backup y ventana exclusiva**. No correr sobre la base real antes de validación operacional en copia. Migraciones SQL 001–101 intactas.

PX1: upgrade real 069–101 en copia SQLite, backup/rollback. PX5.1: proxy/firewall/XFF/roles desplegados. PX5.2: Flutter Web/Android/captcha/proof-IP/adapters/E2E y mantenimiento en copia. PX5.3: custodios Ed25519 externos y rotación. PX5.4: RPC EVM real/fallos. PX5.5: SQLite integral/race/E2E largos diferidos. PX6.1: reorg/finality real. Transversal: linaje/journal, contención sostenida y drift SQL restante.

**DECISIÓN RECOMENDADA: APLICAR** 6144–6225 directamente sobre 6143, con backup SQLite consistente antes del primer arranque. No ejecutar backfill operativo todavía. No solicitar pruebas integrales en este corte.

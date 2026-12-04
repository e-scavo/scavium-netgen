# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6215

**BASE EFECTIVAMENTE APLICADA CONFIRMADA: ZIP COMPLETO 6143** (incluye 6143.1–6143.6). Último estado generado: **6144–6215 acumulativo desde 6143**, no asumir aplicado. Cortes 6152/6163/6176/6188/6200 conservados. Próxima iteración **6216**. Si usuario confirma aplicación del 6215, el próximo diferencial será 6216–N desde 6215; si no confirma, continuar acumulando 6144–N desde 6143. Mantener auditoría append-only, tres documentos de continuidad, manifiesto, DIFF y SHA256.

## Iteraciones REALES 6201–6215

1. **6201 RED**: cinco modos de manipular `idx_abuse_signals_remote_ip` (DROP, otra columna, índice parcial, UNIQUE, compuesto), y ausencia de `kind`, pasaban `--verify-only` con marcador 003 existente. Test de DDL equivalente con comillas/espacios fue positivo.
2. **6202 / 6203**: comprobación física de índice y de las diez columnas de destino definidas en migración 003. 6202 aún dejó RED por `kind`; **6203 GREEN x2**. Verifica tipos/nullability/PK y permite columnas adicionales.
3. **6204 RED**: otros cinco índices históricos de abuso podían faltar o alterarse conservando marker y algunos el mismo nombre. **6205 GREEN x2**: comprobación de seis índices originales mediante PRAGMA (claves, UNIQUE, parcial), sin comparación cosmética de SQL.
4. **6206 RED funcional**: `--preview` de varias páginas contabilizaba nuevas señales creadas después de la primera página. **6207/6208 GREEN x2**: high-water fijado por ejecución; `through-id` visible, preview truncado por `id<=through-id`; comprobación vacía, cancelación, y corrección de un test histórico que esperaba una página extra (ahora el cursor puede informar completion en el límite exacto).
5. **6209 RED funcional**: no podía reanudarse `--preview` con el mismo `through-id` de una invocación previa. **6210 GREEN x2**: `--through-id` exclusivamente en vista previa, rechazo en verify/apply y valores negativos.
6. **6211**: SQLite/ACK/migration/abuso focal x2 PASS; intento de tanda cruzada con patrón demasiado amplio **timeout/incompleto**, no contar como PASS. **6212**: mantenimiento/IP/abuso seleccionados x2 PASS. **6213**: `go vet` cuatro paquetes y build faucet/CLI PASS. **6214–6215**: auditoría, documentos y reconstrucción del ZIP.

## Estado y límites

**Global histórico 82% → 82% (+0pp), 18% pendiente**. PX5/X.5 y cada hito general sin ponderación numérica auditada, no inventar %. **Ningún hito general 100% cerrado.** Subbloques sintéticos cerrados: preflight físico de destino/índices 003 y preview con high-water/reanudación. Los checks no certifican toda la DB, solo esquema destino/guardas seleccionadas. `through-id` estabiliza el límite de filas nuevas, NO es snapshot de cambios o eliminaciones a IDs anteriores. El CLI no ejecuta backfill automáticamente. Concurrencia real, restauración y DB usuario no verificadas.

**PX1:** DB real upgrade 069–101 + backup/restore/rollback. **PX5.1:** proxy/firewall/XFF/roles reales. **PX5.2:** Flutter Web/Android/captcha/proof-IP/adapters/E2E, backfill real en copia y ventana. **PX5.3:** custodios Ed25519 independientes, rotación y hardware. **PX5.4:** RPC EVM real y fallos reales. **PX5.5:** integrales SQLite/race/E2E diferidas. **PX6.1:** reorg/finality real. **Transversal:** journal/lineage, multiproceso sostenido, registros inválidos, drift residual. No se modificaron migraciones SQL 001–101.

**DECISIÓN: APLICAR** nuevo 6144–6215 directamente sobre 6143 con backup SQLite consistente antes del primer arranque. No ejecutar backfill operativo aún. Suites largas diferidas por acuerdo. Revisar VALIDACIONES/EVIDENCIA y MANTENIMIENTO_IP_Corte6215.

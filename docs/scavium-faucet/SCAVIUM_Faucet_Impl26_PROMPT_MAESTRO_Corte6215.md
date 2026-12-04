# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6215

**BASE CONFIRMADA APLICADA: 6143. Último diferencial generado: 6144–6215 acumulativo NO confirmado aplicado. Próxima iteración: 6216.** Si usuario aplica 6215, nuevo incremental 6216–N; si no, continuar 6144–N sobre 6143. Preservar todos los cortes 6152/6163/6176/6188/6200/6215, mantener auditoría APPEND ONLY, documentos originales exactos por corte, manifest SHA256 y prueba de reconstrucción de ZIP sobre 6143.

## Protocolo

Implementar ciclos reales con tests RED/GREEN y revisión; no editar migraciones 001–101; no ejecutar suites integrales SQLite/race general/E2E largos por acuerdo; sí tests focalizados, vet, build. No confundir test sintético con DB/EVM/proxy/hardware/Flutter reales.

## Implementación real 6201–6215

- 6201–6203: seis casos RED de guardas mantenimiento (`idx_abuse_signals_remote_ip` y columna `kind`), GREEN x2 luego de verificación física por PRAGMA y de columnas de `abuse_signals`. Fallo remanente en primera corrección 6202, reparado en 6203.
- 6204–6205: cinco RED de otros índices 003, GREEN x2 tras cotejo de los seis índices embebidos con keys, `unique`, `partial`; SQL cosméticamente equivalente aceptado.
- 6206–6208: RED funcional de preview capturando nueva fila durante paginación; GREEN x2 con highwater por invocación, borde `complete` exacto, test histórico adaptado al nuevo contrato; preview sin modificación DB.
- 6209–6210: RED por `--through-id` inexistente, GREEN x2 con flag exclusivo de preview para reanudar límite fijo entre ejecuciones y validación de exclusión.
- 6211: focal SQLite/ACK PASS x2; intento cross amplio timeout/incompleto. 6212: mantenimiento/IP/abuso específicos PASS x2. 6213: vet cuatro paquetes, build faucet+CLI PASS. 6214–6215 docs/manifest/DIFF/ZIP/reconstrucción.

**Global 82%/18% sin cambio, +0pp; PX5/X.5 sin denominador ponderado auditado, cero hitos generales cerrados.** `--verify-only` verifica solo subconjunto: marcadores, guardas seleccionadas, destino 003 e índices; no equivale a integridad SQLite integral. Un high-water estabiliza nuevas inserciones para un preview, pero no congela updates/deletes entre transacciones. Backfill no ejecutado en DB real; exige backup consistente y ventana. Próximos pendientes en PROXIMA_TAREA_Corte6215.

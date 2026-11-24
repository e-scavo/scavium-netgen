# SCAVIUM Faucet impl26 - Handoff iter2344-2347

Base aplicada: 2242. ZIP diferencial acumulativo: 2243-2347. NO APLICAR todavia.

## Hitos
- 2344: limites validos 0,1,2,1000 preservan evidencia del unico journal pendiente.
- 2345: historial resuelto con cronologia imposible se rechaza aun con pagina acotada.
- 2346: firma pendiente corrupta se rechaza.
- 2347: contexto cancelado no devuelve evidencia parcial.
- Importante: SQLite impone idx_signed_attempts_single_unresolved. Una prueba inicialmente disenada para multiples pendientes fue corregida para respetar el esquema; no hubo bug productivo en esa restriccion.
- PASS: pruebas focalizadas normales y -race con regresiones de 2341-2343 y listado.
- Cambios: solo test nuevo, auditoria append-only y este handoff; sin cambios productivos.

## Proxima tarea 2348+
Medir snapshots con fixtures realistas sin violar indice unico, auditar paridad SQLite/in-memory, y priorizar aceptacion integrada X.1-X.7 y defectos productivos reproducibles. Mantener impl26, base 2242, ZIP acumulativo diferencial y auditoria append-only.

Avance historico 82% / pendiente 18%, no certificado.

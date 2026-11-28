# SCAVIUM Faucet — Impl26 — Handoff técnico — Corte 3888

Base aplicada 3616; incremental 3888 **NO aplicado**. El ZIP contiene cambios acumulados 3617–3888. No confundir con base integral.

Iter3883–3885: integración SQLite de liberación de barrera RPC → cierre → reinicio → reconciliación con fence, y rollback de liberación fallida, PASS x3. Iter3886: nueva regresión terminal de ACK tardío después de reconciliación confirmada, PASS x2. Iter3887: tres ACK tardíos consecutivos rechazados; focal `Test(Broadcast(3886|3883|3884|3880|3877)|Recovery2391To2394)` PASS x3, `go vet` SQLite PASS. No cambios productivos en 3886–3888.

Pendiente PX6.1: RPC/EVM externo, finality/reorg real, aceptación multiproceso integral; PX1.1/PX1.2 aceptación funcional; PX1.3 estabilidad de leases; X.5 medición/certificación; 46 E2E externos; SQLite integral y race general diferidos. Global 82% estimado, X.5 no medido. No aplicar todavía.


## Actualización acumulativa — Corte 3891 (2026-11-28)

- Base aplicada por usuario: **impl26 iter3616**. Último incremental acumulativo no aplicado: **iter3891**, relativo a 3616; no solicitar aplicación aún.
- Iter3889: integración real SQLite post-handoff con reorg canónico: bloquea reconciliación, conserva journal y luego confirma una vez al recuperar cadena válida. PASS -count=2.
- Iter3890: integración post-handoff con ChainID incorrecto: rechaza confirmación, restaura red y reconcilia una vez. Regresiones focales PASS -count=3; go vet SQLite PASS.
- Iter3891: auditoría y continuidad. Sin cambios productivos en este lote; son nuevas pruebas de integración.
- Pendientes PX6.1: aceptación multiproceso general y RPC/EVM real (finality/reorg); PX1.1/PX1.2: criterios y aceptación funcional integrada; PX1.3: estabilidad prolongada de leases y aceptación; X.5: medición y certificación; 46 E2E externos sin certificar. SQLite integral y race general **diferidos para ejecución local del usuario**.
- Progreso global **82% estimado**, 18% pendiente. X.5 sin porcentaje medido. No atribuir cierre general ni certificación externa.
- Próxima tarea: estudiar casos de reconciliación con cambios de evidencia entre procesos, y criterios verificables PX1.1/PX1.2/PX1.3; priorizar correcciones productivas sustentadas en defectos reproducibles.

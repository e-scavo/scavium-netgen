# SCAVIUM Faucet — Impl26 — Próxima tarea — Corte 3888

Continuar desde incremental acumulativo 3888 sobre base aplicada 3616. Prioridad: examinar transición operador reconciliado → ACK durable y escenarios multiproceso de pérdida de lease o reorg; buscar brecha **productiva concreta**, no sumar regresiones repetidas sin necesidad. Definir matriz verificable de aceptación PX1.1/PX1.2/PX1.3 y X.5 desde fuentes del repositorio. Iterar código, pruebas focales y auditoría. Conservar tres documentos de continuidad nuevos en cada ZIP. No ejecutar SQLite integral ni race general (usuario los hará localmente). No solicitar aplicación hasta hito general cerrado. Global 82% estimado, X.5 no medido, 46 E2E externos pendientes.


## Actualización acumulativa — Corte 3891 (2026-11-28)

- Base aplicada por usuario: **impl26 iter3616**. Último incremental acumulativo no aplicado: **iter3891**, relativo a 3616; no solicitar aplicación aún.
- Iter3889: integración real SQLite post-handoff con reorg canónico: bloquea reconciliación, conserva journal y luego confirma una vez al recuperar cadena válida. PASS -count=2.
- Iter3890: integración post-handoff con ChainID incorrecto: rechaza confirmación, restaura red y reconcilia una vez. Regresiones focales PASS -count=3; go vet SQLite PASS.
- Iter3891: auditoría y continuidad. Sin cambios productivos en este lote; son nuevas pruebas de integración.
- Pendientes PX6.1: aceptación multiproceso general y RPC/EVM real (finality/reorg); PX1.1/PX1.2: criterios y aceptación funcional integrada; PX1.3: estabilidad prolongada de leases y aceptación; X.5: medición y certificación; 46 E2E externos sin certificar. SQLite integral y race general **diferidos para ejecución local del usuario**.
- Progreso global **82% estimado**, 18% pendiente. X.5 sin porcentaje medido. No atribuir cierre general ni certificación externa.
- Próxima tarea: estudiar casos de reconciliación con cambios de evidencia entre procesos, y criterios verificables PX1.1/PX1.2/PX1.3; priorizar correcciones productivas sustentadas en defectos reproducibles.

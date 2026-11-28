# SCAVIUM Faucet — Impl26 — Prompt maestro autocontenido — Corte 3888

Continuar repo `scavium-netgen`, implementación 26 PhaseX, **base integral aplicada 3616** y **ZIP incremental acumulativo 3888 NO aplicado**. No solicitar aplicación hasta cerrar hito general. Leer auditoría `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` y continuidad histórica incluida en ZIP. Mantener ZIP acumulativo relativo a 3616, cambios de código + pruebas focales + documentación, iterar internamente antes de entrega. Diferir SQLite integral y race general para usuario; no declarar PASS.

Entorno Go 1.23.2 y dependencias offline del proyecto: `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos, GOTOOLCHAIN=local, GOMODCACHE offline; no descargar dependencias.

Progreso global estimado 82%, restante 18%; X.5 individual no medido; 46 E2E externos no certificados. PX6.1 abierto por certificación RPC/EVM real, reorg/finality y aceptación multiproceso general. PX1.1/PX1.2 aceptación integrada; PX1.3 leases prolongados; X.5 medición y certificación.


## Actualización acumulativa — Corte 3891 (2026-11-28)

- Base aplicada por usuario: **impl26 iter3616**. Último incremental acumulativo no aplicado: **iter3891**, relativo a 3616; no solicitar aplicación aún.
- Iter3889: integración real SQLite post-handoff con reorg canónico: bloquea reconciliación, conserva journal y luego confirma una vez al recuperar cadena válida. PASS -count=2.
- Iter3890: integración post-handoff con ChainID incorrecto: rechaza confirmación, restaura red y reconcilia una vez. Regresiones focales PASS -count=3; go vet SQLite PASS.
- Iter3891: auditoría y continuidad. Sin cambios productivos en este lote; son nuevas pruebas de integración.
- Pendientes PX6.1: aceptación multiproceso general y RPC/EVM real (finality/reorg); PX1.1/PX1.2: criterios y aceptación funcional integrada; PX1.3: estabilidad prolongada de leases y aceptación; X.5: medición y certificación; 46 E2E externos sin certificar. SQLite integral y race general **diferidos para ejecución local del usuario**.
- Progreso global **82% estimado**, 18% pendiente. X.5 sin porcentaje medido. No atribuir cierre general ni certificación externa.
- Próxima tarea: estudiar casos de reconciliación con cambios de evidencia entre procesos, y criterios verificables PX1.1/PX1.2/PX1.3; priorizar correcciones productivas sustentadas en defectos reproducibles.

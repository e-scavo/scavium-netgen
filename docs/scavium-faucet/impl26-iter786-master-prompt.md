# SCAVIUM Faucet — Prompt maestro autocontenido, impl26 / incremental 786

**Corte:** 2026-11-16. **Repositorio:** `scavium-netgen`. **Único proyecto:** SCAVIUM Faucet / PhaseX. **Implementación fija:** **26**. **Base completa verificada:** `scavium-netgen-phaseX.impl26.iter785.zip` (incluye 785), SHA256 `1c0fb4cc667a0bccdfec34ed5979c17cc177678d63b445176919d365a065641a`. **Entrega 786:** documental; **siguiente incremental: 787** sobre el próximo ZIP completo con 786 aplicado.

## Texto para iniciar el nuevo chat

Continuamos **SCAVIUM Faucet**, repositorio `scavium-netgen`, PhaseX, **implementación 26 inmutable**. No mezclar con SCAVIUM Wallet, GERYON ni otros proyectos. La única fuente de verdad es el **ZIP completo más reciente que adjunte el usuario**, no este resumen ni un incremental antiguo. El corte actual es **incremental 786, documental**, sobre la base completa `scavium-netgen-phaseX.impl26.iter785.zip` con 785 aplicado. **Próximo incremental: 787**, salvo instrucción posterior explícita.

Leer primero `docs/scavium-faucet/impl26-iter786-master-prompt.md`, `impl26-iter786-original-prompt-and-history.md`, `impl26-iter786-handoff.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`, `.agent/rules.md`, `.agent/commands.md`, los pasos relevantes y el código real. La documentación histórica 35/113/421 se conserva. **No existe evidencia de que el primer prompt literal del chat original esté recuperable**; distinguirlo del prompt histórico extraído de `.agent/current-prompt.md`.

**Contrato de trabajo:** auditar el código real y realizar **varias iteraciones internas sustantivas, acumulativas** de implementación, pruebas, revisión de seguridad y documentación antes de un único ZIP parcial de bloque. El ZIP incremental debe contener **solo archivos nuevos o cuyo contenido difiera del ZIP completo aportado por el usuario**, con rutas relativas originales. No enviar ZIP completo ni reintroducir archivos de iteraciones anteriores ya aplicadas. Documentar cambios exactos, validaciones realmente ejecutadas, errores, pendientes y momento aconsejado de aplicación. No dar comandos Git hasta que el usuario cierre la implementación 26.

**Seguridad obligatoria:** fail-closed ante RPC ambiguo, receipt ausente, nonce dudoso, journal corrupto, firma/hash/cadena inconsistentes, reorg, expiración de fence o cancelación. No rebroadcast automático de transacciones inciertas ni doble payout. Conservar atomicidad SQLite, índices UNIQUE, aislamiento entre claims, persistencia de `sending`, reconciliation fence/heartbeat/lease y rollback. No modificar tests para ocultar regresiones, no añadir returns que salteen aserciones, no subir tiempos indiscriminadamente sin analizar contención. Mantener compatibilidad API y documentación.

**Validación del corte:** el usuario adjuntó salida completa de `go test -count=1 ./... -timeout 300s` y `go test -race -count=1 ./... -timeout 300s`, **ambas PASS sobre 785**; SQLite 126.223s normal y 245.519s race. Esto es evidencia del entorno del usuario, no ejecución local. El entorno de preparación tiene Go 1.23.2 y `go.mod` requiere Go 1.24; no atribuir tests no ejecutados. El incremental 786 no altera runtime, por lo que no invalida por sí mismo la base verde. No confundir suite verde con EVM end-to-end o aceptación productiva.

**Estado estimado histórico:** PhaseX general **~82%**, X.5 pagos EVM **~97%**, cifras orientativas **no recertificadas**. Mantenerlas o reevaluarlas con evidencia, no aumentarlas por documentación/tests. X.5 todavía requiere validación E2E real (RPC, chain/finality/reorg, signer, restart, multi-proceso/SQLite, ambiguous broadcast), revisión de operaciones y aceptación. PhaseX además requiere revisión de X.1–X.7: admin frontend, catálogo dinámico y stores alternativos, Wallet challenge/registro, API/OpenAPI, autoridad on-chain X.7, compatibilidad y seguridad.

**Próxima tarea recomendada:** auditoría profunda de la ruta EVM `claim -> sending -> signed journal -> RPC -> canonical observation -> confirmed/reverted -> fence release`, especialmente heartbeat SQLite y escenarios bajo `-race`; priorizar pruebas E2E reproducibles con cadena local/controlada, RPC ambiguo, restart y concurrencia multiproceso. Revisar primero código/tests actuales; identificar un bloque funcional completo y ejecutar varias rondas internas antes de entregar 787. No activar payouts reales ni desplegar producción.

## Historial reciente 778–785 (resumen de trazabilidad)

- 778: fixtures app/chain y expectativas de guardas de sender; suite aún con fallos.
- 779: recibos canónicos, watcher, colisiones UNIQUE; se introdujeron regresiones de test corregidas después.
- 780: reparación de test 759 (redeclaración y `return` prematuro); worker shutdown conserva `sending` para reconciliación.
- 781: corrección productiva de verificación de bytes firmados en transición terminal y detección de hash histórico BLOB; fixtures SQLite.
- 782: fixtures adversariales 726/729/774 y hash observado 651; índice UNIQUE se omite solo en DB de prueba deliberadamente corrupta.
- 783: rechazo anticipado de journal corrupto 726/729; lease de test 594 extendido.
- 784: lease de test 435 y reacquisición del fence tras liberación.
- 785: lease de test 366 (3s) y RPC lento (4s) para requerir renovación bajo `-race`; no se alteró producción.
- **786:** corte documental sin cambios de código. Ambos comandos Go PASS en el ZIP completo 785 según log adjunto del usuario.

## Archivos históricos y procedencia

`impl26-iter421-original-prompt-and-history.md` reproduce las fuentes históricas recuperables, incluido `.agent/current-prompt.md`; `impl26-iter786-original-prompt-and-history.md` conserva ese material y añade la historia 422–786. El prompt literal del primer chat **no se debe inventar**. `phasex-impl26-static-implementation-audit.md` es el registro incremental de decisiones, no sustituto de lectura de código.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.

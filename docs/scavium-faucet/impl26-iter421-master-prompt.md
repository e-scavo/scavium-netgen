# SCAVIUM Faucet — Prompt maestro autocontenido — implementación 26, corte incremental 421

**Fecha:** 2026-11-15. **Repositorio:** `scavium-netgen`. **Ámbito:** solamente SCAVIUM Faucet / PhaseX. **Implementación:** 26, inmutable. **Último código completo entregado por el usuario:** `scavium-netgen-phaseX.impl26.iter420.zip` (ya contiene el incremental 420). **Incremental 421:** exclusivamente documental. **Siguiente incremental:** 422, salvo instrucción expresa posterior del usuario.

## Instrucción de apertura para un nuevo chat (copiar íntegra)

Continuamos el proyecto SCAVIUM Faucet, repositorio `scavium-netgen`, PhaseX, **implementación 26 sin renumerar ni cambiar hasta terminar todos los pendientes**. El usuario entregará un ZIP completo actualizado: **ese ZIP es la única fuente de verdad**, superior a memorias, resúmenes y nombres históricos. El corte anterior fue **incremental 421, solo documentación**, sobre el ZIP completo `scavium-netgen-phaseX.impl26.iter420.zip`. Próximo incremental esperado **422**. Leer antes de editar: `docs/scavium-faucet/impl26-iter421-master-prompt.md`, `impl26-iter421-original-prompt-and-history.md`, `impl26-iter421-handoff.md`, `impl26-iter113-master-prompt.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, documentación de autoridad on-chain, `.agent/rules.md`, `.agent/commands.md`, y código/tests reales de los subsistemas afectados.

Contrato obligatorio: realizar varias iteraciones internas reales y cerrar bloques funcionales coherentes; **no** limitarse a una sucesión de microparches si se puede resolver el problema completo. Entregar un **ZIP parcial exclusivamente con archivos nuevos o modificados respecto del último ZIP completo del usuario**, preservando rutas relativas; nunca volver a incluir los 60 archivos históricos del acumulativo si el usuario ya los aplicó. Identificar exactamente el diff contra el ZIP completo de entrada (contenido, no mera pertenencia al ZIP parcial anterior). Mantener seguridad fail-closed, evitar pagos duplicados y retransmisión automática de transacciones inciertas, conservar índices/leases/fencing, APIs y migraciones. Actualizar tests y documentación al cambiar contratos. No dar comandos Git mientras el usuario no dé por terminada la implementación 26, pese a instrucciones Git en reglas históricas. Informar qué se leyó, archivos realmente modificados, resultados **efectivamente ejecutados**, pendientes, próximo paso y estimaciones no infladas. Si Go 1.24 no está disponible, no afirmar PASS local; diferenciar la validación que reporta el usuario de la propia.

## Última evidencia y distinción importante

El usuario afirma en el mensaje del corte 421 que **todos los tests pasaron** después de aplicar incremental 420. **No hay salida de consola adjunta en ese mensaje**, por lo que registrar esto como **PASS informado por el usuario, no verificado independientemente**. El último log visible anterior (iter419) mostraba `go test -count=1 ./... -timeout 300s` PASS en dos corridas, y `go test -race -count=1 ./... -timeout 300s` timeout a 300 segundos dentro de `internal/store/sqlite`, al crear bases temporales y aplicar migraciones; **no había reporte de race detectada**. Iter420 optimizó el helper `openTempStore` de `store_test.go` para reutilizar una plantilla SQLite migrada en vez de ejecutar todas las migraciones para cada test. El usuario declara ahora que la batería posterior a 420 pasó; pedir salida detallada solo si se requiere certificarla, no negar el resultado reportado.

## Historial reciente verificado por conversación (no sustituye inspección de código)

- 415: watcher endureció comparación de recibos (hash de bloque, índice de transacción, gas acumulado), según entrega previa.
- 416: corrigió `undefined: err` en `signed_reconciliation_resolution_iter83.go`, `fakeSigner` en `chain_test.go` y test de nonce; tres archivos cambiados contra ZIP completo 415. No relajar validación de firma EIP-155.
- 417: ajustó tres pruebas SQLite de reconciliación para respetar índice único de intento firmado pendiente y detección anticipada de expiración de fence.
- 418: ajustó expectativas de observaciones persistidas en dos tests SQLite; no se cambió runtime.
- 419: amplió reintentos acotados ante `SQLITE_BUSY` en `exclusive_payout_reservation_iter95.go`, con transacciones nuevas y respeto a cancelación. Test antes fallaba intermitentemente entre conexiones independientes.
- 420: optimizó `openTempStore()` en `internal/store/sqlite/store_test.go` con plantilla de migraciones y copia aislada para cada prueba, buscando evitar timeout race; usuario informa suite PASS después de aplicarlo.
- 421: documentación y corte de chat únicamente, sin cambios productivos ni tests.

## Situación funcional y prioridad del siguiente trabajo

La batería actual passing no equivale a cierre funcional de PhaseX. **P0 principal**: reconciliar de manera segura reservas `sending` cuyo broadcast fue incierto, sin doble pago, sin inferir ausencia de broadcast por timeout, falta de journal o recibo ausente. Verificar estado durable de intento firmado, nonce, hash, identidad, RPC/cadena canónica, fencing, exclusividad entre procesos y restart. El camino `ReconcileConfirmedSignedTransactionsRenewing348` y el lote `ReconcileConfirmedSignedTransactionsFenced` se describen como opt-in, read-only respecto de broadcast, y capaces de resolver casos confirmados con evidencia; **no confundir con recuperación integral ni con retransmisión**. Inspeccionar implementación real, API de `ChainClient`, sender y worker antes de definir la siguiente unidad de código.

**Próxima tarea recomendada para incremental 422**: auditoría funcional enfocada de extremo a extremo `sending` → journal firmado → RPC → observación canónica → confirmación/reversión → liberación de fence y continuidad del worker; implementar un bloque seguro faltante (preferiblemente integración controlada y explícita de reconciliación confirmada con el worker, si la arquitectura y pruebas lo permiten), junto con pruebas de restart, cancelación, lease vencido, RPC incierto y no duplicación. No activar reintentos automáticos de transacciones no resueltas. Si no existe evidencia suficiente para transición, dejar `sending` bloqueado y auditable.

Otros pendientes: reorg/finality posterior a confirmación, coordinación multiproceso y nonces, integración EVM/Wallet real, pruebas de concurrencia y fallos, X.7 autoridad on-chain continua, X.4 registro Wallet, X.6 OpenAPI/admin, X.3 catálogo/fallback y aceptación integral.

**Estimaciones históricas no certificadas:** PhaseX 70%; X.5 88%. No incrementarlas por arreglos de tests ni por documentación. Reevaluar tras cierre funcional y pruebas de integración.

## Validación y entregables

Comandos del usuario: `go test -count=1 ./... -timeout 300s && go test -race -count=1 ./... -timeout 300s`. Complementar con tests dirigidos repetidos y build cuando corresponda. Documentar si el entorno de ejecución local solo tiene Go 1.23.2 mientras el proyecto necesita Go 1.24+. Nunca fabricar PASS. Entregar ZIP incremental parcial con solo diffs contra ZIP completo más reciente, Markdown de handoff actualizado cuando cambie corte y enlaces descargables comprobados.

## Identidad del ZIP de entrada de este corte

- Nombre: `scavium-netgen-phaseX.impl26.iter420.zip`
- SHA256: `36e7d976737c052c381c646dc269ede5e0eed79883afb49ea276f45aafdf9801`
- En caso de conflicto entre este documento y el código del ZIP más reciente del próximo chat, prevalece el código real.

## Documentación histórica que debe preservarse

Este archivo se complementa con `impl26-iter421-original-prompt-and-history.md` (transcripción de material recuperable y maestro anterior) y `impl26-iter421-handoff.md` (corte operativo). No afirmar disponer del primer prompt literal original: la fuente histórica indica explícitamente que **no estaba disponible**.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.

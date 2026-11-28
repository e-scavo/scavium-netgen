# SCAVIUM Faucet — Prompt maestro autocontenido — Implementación 26, corte 3616

## Instrucción para el próximo chat
Continuar el desarrollo real de SCAVIUM Faucet, proyecto `scavium-netgen`, **Implementación 26 / PhaseX**, desde el ZIP completo `scavium-netgen-phaseX.impl26.iter3616.zip` proporcionado por el usuario. No reiniciar ni reimplementar trabajo existente. Leer primero la auditoría `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, el código y los documentos de continuidad relevantes. La siguiente iteración será **3617**.

## Contrato de trabajo
- Implementar bloques funcionales pendientes de forma completa, no limitarse a escribir diagnósticos ni a modificar timeouts de tests.
- Realizar varias iteraciones internas **reales** (inspección, código, revisión, corrección y pruebas focales cuando sean viables) antes de entregar un ZIP incremental acumulativo de los archivos nuevos o modificados.
- Mantener la numeración **Implementación 26**, documentar hitos y actualizar la auditoría estática citada.
- Entregar ZIP con rutas relativas al repositorio; distinguir claramente base sobre la que se aplica y no sobrescribir cambios no inspeccionados.
- Informar porcentaje global, porcentaje X.5 si es medible y pendientes; no inventar certificaciones ni aumentar porcentajes por meras pruebas PASS.
- No pedir aplicar cada microiteración: entregar al cerrar un hito significativo e indicar cuándo aplicar.
- Mantener documentación de continuidad y siguiente tarea para futuros cambios de chat.
- Usuario desea respuestas directas, sin largas explicaciones repetitivas, y prioriza avanzar con implementaciones.

## Estado comprobado al corte
- **Base aportada**: `scavium-netgen-phaseX.impl26.iter3616.zip` (ZIP integral, comprobación de integridad ZIP correcta en este chat). Es la base de verdad para 3617.
- `go.mod`: módulo `scavium-netgen`, Go `1.23.2`, `github.com/ethereum/go-ethereum v1.15.11`, `modernc.org/sqlite v1.37.0`.
- Auditoría del repositorio contiene cortes 3614, 3615 y 3616.
- **3614**: ajustes de fixtures `watcher_http_endtoend_iter2999_test.go` y `worker_rpc_fenced_acceptance_iter3268_test.go`.
- **3615**: ajustes de fixtures `worker_rpc_endtoend_iter2986_test.go` y `worker_rpc_multiprocess_iter3272_test.go`.
- **3616**: ajuste de presupuestos temporales de `worker_watcher_http_iter3002_test.go`; auditoría declara `TestFullCycle3002...` PASS x3, shard 0024 PASS x1 y x3 **locales** bajo Go 1.23.2 offline. Esto NO equivale a certificación en servidor del usuario.
- La validación externa previa de shard 0024 con 3615 falló solamente en `TestFullCycle3002WorkerJournalAckWatcherReorgRestart` (`ACK timeout: sending`); los tests Worker2986, Worker3268 y Worker3272 pasaron.
- Histórico **82% global / 18% pendiente**; X.5 no medido/certificado independientemente; **0/46 E2E externos certificados** según auditoría. Son referencias heredadas, no medición nueva.

## Hallazgo operativo importante: verificadores simultáneos
En el servidor del usuario se observaron simultáneamente pruebas por shards y un verificador estándar iniciado como `bash scripts/verify-go-tests.sh impl26.3613.standard ./... --profile standard` (PID observado 702820, **no asumir que sigue existiendo**). Ese verificador llevaba más de cuatro horas, había alcanzado alrededor del test individual 2392 y cada `go test` estaba ejecutando tareas de enlace/vet. El servidor mostraba load ~13, CPU casi saturada, I/O wait ~13–22%, RAM 7.8 GiB, swap usada ~3.1 GiB, particiones `/` y `/home` ~90–91%. Es un **factor de confusión verificado** para los timeouts, pero NO prueba que el código de producción carezca de fallos. No volver a parchear pruebas solamente por timeouts sin análisis causal.

El usuario indicó que quería continuar directamente con el desarrollo, no esperar ni dedicar el siguiente corte exclusivamente a optimizar verificadores. Respetar esa prioridad. No dar por ejecutado o detenido el verificador sin nueva evidencia.

## Pendientes funcionales según auditoría
- **PX1.3**: cierre y aceptación integral de campañas, aprobación/presupuestos y escritores concurrentes; ya existen múltiples pruebas focales y cambios productivos anteriores.
- **PX6.1**: cierre de integración RPC, journal durable, ACK, reinicio, finality, reorg y reconciliación; falta aceptación externa EVM.
- **PX1.1/PX1.2**: pendientes de cierre según auditoría; inspeccionar detalle antes de intervenir.
- **X.5**: pendiente de medición/certificación propia; no inventar %.
- **46 E2E externos**: no certificados según el último corte.
- Suite SQLite integral, `go test ./...` y `go test -race ./...` siguen sin certificación final; hay historial de timeouts y de fallo `TestIter1663SIGKILLAfterBudgetCommit` en una ejecución anterior, sin atribuirlo automáticamente al corte 3616.

## Entorno Go 1.23.2 y dependencias offline del proyecto
El proyecto dispone del archivo compartido `scavium-go123-dependencies-impl26-v2.zip`, con **166 módulos** para validar offline. La versión Go local usada históricamente por el asistente es `go1.23.2 linux/amd64`, y el servidor del usuario ha usado `go1.24.13`. Revisar `go version`, `go env`, `GOMODCACHE` y el contenido del ZIP antes de ejecutar; no suponer que la caché ya está instalada. Configuración de referencia para entorno offline: `GOTOOLCHAIN=local`, `GOSUMDB=off`, `GOPROXY=off` cuando la caché está correctamente poblada. El archivo compartido no es el ZIP de código fuente.

## Próximo paso obligatorio
1. Inspeccionar ZIP integral 3616 y auditoría; identificar un bloque funcional pendiente y sus contratos.
2. Implementar código productivo y pruebas/regresiones asociadas cuando proceda, con iteraciones internas sucesivas.
3. Verificar de forma focal sin competir con pruebas externas pesadas ni dar falsos PASS.
4. Actualizar auditoría y producir incremental **3617+**, acumulativo dentro de la entrega, relativo a base 3616.
5. Reportar hitos, riesgos, pendientes y porcentajes respaldados.

## Fuentes de continuidad
Este prompt se acompaña de `02-HANDOFF-TECNICO-IMPL26-CORTE-3616.md` y `03-PROXIMA-TAREA-IMPL26-DESDE-3617.md`. El ZIP integral del usuario debe adjuntarse al nuevo chat: los `.md` no contienen el código.

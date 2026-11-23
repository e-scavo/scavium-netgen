# SCAVIUM Faucet — Informe de validación y corte 2136

## Corte de aceptación 2136 — pruebas del usuario (23/11/2026)

**Fuente de verdad:** repositorio completo `scavium-netgen-phaseX.impl26.iter1955-2136.zip` aportado por el usuario, no el ZIP diferencial previo. ZIP completo: 2282 entradas, CRC PASS. Se inspeccionó el contenido del prompt maestro 1955, handoff 1955, auditoría estática y documentación 2134–2136.

**Resultados recibidos del entorno del usuario:**

| Verificación | Resultado y alcance |
|---|---|
| `bash scripts/verify-impl26-iter2136-stuck-inventory.sh` | PASS; `chain`, `faucet` y regresiones seleccionadas |
| `bash scripts/verify-impl26-iter2120-acceptance.sh` | PASS; `chain`, `faucet`, SQLite seleccionado; incluye verificaciones race seleccionadas según script |
| `BATCH_SIZE=50 TEST_TIMEOUT=300s BATCH_LOG_DIR=logs/impl26-2136-sqlite bash scripts/verify-impl26-iter2089-sqlite-complete.sh` | **1218/1218 pruebas SQLite PASS, 25/25 lotes**; `logs1.zip` contiene 25 logs y 25 marcadores `.pass` |
| `go test -count=1 -timeout=900s ./...` | **PASS global**; SQLite 352.683s |
| `go test -race -count=1 -timeout=900s ./...` | **PASS global con detector race**; SQLite 744.758s |
| `go vet ./...` | No consta ejecución del usuario en esta entrega; **PENDIENTE**, no atribuir PASS |
| Pruebas reales blockchain/Wallet | **NO EJECUTADAS**, diferidas hasta completar implementación |
| Escenarios formales E2E X.1–X.7 | **0/46 certificados**; no confundir con suites unitarias/integración Go |

No se han identificado fallos en los logs aportados. La prueba de 1218 SQLite por lotes y las dos suites Go generales completas constituyen evidencia suficiente para **aceptar 2136 como nueva base de desarrollo**, no como cierre funcional PhaseX.

**Corte operativo:** implementación 26, **2136 aplicado y validado por el usuario**; siguiente iteración **2137**. Estimación histórica: **82 % implementado / 18 % pendiente**; no recalcularla por conteo de pruebas.


## Entorno Go 1.23.2 y dependencias offline del proyecto

**Obligatorio para todo chat sucesor y para cada documento de continuidad:**

1. Buscar primero `scavium-go123-dependencies-impl26-v2.zip` en las **Fuentes compartidas** del proyecto SCAVIUM Faucet.
2. Verificar acceso real a los bytes del archivo, integridad ZIP y extracción completa; su aparición en Fuentes no garantiza acceso. El archivo contiene **166 módulos Go**, caché y metadatos de resolución, incluidos archivos `.mod` históricos.
3. Si está disponible, extraer el caché/proxy local y configurar el entorno offline. El ZIP incluye rutas `cache/download/...`; puede restaurarse como `GOMODCACHE` compatible o servir el árbol `cache/download` como proxy local para poblarlo, **sin tráfico de Internet**. Usar para pruebas `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` después de restaurar los módulos. Si se usa un proxy local temporal para poblar el caché, volver a `GOPROXY=off` para las verificaciones finales.
4. Si los bytes no están disponibles, pedir que el usuario adjunte el ZIP **antes** de intentar pruebas con módulos ausentes. No deducir su contenido por el nombre.
5. Mantener compatibilidad **Go 1.23.2**; no actualizar `go.mod`, `go.sum`, toolchain ni dependencias sin una necesidad técnica demostrada y aprobación.
6. Mantener el ZIP de dependencias **separado** de los ZIP de implementación y de los handoffs.
7. No volver a generar ni solicitar los 166 módulos si el archivo compartido funciona.
8. Registrar en cada corte las pruebas efectivamente ejecutadas y separar **PASS, FAIL, NO EJECUTADO, INTERRUMPIDO**, con el alcance y el entorno exactos.

En el entorno de esta revisión se comprobó el acceso físico a `/mnt/data/scavium-go123-dependencies-impl26-v2.zip`: **2113 entradas, CRC PASS**. Eso no garantiza que el archivo esté montado en el siguiente chat: comprobar de nuevo.

## Pendientes y próxima tarea — iniciar en 2137

- **Prioridad 1:** auditar de punta a punta `internal/chain/watcher.go`, autoridad X.7, receipt/finality/reorg y transiciones SQLite. Construir escenarios integrados verificables de pérdida/relevo de ownership, reversión de canonicalidad y persistencia atómica; encontrar defectos funcionales reales antes de modificar código.
- **Prioridad 2:** recuperación tras crash, journal firmado, `Ack`, lease persistente, expiración, fencing multiproceso y atomicidad/idempotencia. Conservar compatibilidad con las 1218 pruebas SQLite existentes.
- **Prioridad 3:** paridad SQLite/in-memory sin alterar cronología durable (`UpdatedAt`), contratos de estados y errores.
- **Prioridad 4:** aceptación integrada X.1–X.7; matriz de 46 E2E, documentar cada escenario ejecutado con evidencias; diferir blockchain/Wallet reales hasta que el usuario autorice.
- **Prioridad 5:** revisión de configuración, API/OpenAPI/frontend y trazabilidad de requisitos; no declarar subsistemas cerrados por pruebas aisladas.

**Método de iteración obligatorio:** trabajar varias iteraciones internas acumulativas en un único árbol de la **base completa 2136**, registrar hitos productivos y tests adversariales; no inventar incrementos ni repetir pruebas sin resolver faltantes. El siguiente ZIP, si existe trabajo real, será **diferencial 2137–N respecto de 2136**, solo archivos intervenidos/nuevos, con auditoría histórica intacta, handoff y prompt maestro actualizados, CRC y SHA-256. Informar hitos verificables conforme se cierren, porcentaje justificado, pendientes y decisión APLICAR/NO APLICAR. Evitar entregar solo pruebas pequeñas si persisten defectos funcionales identificados.

**Reglas de seguridad:** fail closed; no duplicar transferencias ni resolver journal prematuramente; preservar canonical UTC/nanosegundos, hashes, nonce, chain ID, sender/recipient, cantidad, autoridad y fencing transaccional; no reintroducir `julianday('now')` para decisiones de autorización que requieren precisión Go; mantener compatibilidad con contratos y pruebas históricas. Documentar razonamiento técnico en comentarios y auditoría; no reescribir/eliminar historial.

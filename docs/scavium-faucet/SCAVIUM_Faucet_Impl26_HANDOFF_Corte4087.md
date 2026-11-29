# SCAVIUM Faucet - Implementacion 26 - Corte 4084

## Base y continuidad
- Ultima base aplicada por usuario: 3974. Incremental acumulativo NO aplicado: 3975-4084. Proxima iteracion 4085.
- No solicitar aplicacion hasta cierre general; no reiniciar numeracion.
- SQLite integral y race general diferidos para ejecucion local. Pruebas focales y vet si.

## Iteraciones verificadas 4082-4084
- 4082: ReviewTokenRegistration con AuditStore persistente y FaucetTokenRegistrationStore legado, pero sin ReviewTokenRegistrationAtomic, ahora devuelve ErrAtomicAuditRequired en lugar de ErrInvalidCampaign. Regresion SQLite real sin auditorias PASS x3.
- 4083: ReviewTokenRegistration verifica ctx.Err despues de GetTokenRegistration y antes de ReviewTokenRegistrationAtomic, tanto para approved como rejected. Matriz focal 4082-4083 y 4078 PASS x5.
- 4084: Admin PASS x2, App PASS x2, go vet Admin/App/SQLite PASS; ZIP acumulativo e integridad comprobados.

## Alcance y limitaciones
- Cierre funcional local: capacidad atomica obligatoria para review persistente y cancelacion de preflight de registros.
- No se declara cerrado PX5.4 ni PX5.5: faltan idempotencia transversal, rollback y multiproceso en otras mutaciones. El chequeo de cancelacion previo no reemplaza la transaccion SQLite.

## Pendientes concretos
- PX1.1/PX1.2: aceptacion documental formal; PX1.3: snapshots historicos originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa.
- PX5.3: paridad SQLite/fallback restante y aceptacion de roles.
- PX5.4: rollback integral de otras mutaciones, auditorias y fallos abruptos.
- PX5.5: idempotencia, reintentos, concurrencia de otras mutaciones y multiproceso.
- PX6.1: RPC/EVM real, finality y reorganizaciones.
- Validacion final: 46 E2E externos, SQLite integral y race general diferidos.

## Porcentajes
- Global historico estimado 82%; 18% pendiente. Sin nueva medicion cuantitativa.
- X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente. Porcentaje especifico no medido.


## Corte 4087 - Concurrencia de revisiones de tokens (4085-4087)

Se agregaron dos regresiones con dos conexiones SQLite independientes: (a) dos aprobaciones simultaneas del mismo registro, (b) aprobacion y rechazo simultaneos. En ambos escenarios exactamente una decision se confirma, la existencia del token corresponde al estado final, y existe una sola auditoria persistente de revision. El reintento posterior al commit no duplica auditoria. Regresiones focales PASS x10; Admin y App PASS x2; go vet Admin/App/SQLite PASS. Son pruebas entre conexiones SQLite dentro del mismo proceso; NO equivalen a pruebas entre procesos Go separados. SQLite integral y race general diferidos. No constituye certificacion de PX5.4/PX5.5. Base aplicada 3974, acumulativo 3975-4087, NO aplicar aun.

Siguiente prioridad: fallos de auditoria y rollback de campanas/tokens, y competencia multiproceso en otras mutaciones. Pendientes: PX1.1/PX1.2 aceptacion formal, PX1.3 snapshots historicos, PX5.1 API, PX5.2 Wallet, PX5.3 paridad/roles, PX5.4 rollback, PX5.5 idempotencia/concurrencia, PX6.1 RPC/reorg, 46 E2E externos. Avance global estimado 82% (historico, no recalculado); X.5 5/5 evidencia focal y 0/5 certificados integralmente.

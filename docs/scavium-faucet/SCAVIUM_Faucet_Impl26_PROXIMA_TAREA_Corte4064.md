# SCAVIUM Faucet - Implementacion 26 - Corte 4058

## Base y continuidad
- Ultima base aplicada por el usuario: 3974. Incremental acumulativo NO aplicado: 3975-4058. Proxima iteracion: 4059.
- Continuar con incrementales acumulativos bajo `scavium-netgen/`; no pedir aplicacion hasta cierre de un bloque general.
- SQLite integral y race general diferidos para ejecucion local del usuario. Mantener pruebas focales y auditoria estatica.

## Iteraciones verificadas 4055-4058
- 4055: lectura posterior al commit CAS reintentada una sola vez sin duplicar la escritura ni la auditoria.
- 4056: prueba con SQLite real de fallos persistentes posteriores al commit: error explicito, sin publicacion local prematura; SyncAuditedMode posterior recupera el valor y no crea otra auditoria.
- 4057: en conflicto CAS, lectura del ganador durable y reconciliacion del modo local antes de devolver ErrModeConflict; no se audita al escritor perdedor.
- 4058: regresiones 4055-4057 PASS x5; Admin y App completos PASS x2; go vet Admin, App, SQLite PASS; empaquetado y ZIP verificado. No se corrieron SQLite integral ni race general.

## Limites conocidos y pendientes reales
- La lectura posterior al commit puede fallar persistentemente: se devuelve error que identifica commit previo y se requiere reconciliacion, NO reintentar ciegamente la mutacion.
- La lectura de reconciliacion no ofrece consistencia instantanea frente a nuevos commits; sincronizador periodico sigue siendo necesario.
- CAS de modo no equivale a idempotencia general de todas las operaciones ni a transaccion distribuida SQLite/controlador.
- PX1.1/PX1.2: aceptacion documental formal; PX1.3: snapshots historicos originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa real.
- PX5.3: paridad SQLite/fallback restante y aceptacion de roles.
- PX5.4: adaptadores legacy sin CAS, auditorias/rollback integral y certificacion.
- PX5.5: concurrencia multiproceso real, idempotencia de reintentos, recuperacion y certificacion.
- PX6.1: RPC/EVM real, finality y reorganizaciones.
- Validacion final: 46 E2E externos, SQLite integral y race general diferidos.

## Porcentajes
- Global historico estimado 82%; 18% pendiente. No recalculado sin metrica nueva.
- X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente; porcentaje especifico no medido.

## Proxima tarea 4059
- Revisar y endurecer adaptadores legacy de SetMode sin CAS, evitando escrituras concurrentes inseguras y conservando compatibilidad solo donde no haya persistencia compartida.
- Agregar regresiones para errores de reconciliacion en conflicto CAS y evaluar pruebas multiproceso focales sin ejecutar SQLite integral ni race general.


## Actualizacion corte 4064

## Iter4059-4064 — SetMode: fail-closed para adaptadores persistentes sin CAS
- Iter4059: eliminada la rama de escritura legacy AppendAdminAudit sin CAS en SQLiteReadAdminService.SetMode. Los adaptadores persistentes que no exponen LatestAuditedFaucetModeVersion + AppendFaucetModeIfVersion devuelven ErrAtomicAuditRequired sin publicar estado ni auditoria. El servicio InMemoryAdminService permanece sin cambios.
- Iter4060: test con SQLite real y wrapper legacy que expone ReadStore, AuditStore y recuperacion, pero oculta CAS. Tres modos rechazados sin auditorias ni cambios; SQLite completo confirma un modo y una auditoria. Ajustada regresion 4029 para exigir rechazo del adaptador legacy.
- Validacion focal: go test ./cmd/scavium-faucet/internal/admin -count=3 PASS; go vet admin PASS; go test app -count=2 PASS; go vet app/sqlite PASS. SQLite integral y race general diferidos a usuario.
- Deuda: certificacion multiproceso con procesos independientes, conflictos y reintentos, recuperacion ante caida, idempotencia general, aceptacion externa de PX5 y PX6. No afirmar cierre PX5.4/PX5.5.
- Base aplicada 3974; acumulativo 3975-4064; NO APLICAR aun. Global 82% estimacion historica; X.5 5/5 con evidencia focal, 0/5 certificados integralmente.

Proxima tarea: pruebas con dos procesos Go independientes compartiendo SQLite; versionado CAS, reintentos y recuperacion tras fallos. Mantener el incremental acumulativo desde 3974 y las validaciones SQLite integral/race general diferidas.


## Iter4062-4064 — SQLite multiproceso real: reconciliacion y CAS simultaneo
- Iter4062: regresion con tres procesos Go independientes, cada uno abre su propia conexion SQLite y confirma cambios paused/maintenance/active; una instancia seguidora reconcilia cada transicion sin auditorias duplicadas. PASS x3.
- Iter4063: dos procesos Go independientes leen la misma version persistente, esperan una barrera de sincronizacion y compiten por AppendFaucetModeIfVersion. Un ganador y un perdedor por version obsoleta; una sola auditoria persistente. PASS x5.
- Iter4064: Admin y App completos PASS x2; go vet Admin/App/SQLite PASS. Integridad del ZIP acumulativo verificada. No se ejecutaron SQLite integral ni race general, diferidos a validacion local.
- Alcance: pruebas multiproceso focales de reconciliacion y CAS; no prueban consistencia instantanea, caidas abruptas durante commit, ni idempotencia general de otras mutaciones. PX5.4 y PX5.5 permanecen abiertos.
- Base aplicada 3974, acumulativo 3975-4064. NO APLICAR todavia. Global 82% estimacion historica; X.5 5/5 con evidencia focal, 0/5 certificados integralmente.

SCAVIUM Faucet - Implementacion 26 - Corte 4250
Base aplicada: 3974. Incremental acumulativo NO APLICADO: 3975-4250. NO APLICAR TODAVIA.
Trabajo efectivo 4245-4250: ledger SQLite de retry/cancel, transaccion unica con auditoria, replay/conflicto de estado, integracion Admin/HTTP, regresiones SQLite y HTTP, concurrencia de tres procesos independientes.
Pruebas: SQLite focal PASS x3; HTTP focal PASS x3; multiproceso PASS x3; suites HTTP/Admin PASS; go vet SQLite/HTTP/Admin PASS. Suites SQLite integral y race general diferidas por acuerdo.
Estado: hito focal retry/cancel cerrado; PX5.4 general sigue abierto. Global historico 82% completo, 18% pendiente; PX5.5 5/5 criterios focales, 0/5 certificados integralmente.
Pendientes generales: PX1.1/PX1.2 documental, PX1.3 snapshots, PX5.1 API integral, PX5.2 Wallet real, PX5.3 paridad/roles, PX5.4 otras mutaciones postcommit, PX5.5 Wallet y certificacion, PX6.1 RPC/EVM, 46 E2E externos.
No aplicar hasta aviso explicito. Proxima iteracion 4251.
Reglas: continuar desde 4251; usar base aplicada 3974 + ZIP acumulativo 3975-4250; producir ZIP acumulativo relativo a 3974; iterar codigo y pruebas focales; no correr SQLite integral ni race general; mantener auditoria y 3 documentos de corte.


## Corte 4253 - continuidad
Base aplicada 3974; incremental 3975-4253 NO APLICADO. NO APLICAR TODAVIA.
4251: receipts de retry/cancel inmutables mediante migracion 051, pruebas PASS x3.
4252: concurrencia multiproceso de cancel PASS x3; regresiones focales retry/cancel PASS x2.
4253: go vet SQLite PASS; ZIP acumulativo verificado. SQLite integral y race general diferidos.
Pendientes: PX1.1/1.2 documental; PX1.3 snapshots; PX5.1 API integral; PX5.2 Wallet; PX5.3 paridad/roles; PX5.4 otras mutaciones; PX5.5 Wallet/retencion/certificacion; PX6.1 RPC/EVM; 46 E2E externos.
Global historico 82% completo, 18% pendiente. PX5.5 5/5 focales, 0/5 certificados.
Proxima iteracion 4254: evaluar runtime policy y otras mutaciones administrativas con recuperacion postcommit.


## Corte 4256 - iteraciones 4254-4256
Base aplicada 3974; incremental acumulativo 3975-4256 NO APLICADO. NO APLICAR TODAVIA.
- 4254: guardia fail-closed para Idempotency-Key en POST modo administrativo y PUT/DELETE runtime policy. Clave invalida 400, valida sin ledger duradero 503, ausencia de cabecera conserva comportamiento previo. Prueba focal PASS x2, con GOMODCACHE offline recuperado.
- 4255: prueba de compatibilidad sin clave, lectura GET y claves HTTP duplicadas; regresiones focales PASS x3; suites HTTP/Admin PASS; go vet HTTP/Admin PASS.
- 4256: auditoria y ZIP acumulativo. No se ejecutaron SQLite integral ni race general, diferidas por acuerdo.
- Hito parcial: fail-closed en mode/runtime policy; NO se implemento ledger persistente para estas operaciones.
- Pendientes: PX1.1/PX1.2 documental, PX1.3 snapshots, PX5.1 API integral, PX5.2 Wallet real, PX5.3 roles/paridad, PX5.4 ledger postcommit para mode/runtime policy y otras mutaciones, PX5.5 Wallet/certificacion, PX6.1 RPC/EVM, 46 E2E externos.
- Global historico 82% completo, 18% pendiente (sin recalcular); PX5.5 5/5 criterios focales y 0/5 certificados integralmente.
- Proxima iteracion 4257: ledger transaccional persistente para runtime policy y mode; verificar estado/replay/concurrencia.


## Corte 4263 - iteraciones 4257-4263
Base aplicada 3974; incremental acumulativo 3975-4263 NO APLICADO. NO APLICAR TODAVIA.
- 4257: migraciones 052/053 de receipts de runtime policy y revision persistente, actualizada por auditoria de cambios keyed y legacy.
- 4258: metodo SQLite AdminRuntimePolicyWithAuditKey con transaccion unica policy/auditoria/receipt, replay y conflictos; regresion focal PASS x3.
- 4259: rollback por falla forzada del ledger y recuperacion posterior PASS x3.
- 4260: integracion SQLiteReadAdminService y HTTP PUT/DELETE; 409 para conflictos y 503 sin adaptador durable.
- 4261: regresion HTTP SQLite real para PUT, replay, payload conflictivo, revision obsoleta y DELETE idempotente PASS x3.
- 4262: migracion 054 para receipts inmutables; regresion de UPDATE/DELETE y reaplicacion de migraciones PASS x3.
- 4263: suites completas HTTP/Admin PASS; go vet HTTP/Admin/SQLite PASS. Integridad ZIP comprobada.
- Hito focal completado: runtime policy PUT/DELETE idempotente con persistencia y revision anti-replay, incluyendo cambios legacy.
- Aun pendiente: modo administrativo, otras mutaciones PX5.4, autorizacion integral, multiproceso runtime policy, PX5.5 Wallet/certificacion, PX5.3 roles/paridad, PX6.1 RPC/EVM, 46 E2E externos, PX1.1-1.3 y PX5.1-5.2.
- Global historico 82% completo, 18% pendiente (sin recalcular). PX5.5 5/5 criterios focales y 0/5 certificados integralmente. SQLite integral y race general diferidos.
- Proxima iteracion 4264: modo administrativo duradero y concurrencia multiproceso de runtime policy.


## Corte 4267 - iteraciones 4264-4267
Base aplicada 3974; incremental acumulativo 3975-4267 NO APLICADO. NO APLICAR TODAVIA.
- 4264: nueva regresion de tres procesos independientes para primer write idempotente de runtime policy, mismo payload y clave. Una auditoria y un receipt. PASS x3.
- 4265: tres procesos con payloads incompatibles y misma clave; solo una mutacion y un receipt. PASS x3.
- 4266: segundo proceso escribe la misma policy con clave distinta; replay del receipt anterior rechaza revision obsoleta. PASS x3.
- 4267: go vet SQLite PASS; documentos y ZIP acumulativo actualizados. No se ejecutaron SQLite integral ni race general, diferidas por acuerdo.
- Hito focal cerrado: concurrencia multiproceso y anti-replay de runtime policy. Pendiente ledger persistente de modo administrativo, otras mutaciones PX5.4 y certificacion integral.
- Pendientes generales: PX1.1/PX1.2 aceptacion documental; PX1.3 snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 roles/paridad; PX5.4 modo y otras mutaciones; PX5.5 Wallet/retencion/certificacion; PX6.1 RPC/EVM; 46 E2E externos.
- Global historico 82% completo, 18% pendiente (sin recalcular). PX5.5 5/5 criterios focales y 0/5 certificados integralmente.
- Proxima iteracion 4268: ledger durable de modo administrativo, con transaccion atomica, reconciliacion postcommit y pruebas focales.


## Corte 4269 - iteraciones 4268-4269
Base aplicada 3974; incremental acumulativo 3975-4269 NO APLICADO. NO APLICAR TODAVIA.
- 4268: corregido HTTP POST /api/v1/admin/faucet/mode: ErrModeConflict ahora se informa como HTTP 409 mode_conflict en lugar de HTTP 500. Regresion focal nueva PASS x2.
- 4269: regresiones focales de modo, proteccion de Idempotency-Key y compatibilidad legacy PASS x3; suites completas HTTP/Admin PASS; go vet HTTP/Admin PASS.
- Hito parcial: contrato HTTP correcto para CAS concurrente del modo. NO esta implementado aun el ledger idempotente persistente del modo.
- Pendientes generales: PX1.1/PX1.2 aceptacion documental; PX1.3 snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 roles/paridad; PX5.4 ledger del modo y otras mutaciones; PX5.5 Wallet/retencion/certificacion; PX6.1 RPC/EVM; 46 E2E externos.
- Global historico 82% completo, 18% pendiente (sin recalcular). PX5.5 5/5 criterios focales y 0/5 certificados integralmente. SQLite integral y race general diferidos.
- Proxima iteracion 4270: ledger duradero de modo administrativo, atomicidad con auditoria, recuperacion postcommit y concurrencia.


## Corte 4271 - iteraciones 4270-4271
Base aplicada 3974; incremental acumulativo 3975-4271 NO APLICADO. NO APLICAR TODAVIA.
- 4270: validacion de Idempotency-Key endurecida en HTTP para rechazar valores ambiguos con coma, caracteres de control, espacios internos, bytes no ASCII y longitudes mayores a 128; mantiene compatibilidad de claves ASCII visibles y normalizacion de extremos. Regresion focal nueva PASS x2.
- 4271: suites HTTP y Admin PASS, go vet HTTP PASS, Go 1.23.2 y dependencias offline. SQLite integral y race general diferidos por acuerdo.
- Hito parcial: validacion uniforme de claves administrativas; NO esta implementado aun el ledger idempotente persistente del modo.
- Pendientes generales: PX1.1/PX1.2 aceptacion documental; PX1.3 snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 roles/paridad; PX5.4 ledger del modo y otras mutaciones; PX5.5 Wallet/retencion/certificacion; PX6.1 RPC/EVM; 46 E2E externos.
- Global historico 82% completo, 18% pendiente (sin recalcular). PX5.5 5/5 criterios focales y 0/5 certificados integralmente.
- Proxima iteracion 4272: ledger duradero de modo administrativo, atomicidad con auditoria, recuperacion postcommit y concurrencia.

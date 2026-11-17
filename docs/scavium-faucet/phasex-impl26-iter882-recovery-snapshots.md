# Implementacion 26 - Incremental 882: snapshots de lectura del journal firmado

Base: ZIP completo 864, incremental acumulativo 865-882. Implementacion 26 invariable.

## Problema

Los lectores de recuperacion hacian multiples consultas independientes sobre `*sql.DB` para comprobar `prepared_at`, `resolved_at` y obtener el inventario firmado. Con escrituras concurrentes, cada consulta podia observar un estado distinto, incluso si todas las validaciones individuales eran correctas.

## Correccion

`UnresolvedSignedTransactionCount`, `SignedTransactionAttempt` y `listUnresolvedSignedAttemptsLimited323` ahora abren una transaccion SQLite de solo lectura y realizan las comprobaciones y la lectura de datos con el mismo `*sql.Tx`. La lectura de la primera consulta fija la vista SQLite para el resto de la transaccion. Las funciones cierran la transaccion antes de retornar y no realizan emisiones RPC ni mutaciones de payout. Se incluye la ruta limitada usada en reconciliacion.

La prueba `TestSignedSnapshot882ReadersAgreeOnValidInventory` verifica el camino positivo (un intento resuelto y otro pendiente), la concordancia de count/list/lookup y que las lecturas no modifiquen el journal. Los tests adversariales previos 878-881 cubren corrupcion de evidencia.

## Limitaciones y pendientes

Los snapshots son **por llamada**, no un snapshot compartido entre llamadas distintas ni una barrera frente a decisiones RPC externas. Aun faltan pruebas de concurrencia real, reinicio, RPC ambiguo, reorg/finality y doble payout E2E. La suite Go 1.24+ y race no se pudo ejecutar en el entorno de generacion. No recomendar aplicar aun.

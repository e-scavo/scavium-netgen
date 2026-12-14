# Diagnóstico y corrección: SQLite / Impl26 6571.1

## Origen: log real DEV 6571
`Go 1.24.13`, `make test`, `-p=1`, `-timeout=1800s` por paquete. Antes del timeout, `httpapi` (249,540 s), `faucet` (141,332 s), `admin` (83,441 s) y los demás paquetes terminaron en PASS. En SQLite ocurrieron:
- `TestBroadcast2929SIGKILLRecoveryAckAndIndependentObserver`: `sender never entered RPC window` en 10,08 s.
- `TestBroadcast2768SIGKILLStrictChainRecoveryToDurableConfirmation`: `child not ready` en 10,05 s.
- `TestLegacy2857QueuedChronologyStorageFailClosed/blob_updated`: prueba activa al agotarse el presupuesto del **paquete** a los 1.800 s. Stack: `Store.Close -> database/sql -> modernc.org/sqlite WAL checkpoint -> fsync`. La subprueba llevaba unos 4 segundos; no se puede atribuir a ella toda la duración.

## Causa y mitigación comprobable
En las dos pruebas SIGKILL, el proceso hijo abría una base vacía, migraba y solo después escribía el marker de readiness. Una compilación, sincronización u otra carga en el host podía exceder esos 10 s, ocultando si el hijo terminó con error. Cuatro pruebas afines ahora reciben del progenitor solo un esquema migrado mediante el **helper ya existente** `cloneDurableTestSchema6568_1`: no se precarga actividad económica ni marker de broadcast. El hijo mantiene la responsabilidad de firmar, escribir, entrar en ventana RPC y ser terminado por SIGKILL.

Se reutiliza `waitFor2915SignedWindow` para distinguir `ready`, salida temprana y timeout de preparación, capturar stdout/stderr del hijo y liberar los procesos hijos en fallos. El presupuesto de readiness de esas tres pruebas aumenta a 30 s como margen controlado, pero se eliminó su causa principal de demora: migraciones completas dentro del hijo.

Las otras 14 aperturas iniciales (11 archivos) usan `openFreshDurableTestStore6569_6`, que emplea el mismo esquema migrado y el `Open` productivo, validando `synchronous=FULL`, WAL y `busy_timeout=5000`. Permanecen reales las reaperturas, los segundos handles, las pruebas de lock, los procesos y el control de corruptelas. No se suprimió `f.Sync`, se alteraron aserciones, se desactivaron WAL/SQLite FULL ni se manipularon bases operativas.

## Límites
- El costo acumulado por paquete depende de fsync/almacenamiento de DEV: una ejecución completa puede tardar significativamente más que en otro host.
- Las pruebas SIGKILL detectan muerte real del proceso, nunca envían transacciones reales.
- No equivale a certificar toda la suite Go 1.24.13 hasta recibir PASS de `make test` en DEV.
- La cadena de verificadores previos queda sellada mediante preimágenes; no se reescriben manifiestos antiguos.

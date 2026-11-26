# SCAVIUM Faucet impl26 — corte 2725


## Corte 2724-2725 — identidad del archivo de bloqueo RPC

Base aplicada 2611; incremental previo 2723. Cambios de produccion en broadcast_process_lock_iter2707.go: apertura del lock file con O_NOFOLLOW y O_CLOEXEC; comprobacion fstat de archivo regular y nlink=1. Esto rechaza enlaces simbolicos y hardlinks preexistentes que podrian desviar la exclusion entre procesos. Pruebas TestBroadcast2724RejectSymlinkLockPath y TestBroadcast2725RejectHardlinkedLockPath; regresiones 2705, 2712, 2720, 2724, 2725 x4 PASS y go vet SQLite PASS, Go 1.23.2 offline. Limitacion: estas comprobaciones no impiden por si solas un reemplazo malicioso del pathname despues de abrirlo; proteger permisos del directorio SQLite y del lock sigue siendo requisito operativo. No se hicieron pruebas blockchain reales ni suites globales.

Pendientes: ACK externo e idempotencia integral, recuperacion y no-rebroadcast con RPC real, version historica 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 E2E sin certificar. Avance historico 82% implementado, 18% pendiente. No aplicar aun.

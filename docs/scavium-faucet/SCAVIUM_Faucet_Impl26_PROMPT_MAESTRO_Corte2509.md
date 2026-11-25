# SCAVIUM Faucet Implementacion 26 — prompt maestro autocontenido corte 2506
Proyecto scavium-netgen; base aplicada por usuario: incremental 2404. Este ZIP es acumulativo 2405–2506, no aplicar aun. Respetar contrato: iteraciones internas reales, codigo y pruebas, auditoria estatica append-only, docs prompt/handoff/proxima tarea, informar % y pendientes, no pedir aplicar antes de cierre general.
## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2 linux/amd64, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GOMODCACHE cache offline. Archivo compartido scavium-go123-dependencies-impl26-v2.zip con 166 modulos. En esta sesion cache /mnt/data/work2405/modcache. No cambiar dependencias sin justificar compatibilidad.
## Estado
Corte 2504: ACK sin hash rechazado. Corte 2506: duplicado de hash dentro de un mismo lote bloqueado antes del segundo ACK; fakes de tests actualizados. Estimacion historica 82% implementado, 18% pendiente, 0/46 contratos formalmente certificados. No confundir tests focalizados con certificacion integral.
## Pendientes
Fencing multiproceso RPC/journal/ACK, crash en SQLite Commit, reorg/finalidad, testigos PX1.1 PX1.2 PX1.3 PX6.1, 46 contratos y suites SQLite/global. Prohibido ejecutar pruebas reales de wallet/blockchain/fondos sin autorizacion.


## Corte 2509 — continuidad incremental

Base aplicada por usuario: 2404; ZIP acumulativo de 2405 a 2509. El último ZIP 2506 se tomó como base de acumulación.

Iter2507-2508: verificación SQLite real de propiedad de hash después de reinicio, tres estados históricos, variantes de casing y ocho conexiones independientes; pruebas normales y race PASS. No hubo cambios de producción: las barreras de Ack 2157/2158 ya existen.

Pendientes: cierre de fencing RPC/journal/ACK en todos los crash points; commit interno SQLite; reorg/finalidad; testigos PX1.1/PX1.2/PX1.3/PX6.1; certificación formal 46 contratos; suites SQLite/global. Porcentaje histórico 82% implementado / 18% pendiente, no incrementado.

Entorno Go 1.23.2 y dependencias offline del proyecto: archivo compartido scavium-go123-dependencies-impl26-v2.zip (166 módulos), usar GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off y GOMODCACHE offline. No ejecutar pruebas reales blockchain/wallet/fondos antes del cierre y autorización.

Siguiente tarea 2510: contrastar evidencias existentes con la matriz formal de 46 contratos, priorizar defectos funcionales verificables y escenarios de finality/reorg sin RPC real; evitar regresiones aisladas redundantes. No aplicar aún el ZIP.

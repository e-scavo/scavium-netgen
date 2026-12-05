# AUDITORÍA — Impl26 PhaseX Corte6488.23 (2026-12-05)

**Fuente efectiva**: ZIP del usuario `scavium-netgen-phaseX.impl26.iter6429-6488.22.implementado.zip`.
Se leyó PROMPT_MAESTRO, HANDOFF, PROXIMA_TAREA, AUDITORÍA .22 y static audit;
se confirmó la ejecución local de la matriz .22 con la caché offline existente.
Ninguna versión .23 aplicada aún por el operador; delta sobre .22.

**Ciclo 1 — PX6.1 lectura dual**: se incorporó segundo RPC opcional al verificador
read-only .21/.22; cada endpoint revalida chain ID, tx, receipt, canon en dos
lecturas y profundidad. Primer fixture de divergencia de hash falló con
`canonical block height: missing hex quantity` porque devolvía objeto incompleto;
se corrigió el fixture y 17 tests PASS, incluidos desacuerdos chain/hash/head,
URLs RPC iguales y no-HTTPS. Sin operación mutadora, sin tokens en salida.

**Ciclo 2 — PX5.4 proceso real**: nuevo test Go en app con SQLite temporal
migrada, una transacción confirmada y dos cuarentenas, sucesión de tres hijos
que ejecutan startup/preflight/worker.Run con sender prohibido. Primer harness
falló por `Signal(nil)` inválida: corregido a `syscall.Signal(0)`. Segundo
harness pretendía ejecutar DequeueBatch justo después de SIGKILL cuando el
fence durable seguía activo: cambiado a inspección de estado SQL read-only.
Tercera versión alteró un `expires_at` sin dueño (sentinel) y obtuvo
`corrupt reconciliation fence`: corregido para solo simular expiración de un
lease CON dueño en DB temporal; preservar el sentinel de lease liberado.
Tras estas correcciones, tres repeticiones PASS. Nunca modificar fences reales.

**Ciclo 3 — fallo cerrado y referencias históricas**: al introducir una NUEVA
reserva `sending` desconocida, el siguiente proceso rechaza startup mientras
mantiene confirmado y cuarentenas intactos. Se ejecutaron 6 pruebas históricas
focales (SIGKILL, ACK committed/lost response, failover RPC ambiguo, reorg,
hand-off); PASS. Se verificó el método real worker.Run, sin llamadas de envío.

**Ciclo 4 — consolidación**: script focal `.23` combina nuevas pruebas Go
`-count=3`, históricos `-count=2`, vieja matriz .22 y 17 tests Python.
Resultado PASS. `go vet` app/worker/chain/sqlite/maintenance PASS y py_compile
PASS. No suites generales/race, no fondos, no APIs de mutación, no VPS.

**Seguridad/alcance**: no cambia código Go productivo, SQL 001–111 ni
configuración, signer, gas/nonce, watcher, broadcast, ACK, fences, journaling,
ni go.mod/go.sum. Dos RPCs no certifican finalidad BFT por sí solos. SIGKILL
local de un proceso test no representa restart autorizado de servicio real.
El método de expiración artificial solo actúa en DB temporal. Las dos
cuarentenas históricas no autorizan reabrir ni reenviar reclamos.

**Cierre**: hito nominal E2E 1 SCAV confirmado sigue PASS real; PX5.4 completo
NO cerrado (falta aceptación restart real); PX6.1 NO cerrado (falta evidencia
independiente de RPC/finalidad), PX5.2 matriz Web/API aún pendiente. Porcentaje
global histórico 82%/18% sin recálculo y X.5 sin denominador auditado.
**Decisión:** aplicar delta 6488.23 en DEV; no desplegar en VPS sólo por tests
ni reiniciar/testear pagos. Siguiente trabajo: criterios operativos de cierre.

**Ciclo 5 — flake histórica en matriz agrupada, corregida antes de entregar**:
la primera corrida de script completo detectó que
`TestFullCycle3002WorkerJournalAckWatcherReorgRestart` quedaba `sent` tras
una única ventana de watcher de 90ms. El test aislado `-count=5` PASS, lo
que señaló dependencia temporal del harness. Se modificó **solo el test
histórico**, para permitir hasta ocho ciclos frescos de polling de 90ms y
exigir el estado durable `confirmed`, sin flexibilizar la validación del
recibo, el journal ni el conteo `calls==1`. El test corregido pasó
`-count=10`, y el runner .23 completo se repitió con `set -euo pipefail` y
**QA_EXIT=0**. La corrida fallida anterior no se contabiliza como PASS.

# Proxima tarea — iteracion 2507
1. Inspeccionar invariantes de unicidad de hash entre claims en SQLite Store.Ack y journal signed_transaction_attempts.
2. Diseñar prueba multiproceso que persista dos claims con mismo hash; comprobar rechazo atomico y no requeue.
3. Extender a reinicio/reconciliacion y SIGKILL en frontera ACK; corregir codigo de produccion solo si evidencia defecto.
4. Avanzar matriz de 46 contratos y testigos offline; correr suites segmentadas y registrar tiempos.
5. Actualizar auditoria append-only y empaquetar acumulativo desde 2404; no ejecutar fondos reales ni pedir aplicacion antes de cierre.


## Corte 2509 — continuidad incremental

Base aplicada por usuario: 2404; ZIP acumulativo de 2405 a 2509. El último ZIP 2506 se tomó como base de acumulación.

Iter2507-2508: verificación SQLite real de propiedad de hash después de reinicio, tres estados históricos, variantes de casing y ocho conexiones independientes; pruebas normales y race PASS. No hubo cambios de producción: las barreras de Ack 2157/2158 ya existen.

Pendientes: cierre de fencing RPC/journal/ACK en todos los crash points; commit interno SQLite; reorg/finalidad; testigos PX1.1/PX1.2/PX1.3/PX6.1; certificación formal 46 contratos; suites SQLite/global. Porcentaje histórico 82% implementado / 18% pendiente, no incrementado.

Entorno Go 1.23.2 y dependencias offline del proyecto: archivo compartido scavium-go123-dependencies-impl26-v2.zip (166 módulos), usar GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off y GOMODCACHE offline. No ejecutar pruebas reales blockchain/wallet/fondos antes del cierre y autorización.

Siguiente tarea 2510: contrastar evidencias existentes con la matriz formal de 46 contratos, priorizar defectos funcionales verificables y escenarios de finality/reorg sin RPC real; evitar regresiones aisladas redundantes. No aplicar aún el ZIP.

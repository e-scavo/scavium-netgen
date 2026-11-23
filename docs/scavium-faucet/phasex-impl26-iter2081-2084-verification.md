# PhaseX impl26 — iteraciones 2081–2084

Base: acumulativo 1956–2080 sobre corte 1955. Este documento describe solo los cambios del bloque.

- 2081: revalidar ownership inmediatamente después de BlockNumber, antes de iniciar el primer TransactionReceipt.
- 2082: revalidar ownership inmediatamente después de TransactionReceipt, antes de analizar evidencia y consultar headers canónicos. La comprobación terminal preexistente se conserva.
- 2083: dos regresiones adversariales con revocación simulada durante RPC de altura y recibo. El error del guard se propaga y no se continúa el ciclo.
- 2084: suites completas chain y faucet con race: PASS (chain 2.238 s, faucet 23.237 s). Suite completa chain sin race: PASS.

Alcance: mejora de fencing del watcher; no constituye cierre integral del lease multiproceso, X.7, finality/reorg ni E2E. No se repitió la suite completa SQLite ni el race global del repositorio. No aplicar hasta cierre integral y aceptación.

# SCAVIUM Faucet impl26 — corte 2715


## Corte 2715 — SIGKILL a traspaso de ownership (2026-11-25)
- 2713: prueba multiproceso real que termina el emisor con SIGKILL y verifica la transferencia durable a reconciliacion con recibo canonico exitoso.
- 2714: recibo ausente o confirmaciones insuficientes NO liberan barrera.
- 2715: recuperacion single-use, journal pendiente, sin ACK ficticio; se adquiere fencing de reconciliacion posteriormente.
- Durante el desarrollo hubo FAIL inicial por fixture aleatoria diferente en padre e hijo; se corrigio leyendo tx_hash persistido.
- Evidencia: go test sqlite -run 'TestBroadcast(2705|2706|2707|2708|2709|2710|2712|2713)' -count=3 PASS; go vet sqlite PASS.
- No hay modificacion de produccion en 2713-2715; son pruebas de integracion y documentacion. No se certifica ACK final ni se ejecuta RPC blockchain real.
- Base aplicada 2611. Avance historico 82% / 18% pendiente; 0/46 E2E. No aplicar todavia.
- Pendiente prioritario: integrar reconciliacion y ACK durable sin rebroadcast; luego v0, finality/reorg, PX1.1/1.2/1.3/6.1.

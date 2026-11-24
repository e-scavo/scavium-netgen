# SCAVIUM Faucet - Implementacion 26 - corte WIP 2251

Base aplicada: 2242. Diferencial acumulativo pendiente: 2243-2251. NO APLICAR aun.

## Cambio real 2251

La verificacion de cardinalidad global introducida en 2250 no detectaba un trigger que eliminara una observacion anterior e insertara dos reemplazos durante la escritura de la nueva observacion. La transaccion ahora captura el maximo ID previo y verifica que sobrevivan todas las filas con ID hasta ese limite, ademas de exigir que el nuevo ID supere ese maximo y que el conteo total aumente exactamente en uno. El control se realiza bajo la reserva de escritura SQLite y antes del commit.

## Evidencia local

PASS: go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation2251'
PASS: go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation(224[678]|2249And2250|2251)'
Entorno: Go 1.23.2, GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
Suite global y pruebas blockchain/Wallet reales: NO EJECUTADAS.

## Pendientes

La comprobacion de IDs historicos no detecta alteraciones in-place de filas anteriores. Proximo hito: preservar el contenido de evidencia historica durante INSERT, luego integrar recuperacion multiproceso X.7, crash/SIGKILL, journal/Ack, no doble payout, finality/reorg, paridad SQLite/in-memory y contratos X.1-X.7. Estimacion historica conservadora 82% implementado, 18% pendiente, sin certificacion E2E.

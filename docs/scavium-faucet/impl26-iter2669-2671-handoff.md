# SCAVIUM Faucet — implementación 26, corte 2671

Base: ZIP acumulativo 2405–2668. Entrega: 2405–2671.

## Iteraciones realizadas
- 2669: el journal SQLite rechaza antes de abrir transacción cualquier pago firmado dirigido a la dirección cero. Afecta también filas históricas v0, sin modificar sus contratos económicos.
- 2670: regresiones de pagos nativos legacy y llamadas EIP-1559 con calldata a la dirección cero; se verifica ausencia de intento firmado persistido.
- 2671: las regresiones multiproceso 2659–2664 revelaron que `signedFixture93` construía pagos a la dirección cero. Se corrigió el fixture para usar un destinatario real, preservando los escenarios de crash/ACK.

## Evidencia
Go 1.23.2; GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, caché offline. `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestJournal(2659|2660|2661|2662|2663|2664|2667|2668|2669)' -count=2 -timeout 120s`: PASS. `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS. No suites generales ni blockchain real.

## Pendiente y siguiente tarea
No se ha cerrado la difusión RPC → journal → ACK con reinicio multiproceso, fencing atómico durante Send, recuperación canónica sin rebroadcast, finality/reorg, versión 0 integral, PX1.1/PX1.2/PX1.3/PX6.1. E2E 0/46. Estimación histórica 82% implementado, 18% pendiente. **No aplicar todavía**.
Prioridad: integrar EthSender con SQLite y un RPC de pruebas que permita interrumpir el proceso en el límite de difusión; verificar persistencia, sucesor y ACK, y corregir defectos encontrados.

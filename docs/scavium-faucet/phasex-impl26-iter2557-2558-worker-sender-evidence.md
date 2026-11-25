# Implementacion 26 — Iteraciones 2557-2558: evidencia de sender previa al ACK

## Alcance y causa
En el circuito RPC -> ACK, el worker comprobaba el hash de un Send exitoso pero no rechazaba metadatos contradictorios que el adaptador devolviera para otro destinatario, importe o token. Un ACK basado en esos datos podia atribuir evidencia ajena a la reserva actual.

## Cambio de produccion
`worker.go`: `validateSenderPayoutEvidence2557` valida cada campo de evidencia no vacio contra el reclamo reservado. Se ejecuta despues del Send y antes del ACK. Una contradiccion es ambigua post-broadcast: detiene el lote, mantiene la reserva `sending`, no ejecuta Fail ni ACK, y exige reconciliacion. La compatibilidad de adaptadores historicos que solo devuelven hash se conserva; esos campos ausentes no constituyen prueba positiva. El sender real devuelve todos los campos.

## Pruebas reales en este entorno
- `go test ./cmd/scavium-faucet/internal/worker -count=2 -timeout 90s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/worker -count=2 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- Adversariales: destinatario, importe, tipo/direccion/ID/simbolo/decimales del token contradictorios; sin ACK/Fail; resultado consistente y legacy hash-only: PASS.
- Go 1.23.2, `GOMODCACHE=/mnt/data/impl26-offline-cache`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`.

## Limites
No se realizo suite SQLite integral ni pruebas reales blockchain/wallet/fondos. No demuestra cierre multiproceso RPC -> journal -> ACK. La validacion de campos ausentes en adaptadores legacy sigue dependiendo del contrato del sender y de la validacion durable SQLite.

## Estado y siguiente prioridad
Estimacion historica 82% implementado, 18% pendiente; 0/46 contratos E2E certificados. Siguiente: cierre de invariantes y recuperacion entre procesos RPC -> journal -> ACK, puntos de interrupcion SQLite Commit, finalidad/reorg y PX1.1/PX1.2/PX1.3/PX6.1. No aplicar este incremental hasta cierre funcional mas amplio.

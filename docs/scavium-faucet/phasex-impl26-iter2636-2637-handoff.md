# SCAVIUM Faucet PhaseX impl26 — corte 2637

## Base y entrega
- Base: ZIP acumulativo 2405–2635 proporcionado por el usuario.
- Salida: ZIP acumulativo 2405–2637, sin necesidad de aplicar cortes intermedios.
- Go 1.23.2, GOPROXY=off, GOTOOLCHAIN=local, caché de dependencias offline.

## Hitos
- 2636: se corrigieron dos rutas de limpieza del worker (error del adaptador con reservas devueltas; violación de cardinalidad de reserva única). Si una reserva devuelta tiene `Transaction != nil`, no se libera como no enviada; se devuelve error explícito de reconciliación. Las demás reservas sin evidencia pueden seguir su limpieza segura.
- 2637: cancelación después de reservar una identidad con evidencia de transacción: no liberar, no emitir, conservar error de cancelación y de reconciliación. Prueba focalizada.

## Pruebas ejecutadas
- `go test ./cmd/scavium-faucet/internal/worker -run 'TestWorker263[67]' -count=3 -timeout 60s` PASS.
- `go vet ./cmd/scavium-faucet/internal/worker` PASS.
- No se ejecutaron suites integrales ni pruebas reales de blockchain/wallet/fondos, reservadas para el entorno local del usuario tras la decisión de aplicar.

## Limitaciones y próximos pasos
- No se certificó circuito multiproceso completo RPC → journal → ACK.
- Revisar rutas adicionales de error/cancelación donde un adaptador externo devuelva transacciones preexistentes, especialmente la reconciliación de procesos y el cierre durable de ACK.
- Pendientes históricos: política de reservas versión 0, finality/reorg, PX1.1, PX1.2, PX1.3, PX6.1 y certificación E2E 46 contratos.
- Porcentaje histórico: 82% implementado / 18% pendiente; sin cambio al no cerrarse un bloque funcional completo.
- No aplicar todavía el incremental; continuar acumulando.

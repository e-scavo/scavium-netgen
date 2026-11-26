# Implementación 26 — corte de trabajo 2864 (NO APLICAR)

Base aplicada: 2822. Incremental diferencial acumulativo: 2823–2864.

## Implementación realizada
- 2863: validación fail-closed de caracteres ASCII de control en ID de reclamos `queued`, incluyendo diferidos.
- 2864: validación de UTF-8 correcto para ID de reclamos almacenados como TEXT en SQLite.
- Ambos controles preceden cualquier transición de reserva y preservan lectura histórica permisiva fuera de `DequeueBatch`.

## Evidencia
- Go 1.23.2 offline: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestLegacy286[0-4]' -count=3 -timeout 90s` PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- No se ejecutó suite integral, race integral ni blockchain RPC externo.

## Pendiente
- Reservas históricas v0: cierre integral y transiciones.
- Finality/reorg transversal, contratos PX1.1/PX1.2/PX1.3/PX6.1.
- RPC blockchain real, ACK externo y 46 certificaciones E2E (0/46).
- SQLite 32/32 grupos PASS históricos por lotes, sin nueva suite integral en este corte.
- Estimación histórica 82% implementado / 18% pendiente, no recalibrada.

No solicitar aplicación hasta cierre funcional más amplio. Mantener ZIP incremental acumulativo desde 2822, auditoría append-only y pruebas focalizadas; pruebas full al aplicar en entorno usuario.

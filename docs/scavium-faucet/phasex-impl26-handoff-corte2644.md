# SCAVIUM Faucet — Implementación 26 — Handoff corte 2644

## Base y entrega
- Base real: ZIP acumulativo `scavium-netgen-phaseX.impl26.iter2405-2641.zip`.
- Entrega: ZIP acumulativo `scavium-netgen-phaseX.impl26.iter2405-2644.zip` (repositorio completo, no aplicar todavía).
- Se preserva el historial de `phasex-impl26-static-implementation-audit.md` y los documentos anteriores.

## Hitos realizados
- **2642**: revalidación canónica tras reservar un claim y antes de invocar `Sender.Send`, cuando se optó por `WithConfirmedRecovery422`. Ante error se retiene el claim, no se libera/reencola ni se emite.
- **2643**: regresiones de rechazo y éxito; actualización de expectativas de tests históricos que contaban comprobaciones antes de la reserva.
- **2644**: cancelación en la nueva barrera no produce broadcast/ACK/Fail.

## Verificación real
- Go 1.23.2 y caché offline de 166 módulos.
- `go test ./cmd/scavium-faucet/internal/worker -run 'TestWorker(264[234]|48[456]|47[89]|42[234]|432|263[678])|TestWorker.*Recovery' -count=3 -timeout 90s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- Suites generales, blockchain/Wallet/fondos y certificación E2E: no ejecutadas por acuerdo.

## Pendientes y próxima tarea
- Cerrar integración multiproceso RPC → journal → ACK con fencing durable, caída de proceso, recuperación y no retransmisión. La nueva revalidación no elimina la ventana entre comprobación y broadcast.
- Definir política integral para reservas históricas versión 0; finality/reorg; PX1.1, PX1.2, PX1.3 y PX6.1; certificación formal de 46 contratos (0/46).
- Estimación histórica no recalibrada: 82% implementado, 18% pendiente.
- **No aplicar aún**; continuar incrementales acumulativos. Las suites generales las ejecutará el usuario localmente cuando se acuerde aplicar.

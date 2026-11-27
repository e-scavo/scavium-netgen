# SCAVIUM Faucet — Implementación 26, iteraciones 3110–3114

Base aplicada del usuario: **3020**. Entrega acumulativa: **3021–3114**. No aplicar todavía.

## Hito funcional 3110 — auditoría canónica después de reservar

Se identificó una brecha TOCTOU: la auditoría canónica inicial se ejecutaba antes de la reserva durable, pero no se repetía en el límite inmediatamente anterior a `Sender.Send`. Una reserva puede coincidir con cambios de evidencia canónica entre procesos. `worker.processBatch` repite ahora `canonicalAudit` después de reservar y después de `confirmedRecovery`, si ambos están configurados. Un error retiene la reserva para reconciliación y bloquea el envío; la cancelación también impide enviar. No se modifica el comportamiento cuando la auditoría optativa no está configurada.

## Iteraciones 3111–3113 — regresiones y compatibilidad

- 3111: prueba de cancelación durante auditoría post-reserva; no hay `Send`.
- 3112: prueba de auditoría post-reserva exitosa; el envío legítimo sigue funcionando. Se actualizaron dos regresiones históricas (2969, 2974) para contar la nueva auditoría antes del primer envío. En una primera ejecución fallaron por su antigua expectativa; se corrigieron y se ejecutó el paquete completo.
- 3113: prueba combinada de recuperación confirmada y auditoría canónica: orden `recovery, audit, recovery, audit` a ambos lados de la reserva. Error post-reserva detiene `Send`.

## Evidencia realmente ejecutada

- `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/worker`: PASS.
- `go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/worker`: PASS.
- `go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/worker`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- Go 1.23.2, caché de dependencias offline, `GOTOOLCHAIN=local`.

## 3114 — auditoría y entrega

Actualizar auditoría estática y documentación de continuidad; empaquetar únicamente los archivos nuevos o modificados acumulados desde 3020. No se ejecutó la suite integral SQLite ni aceptación E2E. No interpretar el PASS del worker como validación EVM real.

## Pendientes

PX6.1 aceptación integral normal/race; SQLite integral normal/race (usuario ejecutará al aplicar); PX1.3 snapshots históricos auténticos; PX1.1/PX1.2 evidencia semántica; EVM finality/reorg real; 46 contratos E2E sin certificación formal. Global histórico **82% implementado / 18% pendiente** sin recalibración; X.5 sin porcentaje verificable. Próximo hito **3115**: profundizar contratos funcionales de recuperación y PX6.1, no nuevos verificadores salvo necesidad concreta.

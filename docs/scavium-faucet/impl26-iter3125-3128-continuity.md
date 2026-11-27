# Implementacion 26 - Continuidad 3125-3128

## Impl26 iteraciones 3125-3128 — revision temporal durable de reservas
- **3125:** `validUnsentReservation2652` ahora rechaza reservas con `UpdatedAt` anterior a `CreatedAt` cuando ambas fechas estan presentes. El rechazo es fail-closed: no se envia la transaccion ni se libera automaticamente la reserva malformada, para preservar reconciliacion durable.
- **3126:** pruebas de reserva individual y lote malformado con y sin error del adaptador; compatibilidad con timestamps historicos ausentes, fechas iguales y representaciones de zonas horarias distintas del mismo instante.
- **3127:** ejecucion real con Go 1.23.2 offline: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/worker` PASS, `go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/worker` PASS, `go vet ./cmd/scavium-faucet/internal/worker` PASS.
- **3128:** consolidacion de auditoria y ZIP acumulativo desde base aplicada 3020. No se ejecutaron SQLite integral, PX6.1 integral ni los 46 contratos E2E.
- **Pendientes:** SQLite integral normal/race (usuario ejecutara cuando se autorice aplicar), PX6.1 integral, PX1.3 snapshots autenticos, PX1.1/PX1.2 semantica, EVM finality/reorg real y 46 E2E formales. Estimacion historica global 82% implementado/18% pendiente, sin recalibracion; X.5 sin porcentaje verificable. **No aplicar aun**.

## Siguiente tarea
Continuar desde 3129 con auditoria funcional de autorizacion de pagos y evidencia durable; no sustituir implementacion por pruebas auxiliares. Mantener acumulativo desde 3021 sobre 3020 aplicado.

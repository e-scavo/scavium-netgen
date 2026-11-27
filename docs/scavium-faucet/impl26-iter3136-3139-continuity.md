# SCAVIUM Faucet — Continuidad 3136–3139


## Corte 3139 — Iteraciones 3136–3139 (continuidad acumulativa desde 3020)
- 3136: se impide autorizar envío o liberar automáticamente reservas cuyo `NextAttemptAt` sea anterior a `CreatedAt` no nulo; se preserva compatibilidad de campos ausentes.
- 3137: regresiones de compatibilidad y respuestas parciales del adaptador; suite completa `worker` PASS.
- 3138: regresión del camino de reserva única y ejecución `go test -race -count=3 ./cmd/scavium-faucet/internal/worker` PASS; `go vet` del paquete PASS.
- 3139: documentación, auditoría y ZIP incremental acumulativo.
- Base aplicada por usuario: 3020. Acumulativo no aplicado: 3021–3139. NO solicitar aplicación todavía.
- Pendiente: SQLite integral normal/race (a ejecutar por el usuario cuando se indique aplicar); PX6.1 aceptación integral; PX1.3 snapshots históricos auténticos; PX1.1/PX1.2 evidencia semántica; EVM finality/reorg real; 46 contratos E2E sin certificar.
- Porcentaje global histórico 82 % implementado / 18 % pendiente, NO recalibrado; X.5 sin porcentaje justificable.
- Próximo trabajo: inspeccionar y corregir contratos funcionales de recuperación/ACK/PX6.1; preparar handoff autocontenido por tamaño del chat.

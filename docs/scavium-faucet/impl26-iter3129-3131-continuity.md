# Impl26 — continuidad 3129–3131

Base aplicada: 3020. Incremental acumulativo sin aplicar: 3021–3131.

- **3129:** Se agrega a `validUnsentReservation2652` una condición fail-closed para reservas con `NextAttemptAt` posterior al instante de validación. Una cola defectuosa no puede adelantar la transmisión de un reintento programado; se conserva la identidad para reconciliación en lugar de enviarla o liberarla automáticamente.
- **3130:** Pruebas adversariales nuevas: respuesta individual, lote con reserva independiente, error/no error del adaptador, sin ACK ni `Send` ni liberación de la identidad afectada. Compatibilidad con fechas vencidas y `nil`. `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/worker` PASS; `go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/worker` PASS; `go vet ./cmd/scavium-faucet/internal/worker` PASS. Go 1.23.2, dependencias offline.
- **3131:** Auditoría y empaquetado acumulativo con verificación de CRC y comparación byte a byte de archivos.

**No se ejecutó SQLite integral**, que el usuario realizará al autorizar aplicación. No se certifican PX6.1 integral, PX1.3 histórico, PX1.1/PX1.2 semántico, EVM finality/reorg ni 46 E2E. Avance histórico global 82%/18%, no recalibrado; X.5 sin medición justificable. **No aplicar todavía.**

**Próximo hito 3132:** continuar cierre funcional de autorización y recuperación, con mayor amplitud de escenarios y no solamente verificadores. Considerar migración de chat por volumen, preparando prompt maestro y handoff autocontenidos antes de cambiar.

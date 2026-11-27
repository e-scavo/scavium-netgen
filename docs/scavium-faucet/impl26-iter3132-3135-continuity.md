# SCAVIUM Faucet — continuidad 3132–3135


## Iteraciones 3132–3135 (corte acumulativo sin aplicar)
- **3132:** Corrección funcional de `validUnsentReservation2652`: rechaza `CreatedAt` y `UpdatedAt` futuros en reservas devueltas por adaptadores. Una reserva con revisión futura no puede autorizar `Send` ni liberación automática; permanece para reconciliación. Se mantienen compatibles las fechas ausentes de registros históricos.
- **3133:** Nuevas pruebas `worker_future_revision_iter3132_test.go` cubren ambos campos, lotes con identidad independiente, error y éxito del adaptador, reserva individual y compatibilidad con fechas históricas. `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/worker` PASS.
- **3134:** `go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/worker` PASS; `go vet ./cmd/scavium-faucet/internal/worker` PASS. Go 1.23.2 y cache offline.
- **3135:** Actualización acumulativa de auditoría y de los TRES documentos (prompt maestro, handoff y próxima tarea); ZIP acumulativo desde base aplicada 3020, sin requerir aplicar cortes intermedios.
**Estado:** Base aplicada 3020; incremental 3021–3135 SIN APLICAR. SQLite integral normal/race será ejecutada por el usuario al autorizar aplicación. PX6.1 integral, PX1.3 históricos, PX1.1/PX1.2 semánticos, EVM finality/reorg y 46 E2E siguen pendientes. Global histórico 82%/18% sin recalibrar; X.5 sin porcentaje fiable. NO APLICAR todavía.
**Próxima tarea 3136:** revisión y cierre funcional de las invariantes de reservas, ACK y recuperación, priorizando escenarios con pruebas reales y preparando migración de chat autocontenida.

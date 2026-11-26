# SCAVIUM Faucet Impl26 — handoff corte 2858

Base aplicada: 2822. ZIP acumulativo 2823–2858. NO APLICAR todavía.

## Producción nueva 2857
En `cmd/scavium-faucet/internal/store/sqlite/store.go`, `DequeueBatch` valida la cronología canónica y clases SQLite de TODA la cola antes de reservar, incluyendo deadlines de reclamos diferidos. Falla cerrado para BLOB/fechas inválidas y no realiza mutaciones parciales.

## Pruebas 2857–2858
`legacy_queued_chronology_iter2857_test.go` verifica corrupción en cinco escenarios y la elegibilidad de un reclamo frente a un diferido válido. Pruebas focalizadas legacy, reorg y dequeue PASS con `-count=3`; go vet SQLite PASS antes de añadir el test 2858. Sin suite integral nueva, sin E2E externa.

## Estado
SQLite 32/32 PASS histórico por lotes 2855; no revalidado integralmente. E2E 0/46. Avance global histórico 82% / 18% pendiente (no recalibrado). Reservas v0, finality/reorg transversal, PX1.1/PX1.2/PX1.3/PX6.1, RPC real y ACK externo siguen abiertos. Priorizar producción y pruebas focalizadas; suite full a cargo del usuario cuando se aplique un corte funcional cerrado.

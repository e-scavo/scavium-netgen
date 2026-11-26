# SCAVIUM Faucet — Implementación 26 — corte 2866

- Base efectivamente aplicada: 2822. Incremental acumulativo diferencial: 2823–2866. **No aplicar todavía**.
- Iter2865: integridad UTF-8 en los campos TEXT de metadatos, token y destinatario en toda la cola antes de reservar, incluidos diferidos; sin reserva parcial.
- Iter2866: regresión positiva de Unicode válido; no imponer ASCII a metadatos legítimos.
- Evidencia: `go test -count=3 -timeout 120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestLegacy286[0-6]|TestDequeueBatch'` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS, Go 1.23.2 y GOMODCACHE offline.
- No se ejecutó suite SQLite completa ni E2E externos, por acuerdo con el usuario.
- Avance histórico estimado 82% / 18% pendiente, sin recalibración. E2E 0/46.
- Próxima tarea: abandonar el enfoque de validaciones aisladas y cerrar integralmente las transiciones de reservas v0 y finality/reorg con pruebas focalizadas; después PX1.1/PX1.2/PX1.3/PX6.1 y ACK externo. Mantener la auditoría estática append-only.

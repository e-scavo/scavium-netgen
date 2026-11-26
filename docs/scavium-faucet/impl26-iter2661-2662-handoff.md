# SCAVIUM Faucet Impl26 — iteraciones 2661–2662

Base: incremental acumulativo 2405–2660. Nuevo corte: 2405–2662.

## Hitos verificados

- 2661: proceso hijo termina en el checkpoint `precommit` de `PrepareSignedTransaction`. Otro proceso reabre SQLite, verifica ausencia de journal durable y puede preparar una nueva transacción sobre la misma reserva. La reserva permanece `sending`.
- 2662: proceso hijo termina en `postcommit` tras confirmar journal durable. Otro proceso reabre SQLite, observa un único intento no resuelto, no puede preparar una transacción alternativa y puede completar ACK con el hash exacto del journal. La reserva queda `sent`.

Se reutiliza el checkpoint privado de pruebas 2460, sin modificar rutas de producción. El hijo finaliza con `os.Exit(97)` para simular interrupción abrupta; el padre exige marcador de frontera y código de salida anormal. La prueba NO acredita difusión RPC, confirmación on-chain, fencing atómico durante Send ni E2E completo.

## Validación local

- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestJournal(2659|2660|2661)' -count=3 -timeout 120s` — PASS, con Go 1.23.2, GOMODCACHE offline y GOPROXY=off.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` — PASS.
- Suites generales y pruebas reales de blockchain diferidas por acuerdo.

## Pendientes / siguiente tarea

Integrar sender real con journal y ACK, incluir simulación de RPC ambiguo y reinicio de proceso con prueba de no retransmisión, y verificar fencing durable entre preflight y Send. Después: versión 0 histórica, finality/reorg, PX1.1/1.2/1.3/6.1 y 46 contratos E2E. Estimación histórica sin recalibrar: 82% implementado, 18% pendiente, 0/46 E2E certificados. No aplicar todavía.

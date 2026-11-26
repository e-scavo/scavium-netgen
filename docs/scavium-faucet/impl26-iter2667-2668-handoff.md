# SCAVIUM Faucet impl26 — corte 2668

## Corte 2667–2668 — no-op firmado y compatibilidad EIP-1559/ERC20

- Base acumulativa 2405–2666. Modificación de producción: `internal/store/sqlite/signed_attempts_iter77.go` rechaza antes de abrir la transacción SQLite una transacción firmada sin valor nativo ni calldata, incluso para reservas históricas versión 0. Evita persistir evidencia de un pago imposible y bloquear innecesariamente el journal.
- Regresiones `signed_noop_iter2667_test.go`: rechazo legacy sin efectos durables, rechazo EIP-1559 sin pago, aceptación EIP-1559 con calldata y valor nativo cero para no bloquear ERC20.
- Pruebas focalizadas `TestJournal266[78]|TestPrepareSignedTransactionRejectsInconsistentEvidence93` PASS x3, `go vet` SQLite PASS. Go 1.23.2, cache offline. Suites generales y blockchain real no ejecutadas.
- Sigue pendiente el cierre RPC → journal → ACK multiproceso con difusión real, fencing atómico de Send, SIGKILL en difusión, finality/reorg, versiones históricas y PX1.1/PX1.2/PX1.3/PX6.1. Certificación E2E 0/46; porcentaje histórico 82%/18%, sin incremento. No aplicar aún.

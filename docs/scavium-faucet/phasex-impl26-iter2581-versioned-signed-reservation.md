# Iteración 2581 — versión persistida de reserva y validación semántica

## Cambios verificados
- Migración 020: `signed_payout_reservation_version` con valor por defecto 0 y restricción 0/1. Las filas históricas permanecen en 0 incluso si tienen `token_id`.
- Los tres caminos de creación de reclamos del store escriben explícitamente versión 1, dentro de su transacción de creación.
- `PrepareSignedTransaction` lee versión y reserva en la misma transacción SQLite del journal. Para versión 1 valida transferencia nativa (destinatario, valor, ausencia de calldata) o ERC-20 (contrato, valor nativo 0, selector y ABI canónica de transfer, destinatario e importe). Rechaza contradicciones antes del INSERT.
- Se conserva la compatibilidad histórica de versión 0, sin inferir la versión a partir de token_id.
- Pruebas `signed_reservation_version_iter2581_test.go`: rechazo y posterior aceptación de nativo/ERC-20; legado 0; versión nueva 1; creación del store 1.

## Evidencia de pruebas
- `go test .../sqlite -run 'TestPrepare|TestAck|TestSigned|TestReservationVersion|TestCreateClaim|TestMigrate' -count=2`: PASS.
- `go test -race .../sqlite -run 'TestReservationVersion2581|TestPrepareSigned2581|TestPrepareSigned870' -count=2`: PASS.
- `go test .../chain -count=1`: PASS.
- `go vet .../sqlite`: PASS.
- No se ejecutó la suite SQLite integral ni E2E blockchain/Wallet/fondos.

## Riesgos y trabajo pendiente
- La columna de versión todavía puede ser alterada por SQL administrativo directo: se requiere protección de inmutabilidad con una migración de trigger compatible con el splitter SQL o un mecanismo equivalente, más pruebas de manipulación y recuperación. No declarar la versión a prueba de corrupción.
- Las reservas históricas versión 0 conservan la ruta antigua; hace falta política de cierre, reconciliación o migración explícita sin reinterpretarlas automáticamente.
- Falta RPC→journal→ACK multiproceso, crash en Commit, finality/reorg y contratos PX1.1/PX1.2/PX1.3/PX6.1; 0/46 E2E formalmente certificados.
- Estimación conservadora: 82% implementado, 18% pendiente; NO aplicar todavía este acumulativo.

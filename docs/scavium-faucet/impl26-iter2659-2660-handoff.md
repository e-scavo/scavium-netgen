# SCAVIUM Faucet Impl26 - corte 2660

Base: acumulativo 2405-2658. Se agregaron pruebas SQLite de procesos independientes en `cmd/scavium-faucet/internal/store/sqlite/journal_ack_process_iter2659_test.go`.

## 2659 - preparación persistente entre procesos
Un proceso prepara un intento firmado en SQLite y termina. Otro proceso abre la misma base y comprueba que la preparación competidora queda bloqueada (`ErrUnresolvedSignedTransaction`), que el claim sigue `sending`, y que el ACK de la evidencia persistida es idempotentemente rechazado en el segundo intento. La prueba **no** envía una transacción RPC: el ACK simula una decisión de transmisión ya verificada y no certifica finality.

## 2660 - ACK durable después de reapertura
Un tercer proceso abre la base luego de preparar y reconocer el intento y comprueba `sent`, exactamente una transacción y cero intentos sin resolver. No sustituye evidencia RPC canónica.

## Validación local
Go 1.23.2; dependencias offline; `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestJournal(2659|2660)' -count=3 -timeout 90s` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. No se ejecutaron suites generales.

## Corte y siguiente trabajo
Sin cambios en producción: estos hitos agregan pruebas de persistencia entre procesos, no fencing atómico alrededor de RPC Send. Sigue pendiente la integración real RPC->journal->ACK con corte SIGKILL, verificación canónica, fencing durable y ausencia de retransmisión, además de versión 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E (0 certificados). Estimación histórica sin cambios: 82% / 18%. No aplicar todavía.

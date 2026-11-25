# Implementacion 26 - Iteracion 2576


## Iteracion 2576 - Tipos EVM admitidos en el journal firmado

Cambio de produccion en `cmd/scavium-faucet/internal/store/sqlite/signed_attempts_iter77.go`: `PrepareSignedTransaction` solo acepta tipos legacy (0), access-list EIP-2930 (1) y dynamic-fee EIP-1559 (2). Rechaza EIP-4844 blob y EIP-7702 set-code antes de persistir el journal. Una reserva de faucet no autoriza publicar blobs ni modificar codigo de cuentas. La validacion de firma, hash, nonce, chain ID y gas intrinseco permanece vigente.

Nueva prueba `signed_tx_type_iter2576_test.go`: ambos tipos rechazados sin registros persistidos; posterior EIP-1559 valido aceptado. Regresiones `TestPrepareSigned|TestAck|TestSigned` dos repeticiones PASS; nuevas pruebas con `-race` dos repeticiones PASS; `go vet` SQLite PASS. No se ejecuto suite SQLite integral, blockchain real, Wallet ni fondos. No equivale a validacion semantica completa del payload ni cierre multiproceso.

Estado historico estimado: 82% implementado / 18% pendiente; E2E 0/46. Proxima prioridad: vincular transferencias nativas/ERC20 firmadas con reserva sin romper fixtures historicos, luego cierre RPC-journal-ACK, interrupciones Commit, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1. No aplicar aun; acumulativo desde 2404.

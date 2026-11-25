# Iteraciones 2586–2588 — protección durable de journal y claim

## Corte 2588 — barreras de identidad y retención del journal firmado
- Iter2586: migración 023 bloquea modificaciones SQL directas de claim_id, tx_hash, signed_tx, nonce, sender_address, chain_id y prepared_at de intentos de reservas versión 1. Permite updates idempotentes y resolved_at para ACK.
- Iter2587: migración 024 impide DELETE de signed_transaction_attempts de reservas versión 1, incluso después de ACK.
- Iter2588: migración 025 impide DELETE del claim versionado si tiene journal; evita el bypass del trigger de retención.
- Pruebas: `TestSignedJournal2586IdentityAnd2587DeleteFence` valida mutación de siete campos, idempotencia, ACK, rechazo de ambos DELETE, cierre/reapertura y persistencia.
- `go test .../sqlite -run 'TestSignedJournal2586|TestSignedEconomic258|TestReservationVersion258|TestPrepareSigned|TestAck|TestSignedAttempt' -count=2 -timeout 120s`: PASS.
- `go test -race .../sqlite -run 'TestSignedJournal2586|TestSignedEconomic258|TestReservationVersion258' -count=1`: PASS; `go vet .../sqlite`: PASS.
- Limitaciones: versión 0 histórica conserva contrato anterior; falta certificación integral RPC→journal→ACK multiproceso, interrupciones internas Commit, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 E2E. No suite SQLite integral ni blockchain/Wallet/fondos reales.
- Estimación conservadora 82% implementado / 18% pendiente, 0/46 certificados; NO aplicar todavía.

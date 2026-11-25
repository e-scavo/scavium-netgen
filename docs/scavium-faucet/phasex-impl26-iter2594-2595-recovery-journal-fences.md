# Iteraciones 2594-2595 - barreras de recuperacion

## Corte 2595 — cronologia de resolucion e identidad durable
- Iter2594: migracion 031 rechaza resoluciones de journal versionado con fecha anterior a prepared_at; usa julianday como barrera SQL de precision limitada. Validacion exacta de nanosegundos sigue en Go. La primera prueba fallo por el indice de un unico journal pendiente; se corrigio la preparacion del fixture y se reejecuto.
- Iter2595: migracion 032 rechaza INSERT versionado con signed_tx no BLOB o vacio, nonce negativo/no entero, chain_id no positivo/no entero, tx_hash o sender_address vacios/no texto. No sustituye la validacion criptografica de Go.
- Pruebas TestSignedResolution2594ChronologyAcrossReopen y TestSignedInsert2595IdentityShape, mas regresiones PrepareSigned, Ack, 2591 y 2593: PASS dos repeticiones. Race focalizado dos repeticiones: PASS. go vet SQLite: PASS.
- Se preserva compatibilidad de reservas historicas version 0. No se corrio suite SQLite integral ni blockchain/Wallet/fondos reales. Pendientes: RPC->journal->ACK multiproceso, crash dentro de SQLite Commit, legado 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 E2E. Estimacion conservadora 82% implementado, 18% pendiente, 0/46 certificados. NO aplicar todavia.
- Entorno Go 1.23.2 y dependencias offline del proyecto: scavium-go123-dependencies-impl26-v2.zip (166 modulos); GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GOMODCACHE offline.

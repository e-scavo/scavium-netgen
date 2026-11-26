# Corte 2992

## Corte 2989–2992 — compatibilidad nativa comprobada

- **2989:** prueba de producción sobre SQLite: la reserva nativa histórica conserva `token_id=native`, `token_type=native`, `token_decimals=18`. El worker/sender anterior rechazaba esa representación.
- **2990:** el worker acepta solamente las dos identidades nativas conocidas (`""/0` y `native/18`), sin aceptar mezclas ni IDs arbitrarios.
- **2991:** el sender aplica la misma validación para invocaciones directas.
- **2992:** el worker real ejecuta reserva SQLite → firma → journal → RPC HTTP controlado → ACK durable con `native/18`; tres repeticiones PASS.
- `go test` suites completas `chain` y `worker` PASS; `go vet` `chain`, `worker` y `store/sqlite` PASS. Suite SQLite completa no ejecutada.
- Se preserva base aplicada **2822** y diferencial acumulativo **2823–2992**, todavía NO APLICAR.
- 82% / 18% sigue siendo estimación histórica, 0/46 E2E certificados.

Siguiente: watcher HTTP RPC receipt y reorg con journal/ACK, luego nodo EVM controlado, PX1.3/PX6.1 y 46 contratos E2E.

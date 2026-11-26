# SCAVIUM Faucet Impl26 — iteraciones 2728 y 2729

- Base aplicada: 2611; acumulativo no aplicado: 2729.
- Producción: `EndSignedBroadcast` exige almacenamiento SQLite INTEGER/TEXT/TEXT y comparación exacta de claim_id y tx_hash antes de eliminar `broadcast_inflight` en la transacción de escritura. Falla conservadoramente y retiene el marcador.
- Pruebas: mutación BLOB de claim_id y de tx_hash, conservación del marcador y recuperación tras restauración; PASS x4 junto con pruebas seleccionadas 2712/2718/2720/2723/2726. `go vet` SQLite PASS.
- No certificado: ACK externo completo, cadena real, finality/reorg, reservas históricas v0, PX1.1/PX1.2/PX1.3/PX6.1, E2E 0/46.
- Estimación histórica: 82% implementado, 18% pendiente. No aplicar todavía.

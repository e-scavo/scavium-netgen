# Implementación 26 — corte 2792


## Corte 2792 — iteraciones internas 2790–2792 (26/11/2026)

- Base aplicada por el usuario: 2611. Este ZIP sigue siendo incremental diferencial acumulativo; no aplicar todavía.
- 2790: prueba integrada real de proceso hijo Linux que entra en BeginSignedBroadcast con journal firmado Ethereum y lock flock; otro proceso no puede recuperar mientras vive. SIGKILL real, recuperación mediante liveWorkerRecoveryPreflight2782 + liveStartupRecovery475 + reconciliación canónica real de producción, con RPC simulado. Se verifica estado confirmed, una sola confirmación durable, cero journal pendiente, cero marcadores y cero retransmisiones.
- 2791: en la misma recuperación posterior a SIGKILL se comprueban rechazos de chain ID incorrecto, receipt ausente y finality insuficiente; la barrera y el journal permanecen intactos. Después se acepta evidencia canónica válida.
- 2792: segundo ciclo y nuevo Store SQLite verifican persistencia durable sin duplicados ni retransmisiones.
- Archivo agregado: cmd/scavium-faucet/internal/app/live_worker_sigkill_iter2790_test.go. No hay modificación de producción en este corte: es una prueba de integración del flujo productivo existente.
- Ejecutado: go test app completo PASS; TestWorker2790 ×3 PASS; regresiones SQLite 2712/2768/2770 PASS; go vet app/sqlite PASS. Suite SQLite completa y go test -race app no terminaron dentro del tiempo de ejecución disponible: NO declararlos PASS.
- Estado histórico estimado: 82% implementado, 18% pendiente; E2E blockchain real 0/46. Esta prueba es integración con SQLite/OS reales y RPC simulado, no certificación blockchain real.
- Próximo: cerrar ACK externo/idempotencia, legacy reservas v0, finality/reorg integral, PX1.1/PX1.2/PX1.3/PX6.1 y E2E 46 casos; repetir suites amplias y race en entorno con tiempo suficiente.

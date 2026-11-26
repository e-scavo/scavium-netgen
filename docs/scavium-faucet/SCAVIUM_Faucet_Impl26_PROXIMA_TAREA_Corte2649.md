# SCAVIUM Faucet Impl26 — corte 2649 (acumulativo 2405–2649)

Base: ZIP acumulativo 2405–2646 proporcionado en esta conversación. No aplicado por el usuario.

## Iteraciones efectivas
- 2647: guard de producción para reservas post-envío/terminales (`sent`, `confirmed`, `failed`, `rejected`) antes de Send; fail-closed sin ACK ni Fail.
- 2648: la cancelación tras Dequeue también preserva dichas reservas para reconciliación, sin ReleaseUnsentClaim.
- 2649: compatibilidad probada para estados activos `queued` y `sending`; centralización del guard de estado.

## Evidencia local
- Go 1.23.2, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GOMODCACHE=/mnt/data/cache2612.
- `go test ./cmd/scavium-faucet/internal/worker -run 'TestWorker264[789]|TestWorker263[678]' -count=3 -timeout 60s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- No se ejecutaron suites generales ni blockchain/wallet reales.

## Pendientes / próxima tarea
1. Circuito RPC → journal → ACK multiproceso con fencing durable y crash recovery integrado; no se certificó en este corte.
2. Política integral de reservas históricas v0; finality/reorg.
3. PX1.1/PX1.2/PX1.3/PX6.1; certificación formal de 46 contratos (0/46).
4. Suites generales exclusivamente en entorno del usuario al aplicar incremental.

Avance histórico orientativo: 82% implementado / 18% pendiente. Sin aumento por esta ronda.
No aplicar todavía: continuar acumulando hasta cierre funcional más amplio.

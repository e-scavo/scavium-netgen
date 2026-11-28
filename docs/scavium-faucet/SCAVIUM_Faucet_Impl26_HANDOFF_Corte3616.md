# Handoff técnico — SCAVIUM Faucet Implementación 26 — corte 3616

## Base y procedencia
ZIP integral recibido del usuario: `scavium-netgen-phaseX.impl26.iter3616.zip`. Verificado con `unzip -t` sin errores. Contiene `scavium-netgen/go.mod` (`go 1.23.2`), fuentes Go, scripts y documentación. **El ZIP es la base 3616 aplicada; el siguiente parche debe ser relativo a ella.**

## Secuencia de correcciones recientes
| Corte | Motivo | Archivos / efecto | Validación conocida |
|---|---|---|---|
| 3614 | Fallos watcher 3000 y worker 3268 | Fixtures de outage RPC y TTL renewing | Focal PASS x5 local; usuario confirmó ambos PASS en shard posterior |
| 3615 | Fallos worker 2986 accepted y worker 3272 kill-receipt | Contextos de test ACK y lease/espera de proceso matado | Usuario: 2986 y 3272 PASS en shard 0024 |
| 3616 | Fallo full-cycle 3002 `ACK timeout: sending` | Ampliación de ventanas de fixture, sin modificación productiva | Auditoría: full-cycle x3, shard 0024 x1 y x3 PASS local offline |

**Advertencia:** estos cambios de fixtures no prueban ausencia de defectos productivos. El usuario está cansado de una cadena de correcciones de timeouts y pidió retomar implementación funcional.

## Fallos externos conocidos
- Log de shard 0024 sobre 3615: todos los casos hasta `TestFullCycle3002WorkerJournalAckWatcherReorgRestart` PASS; último FAIL a los 5.64s por `ACK timeout: sending`; total 239.921s. La corrección 3616 no tiene todavía certificación externa de la tanda completa en la conversación.
- Registro previo `go test ./... -timeout=1800s -count=1`: `TestIter1663SIGKILLAfterBudgetCommit` falló con resultado committed vacío; luego timeout general de 30m mientras corría `TestFence1147ContendingRenewingProcessRespectsHeartbeat`. Este log no es evidencia de que esos mismos defectos persistan en 3616.
- Verificador estándar independiente `scripts/verify-go-tests.sh impl26.3613.standard ./... --profile standard` coexistía con shards, cargando fuertemente el servidor. No confundir congestión con fallos semánticos; tampoco descartar fallos semánticos.

## Alcance no certificado
No hay PASS externo integral para 3616, ni suite general, ni `-race`, ni aceptación RPC EVM externa, ni X.5. Progreso histórico 82% global / 18% pendiente, X.5 no medido, 0/46 E2E externos certificados.

## Rutas clave
- `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`
- `scripts/verify-go-tests.sh`
- `scripts/verify-impl26-sqlite-shards.sh`
- `cmd/scavium-faucet/internal/store/sqlite/worker_watcher_http_iter3002_test.go`
- `cmd/scavium-faucet/internal/store/sqlite/worker_rpc_endtoend_iter2986_test.go`
- `cmd/scavium-faucet/internal/store/sqlite/worker_rpc_multiprocess_iter3272_test.go`
- `cmd/scavium-faucet/internal/store/sqlite/worker_rpc_fenced_acceptance_iter3268_test.go`

## Contrato de entrega
No cambiar numeración de Implementación 26; entregar solo archivos intervenidos/nuevos con rutas del repositorio, ZIP incremental acumulativo dentro de la próxima entrega; auditar, iterar realmente y documentar. Indicar cuándo aplicar. Evitar vueltas y pedir nueva información solo cuando sea imprescindible. El usuario quiere **continuar implementando**, no un nuevo ciclo de diagnóstico exclusivo de timeouts.

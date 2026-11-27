# Corte vigente 3158 — Implementacion 26 (SCAVIUM Faucet)

**Base aplicada: 3020. Incremental acumulativo NO aplicado: 3021–3158. NO APLICAR todavia.**

## Hitos 3155–3158

- **3155:** cambio de produccion en `cmd/scavium-faucet/internal/worker/worker.go`: antes del ACK, rechazar evidencia de transaccion creada antes de `claim.UpdatedAt` (ultima actualizacion durable de la reserva), aunque sea posterior a `claim.CreatedAt`. Conservar `sending` para reconciliacion; nunca Fail/requeue despues de Send.
- **3156:** regresion integrada de zonas horarias equivalentes y limites de nanosegundo; igualdad y posterioridad autorizan ACK; anterioridad lo impide.
- **3157:** suite worker normal PASS, `-race -count=3` PASS y `go vet` PASS con Go offline.
- **3158:** auditoria historica y ZIP acumulativo verificado.

## Estado y proxima tarea

Pendientes: PX6.1 aceptacion integral; PX1.3 snapshots historicos autenticos; PX1.1/PX1.2 evidencia semantica; EVM finality/reorg real; SQLite integral normal/race en entorno del usuario al autorizar aplicar; contratos E2E 0/46 certificados. **Avance global historico 82% / pendiente 18%**, sin recalibracion integral. **X.5:** porcentaje independiente no verificado.

Proximo hito **3159**: avanzar en reconciliacion/ACK de extremo a extremo y evidencia de aceptacion PX6.1; evitar reducir la implementacion a controles aislados. Conservar el ZIP acumulativo 3021–N y no pedir aplicacion hasta cierre general.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Archivo compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos. Usar `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off` y `GOMODCACHE` del cache offline. No confundir corte 3158 con base aplicada 3020.

---

## Historial previo preservado


# SCAVIUM Faucet — Implementacion 26 — corte 3178

**Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021-3178; reemplaza el acumulativo no aplicado 3021-3175. No solicitar aplicar hasta cierre funcional amplio.

## Iteraciones reales 3176-3178
- 3176: correccion funcional en `worker.go`: el timestamp de creacion de una transaccion enviada no puede ser anterior a la fecha durable `NextAttemptAt` del reclamo. Un resultado contradictorio bloquea ACK y preserva `sending` para reconciliacion, sin Fail ni reencolado. Se mantiene compatibilidad con fechas historicas ausentes.
- 3177: pruebas de frontera de un nanosegundo y equivalencia entre zonas horarias, mediante `worker_sender_retry_causality_iter3176_test.go`. `go test -count=1 -timeout=120s` de worker+chain PASS; `go test -race -count=2 -timeout=180s` de worker+chain PASS; `go vet` worker+chain PASS. Go 1.23.2, dependencias offline.
- 3178: auditoria, documentos de continuidad por corte y empaquetado acumulativo con verificacion CRC y comparacion byte a byte.

## Alcance y pendientes
El control causal posterior al envio esta verificado en los casos probados. No se certifico reconciliacion EVM real, PX6.1 integral ni SQLite integral.
PX6.1 aceptacion integral; PX1.3 snapshots historicos autenticos; PX1.1/PX1.2 evidencia semantica; EVM finality/reorg real; SQLite integral normal/race en entorno usuario; E2E 0/46 certificados. Proxima iteracion 3179: priorizar cierre de reconciliacion/ACK y PX6.1 con integracion, no solamente controles aislados.

**Avance global historico:** 82% implementado, 18% pendiente (sin recalibracion integral). **X.5:** sin porcentaje independiente verificable.

## Entorno Go 1.23.2 y dependencias offline del proyecto
`scavium-go123-dependencies-impl26-v2.zip` contiene 166 modulos; configurar `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE=<cache extraido>`. Las pruebas SQLite integrales quedan para el usuario al cierre acordado.

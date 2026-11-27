# Corte vigente 3165 — SCAVIUM Faucet, Implementacion 26

**Base aplicada 3020; incremental acumulativo 3021-3165 NO aplicado. NO solicitar aplicar hasta cierre general.**

## Iteraciones reales 3162-3165
- 3162: correccion de produccion `worker.go`: cuando `Transaction.TokenType` identifica explicitamente ERC20, `TokenDecimals=0` es un valor presente y debe coincidir con la reserva. Antes se interpretaba siempre como campo omitido y podia autorizar ACK contradictorio. Los adaptadores hash-only historicos permanecen compatibles.
- 3163: regresion integrada de cero incompatible, coincidencia, discrepancia no-cero y hash-only; worker+chain normal PASS.
- 3164: worker+chain `go test -race -count=3 -timeout=150s` PASS; `go vet` PASS con Go 1.23.2 y modulos offline.
- 3165: auditoria historica y empaquetado acumulativo con verificacion CRC y byte a byte.

## Estado, pendientes y proxima tarea
Global historico 82% implementado, 18% pendiente, no recalibrado. X.5: porcentaje independiente no verificable. Pendientes: PX6.1 aceptacion integral; PX1.3 snapshots historicos autenticos; PX1.1/PX1.2 evidencia semantica; EVM finality/reorg real; SQLite integral normal/race en entorno usuario cuando se acuerde aplicar; E2E 0/46 certificados. Proximo 3166: profundizar contratos funcionales de reconciliacion/ACK y aceptacion PX6.1, no limitarse a validadores aislados.

## Entorno Go 1.23.2 y dependencias offline del proyecto
ZIP compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos. `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE=<cache extraido>`. Conservar historia, decisiones, y tres documentos por corte.

---

## Historia anterior preservada


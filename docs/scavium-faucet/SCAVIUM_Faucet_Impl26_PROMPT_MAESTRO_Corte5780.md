# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5780

**Ultima base APLICADA 5580. Ultima GENERADA 5780 NO aplicada. Proxima iteracion 5781. Acumulativo pendiente 5581-5780. NO APLICAR TODAVIA.** Siguiente ZIP `scavium-netgen-phaseX.impl26.iter5581-N.zip` comparado SIEMPRE contra 5580, no solo contra 5768. Se requiere reconstruccion y CRC/SHA256 por archivo, SHA256 externo, tres documentos exactos, log y auditoria append-only sin reordenar prefijo historico.

## Avances efectivos de 5769-5780

- **5769/5770:** RED/GREEN de evidencia BLOB en SQLite Wallet. Lectura, consumo standalone y SELECT/commit de claims y registros exigen tipos TEXT para `id`, `address`, `nonce`, `message`, `created_at`, `expires_at`; commit exige consumed_at TEXT. BLOB con bytes parseables ya no puede autorizar proof. Nuevos tests PASS x3.
- **5771/5772:** RED/GREEN de fechas persistidas no parseables: Get y Consume devuelven `domain.ErrWalletChallengeInvalid`, no errores del parser RFC3339. PASS x3.
- **5773:** rechazo BLOB no reserva idempotencia, no consume prueba; restauracion de registro legitimo permite claim, replay y rechazo de reutilizacion, PASS x4.
- **5774/5775:** SQLite/Faucet/HTTP focal 110 principales +104 subpruebas PASS; `go vet -tests=false` ocho paquetes PASS y build Faucet PASS.
- **5776:** RED/GREEN por challenge ID con espacios: Create inserta un identificador que Get/Consume nunca aceptan. Ahora Create exige ID canonico; PASS x3.
- **5777:** barrido focal final 112 principales +104 subpruebas PASS, cero FAIL; `go vet` ocho paquetes PASS, `go build ./cmd/scavium-faucet/...` PASS, Go 1.23.2 offline.
- **5778-5780:** revision, documentacion append-only, integridad acumulativa, empaquetado. No se cuentan estas etapas como nuevas funciones de codigo.

## Restricciones y tareas

NO ejecutar SQLite integral, `-race` general ni E2E prolongados: usuario los corre localmente al aplicar. No alterar revocacion ordinaria verificada, fallback estatico, proxy/XFF, go.mod/go.sum sin motivo. Conservar migracion 069 hasta aceptacion local. Campaign1178 tiene falla previa reproducida en 5705; siete hashes historicos del manifiesto 5580 no coincidentes, no restaurar especulativamente. Dependencias v2 Go 1.23.2 offline.

Pendientes PX1 snapshots/aceptacion; PX5.1 topologia desplegada; PX5.2 Flutter Wallet final con captcha/riesgo/campanas/proof-IP/E2E; PX5.3 Ed25519 custodia y aprobacion independiente; PX5.4/PX6.1 EVM externo finality/reorg; PX5.5 pruebas integrales. **Global historico 82%/18% (+0 pp), X.5 no ponderado, cero hitos generales nuevos cerrados. NO APLICAR TODAVIA.**

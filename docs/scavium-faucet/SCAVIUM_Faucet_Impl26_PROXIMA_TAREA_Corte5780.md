# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5780

**Ultima APLICADA 5580. Ultima GENERADA NO aplicada 5780. Proxima iteracion 5781. NO APLICAR TODAVIA.** Entregar ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5581-N.zip`, diferencial desde 5580. Conservar historia audit append-only, tres documentos, log, manifiesto SHA256 y validaciones CRC/SHA externas.

## Proximos pendientes tecnicamente abordables

1. Priorizar cierres amplios claims/reconciliacion, E2E focal de Wallet/backend y contratos transaccionales, no solo endurecimientos de datos aislados. Probar RED/GREEN y compatibilidad real SQLite/memoria/HTTP. Explorar lector/consumidor de proof para APIs owner/campanas, no alterar idempotencia ni firma real.
2. Verificar los restantes consumidores de challenges Wallet (incluyendo APIs owner fuera del Store) respecto a tipos SQLite, cronologia y rechazo de prueba consumida; comprobar referencias y tests antes de cambiar. Exigir rechazos seguros sin invalidar IDs historicos legitimos.
3. Mantener sin modificar la revocacion ordinaria verificada, fallback de escritor estatico, politica XFF y controles de proxy. No revertir la prohibicion del fallback dinamico inseguro implementada en 5757.
4. Pendientes externos: PX1 snapshots reales y aceptacion; PX5.1 infraestructura proxy/firewall/XFF/roles; PX5.2 Flutter final/captcha/riesgo/campanas/proof-IP/E2E; PX5.3 custodia y rotacion Ed25519 con aprobacion independiente; PX5.4/PX6.1 EVM externo reorg/finality; PX5.5 SQLite integral/race general/E2E historicos, ejecutados localmente por usuario.
5. La migracion 069 (ya incluida desde 5705) requiere upgrade contra datos reales al aplicar. Campaign1178 FAIL preexistente en 5705 y siete hashes inconsistentes del manifiesto 5580: documentar, no inventar arreglos. Continuar Go 1.23.2 offline deps v2.

## Resultados ultimo corte

5769-5780 tres bloques focales corregidos: (1) contrato de tipos durables TEXT en todas las rutas de challenge SQLite, (2) errores de parseo normalizados ErrWalletChallengeInvalid, (3) Create challenge ID canonico y recuperacion idempotente. RED reales en los tres; GREEN y pruebas cross PASS: 112 principales +104 subpruebas en barrido final, ocho paquetes vet y build PASS. SQLite integral, race y E2E largos DIFERIDOS. Global 82%/18%, variacion +0 pp, X.5 sin ponderacion. **NO APLICAR TODAVIA.**

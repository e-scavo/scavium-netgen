# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5755

**Ultima base efectivamente APLICADA: 5580. Ultima entrega GENERADA (no aplicada): 5755. Acumulativo pendiente: 5581-5755. Siguiente iteracion: 5756. NO APLICAR TODAVIA.** El siguiente ZIP debera denominarse `scavium-netgen-phaseX.impl26.iter5581-N.zip` y contener el diferencial acumulativo frente al ZIP 5580, NO un diferencial respecto a 5740 o 5755. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` append-only (prefijo de 5740 byte por byte). Tres documentos de continuidad, log, manifiesto, CRC y SHA256 del ZIP.

## Trabajo efectivo desde el ultimo corte 5740

- 5741-5743: se reprodujo writer `Store.Allow` aceptando `created_at` antiguo fuera de bucket UTC. Se corrigio la validacion cronologica del bucket en escritor. RED reproducido, GREEN x2.
- 5744-5748: dos RED reales mostraron que el challenge Wallet historico lowercase era legible pero fallaba en escritores atomicos de claims y registro, que comparaban `address` con EIP-55 en modo sensible a casing. Seis consultas transaccionales usan `COLLATE NOCASE`; se preservan challenge ID, wallet real, consumo unico, commit-time y replay. GREEN x2.
- 5749-5750: dos RED reales evidenciaron que snapshot de cuota SQLite aceptaba BLOB con bytes RFC3339 a diferencia del escritor. Se exige `typeof(created_at/updated_at)='text'`, sin alterar tolerancia 1s de 5735. GREEN x3.
- 5751: prueba durable SQLite entre dos handles, challenge lowercase, unico consumo, replay, rechazo de segundo payout y cero reserva nueva. PASS x5.
- 5752-5753: barrido cruzado focal SQLite/Faucet/HTTP 76 principales + 102 subpruebas PASS; `go vet -tests=false` 8 paquetes PASS; `go build ./cmd/scavium-faucet/...` PASS. Los numeros incluyen repeticiones. Go 1.23.2 linux/amd64, GOPROXY=off, deps v2.
- 5754-5755: auditoria y empaquetado. No se altero go.mod/go.sum, migraciones, revocacion verificada, fallback ni XFF.

## Protocolo a continuar

Implementar autonomamente varios ciclos RED/GREEN reales por entrega, priorizar cierres de claims/reconciliacion y contratos Wallet/backend antes de utilitarios menores. Revisar interfaces y escritores generic noncatalog antes de extender validaciones que pudieran romper compatibilidad. Pruebas puntuales y compilacion, pero **diferir SQLite integral concluyente, race general y E2E prolongados**: son del usuario. No declarar validado lo que no se ejecuto.

PX1 snapshots originales y aceptacion; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter Wallet, captcha, riesgo, proof/IP, campanas y E2E; PX5.3 custodia/rotacion/aprobacion Ed25519 independiente; PX5.4/PX6.1 RPC EVM externo finality/reorg; PX5.5 pruebas integrales diferidas. Migracion 069 acumulada desde 5705 necesita upgrade local. Falla Campaign1178 preexistente en 5705, no debilitar revocacion verificada. Siete hashes historicos del manifiesto 5580 discrepantes, no reemplazar archivos sin evidencia.

**Estado global historico 82%/18% (sin cambio), X.5 sin ponderacion; cero hitos generales nuevos cerrados, tres bloques internos focales cerrados. NO APLICAR TODAVIA.**

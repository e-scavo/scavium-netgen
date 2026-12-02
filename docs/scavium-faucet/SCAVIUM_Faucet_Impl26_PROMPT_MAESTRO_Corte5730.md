# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5730

**Ultima base aplicada 5580. Ultimo acumulativo generado 5581-5730, NO aplicado. Proxima iteracion 5731. NO APLICAR TODAVIA.** El siguiente ZIP se nombra `scavium-netgen-phaseX.impl26.iter5581-N.zip` y se calcula como diferencial total desde el estado 5580. Nunca entregar solo 5721-N. Preservar el prefijo literal de la auditoria de 5730 y los tres documentos de corte originales en `docs/scavium-faucet/`.

## Cambios 5721-5730

- RED real: escritores de catalogo legacy `CreateClaimWithCatalogBudget` y `CreateClaimWithDailyCatalogBudget` aceptaban un payout dinamico con metadata obsoleta (importe modificado entre preflight y escritura).
- GREEN: validacion bajo la misma transaccion SQLite para los dos, mas `CreateClaimWithWalletChallenge` legacy sin cooldown; replays previos permanecen disponibles y las denegaciones no reservan clave idempotente ni consumen challenge.
- Regresion real detectada en pruebas antiguas: el primer orden de checks eclipsaba `daily_budget_exceeded` y alteraba error de token deshabilitado. Corregido el orden: presupuesto y cooldown primero, metadata antes de cualquier redencion/INSERT. Barrido cruzado PASS.
- Test de dos conexiones SQLite, restauracion del catalogo, disable posterior y replay PASS. Exploracion de idempotencia no canonica sin defectos reproducidos; test exploratorio descartado, no se declara implementacion.
- 84 ejecuciones principales y 49 subpruebas focales PASS entre SQLite, Faucet y HTTP; `go vet -tests=false` ocho paquetes PASS y `go build ./cmd/scavium-faucet/...` PASS. SQLite integral, race general y E2E prolongados diferidos.

## Reglas y pendientes

No cambiar fallback, politica proxy/XFF, revocacion ordinaria de tokens verificados, custodia Ed25519 ni go.mod/go.sum sin necesidad. Go 1.23.2 offline, deps v2. No ejecutar SQLite integral ni race general (usuario los realiza localmente). Mantener auditoria append-only y trazabilidad RED/GREEN.

PX1 snapshots originales/aceptacion; PX5.1 infraestructura real; PX5.2 Flutter Wallet total, captcha/riesgo/proof-IP/campanas/E2E; PX5.3 llaves Ed25519 y aprobacion independiente; PX5.4/PX6.1 RPC EVM/finality/reorg; PX5.5 SQLite integral/race/E2E historicos. Catalogos generic noncatalog sin nueva validacion economica; investigar usos reales antes de cambiar su contrato. Migracion 069 NOCASE requiere validacion local antes de aplicar. Falla Campaign1178 preexistente en 5705; no debilitar autoridad de revocacion.

Global historico 82%/18% (+0 pp); porcentaje X.5 sin ponderacion historica verificable. Manifiesto SHA final de este corte es autoritativo, manifiestos de cortes anteriores solo historicos. Siete discrepancias de hashes del manifiesto 5580 heredadas sin alteraciones especulativas.

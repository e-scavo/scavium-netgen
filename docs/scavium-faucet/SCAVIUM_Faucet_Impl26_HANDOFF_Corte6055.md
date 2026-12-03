# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 6055

**ULTIMA BASE APLICADA CONFIRMADA: 5994.** Ultimo incremental anterior generado: `5995-6038` SIN confirmacion de aplicacion. Nuevo paquete acumulativo `scavium-netgen-phaseX.impl26.iter5995-6055.zip`: cubre todos los cambios 5995..6055 sobre la base aplicada 5994. Proxima iteracion **6056**. Si se aplica 6055, nueva base 6055 y futuro ZIP `6056-N`; si no se aplica, mantener `5995-N` desde 5994. No aplicar 6038 por separado.

## Cambios productivos nuevos 6039-6055

- **RED 6039:** un replay keyed de `DisableOwnerCampaignWithAuditKey` aceptaba cambio conjunto de `campaigns.name` y snapshot `result_json` aun conservando el audit y version originales. GREEN: recibos nuevos contienen `receipt_kind='disable'` y `receipt_sha256` sellando identidad, payload, momento y tipo.
- **RED 6042:** un replay no-op `UpdateOwnerCampaignWithAuditCASKey` aceptaba `created_at` falsificado simultaneamente en fila y resultado sin modificar el audit previo. GREEN: nuevo digest y tipo explicito `noop` vs `update`. `create` y `update` nuevos tambien quedan sellados. Contrato de no-op: recibo posterior a version persistida; mutacion ordinaria: fecha del recibo igual a updated_at.
- **Migracion 075 aditiva** `075_owner_campaign_receipt_evidence.sql`: campos `receipt_kind` y `receipt_sha256` con DEFAULT vacio, sin backfill de recibos anteriores.
- **Migracion 076 aditiva** `076_owner_campaign_receipt_evidence_immutable.sql`: trigger separado `-- migration:single-statement` que impide UPDATE directo del tipo/sello de recibos ya sellados, incluyendo downgrade a doble campo vacio. La separacion fue necesaria porque el splitter existente divide SQL en punto y coma dentro del trigger; la primera prueba con trigger unido a 075 fallo con `incomplete input` y se corrigio. No se toca el parser ni migraciones antiguas.
- **Prueba historica 4175 corregida:** el rechazo de JSON danado ocurre antes de deserializacion y devuelve `ErrCampaignVersionConflict`; la expectativa antigua por texto de error quedo desalineada. No se relajo autoridad ni se altero el contrato de exito.

## Validaciones focales realmente ejecutadas

- Dos RED confirmados previos a la correccion; luego GREEN `TestOwnerCampaign6039...` y `TestOwnerCampaign6042...`.
- `TestOwnerCampaign6043...`: upgrade sintetico pre-075 (sin columnas/marcadores/triggers), recibos antiguos siguen vacios y replays legitimos PASS x2.
- `TestOwnerCampaign6044/6045...`: create/noop/update/disable sellados, inmutabilidad y downgrade rechazados PASS x2.
- `TestOwnerCampaign6049...`: upgrade 075-076 concurrente desde 3 procesos sobre SQLite real temporal PASS x2.
- Regresion cruzada seleccionada **86 fuentes productivas SQLite + 32 archivos de tests**, `-count=2`, PASS (incluye pruebas antiguas y nuevas). La primera corrida de la nueva regresion detecto test 4175 desalineado; GREEN despues de corregir fixture.
- `go vet` paquete SQLite, `go build ./cmd/scavium-faucet/...`, IP/abuse focal x2, RPC/finality/reorg simulado x2 y tres indices SQLite sinteticos x2: PASS.
- **NO ejecutados**: SQLite integral concluyente, `go test -race` general, `go test ./...`, E2E prolongados (DIFERIDOS POR ACUERDO); SQL real del usuario, cadena EVM real, Flutter y hardware no accesibles.

## Limite de seguridad

Los sellos son hashes almacenados en la MISMA SQLite; detectan reescrituras parciales y el trigger impide downgrade mediante UPDATE ordinario. **No prueban autenticidad frente a un adversario capaz de modificar el esquema, eliminar filas o reescribir todo el ledger.** Los recibos pre-075 conservan solo sus garantias historicas; no se inventa su digest ni tipo de operacion. La base real con 075/076 necesita backup y validacion local cuando se aplique.

## Hitos y decision

Global historico **82% implementado / 18% pendiente** (+0pp). PX5/X.5, avance funcional granular y porcentajes por hito: sin pesos heredados verificables. No se declara cerrado al 100% ningun hito general.

PX1: upgrade REAL 069-076, backup/restore. PX5.1: desplegar/validar XFF, proxy, firewall, roles. PX5.2: Flutter Wallet Web/Android, captcha/riesgo, proof-IP/adapters y E2E. PX5.3: custodios/rotacion Ed25519 realmente independientes. PX5.4: RPC externo, recibos canonicos y errores reales. PX5.5: SQLite integral/race/E2E prolongados DIFERIDOS. PX6.1: reorg/finality con cadena real. Transversal: integridad historica residual, multiproceso sostenido, aceptacion externa.

**APLICAR** incremental acumulativo 5995-6055 sobre 5994 con respaldo SQLite previo (incluye 074, 075 y 076), no aplicar antes 6038 separado. Suites largas siguen diferidas. Los 3 archivos de continuidad Corte6055, la auditoria append-only, validaciones, diff y manifiesto viajan dentro del ZIP.

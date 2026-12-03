# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6143

**ULTIMA BASE APLICADA CONFIRMADA: 5994.** Ultimo generado 5995-6143 sin confirmacion de aplicacion. Este ZIP es **DIFERENCIAL ACUMULATIVO DESDE 5994**; incluye todos los cambios 5995-6129. Siguiente iteracion 6144. Si el usuario confirma aplicado 6143, proximo ZIP 6144-N desde 6143; de lo contrario 5995-N desde 5994. No reiniciar numeracion ni reescribir auditoria append-only.

## Cambios reales 6130-6143

Tres ciclos funcionales RED -> GREEN (10 subcasos RED):

1. 6130-6131: seis triggers de signed-payout 096-101 con mismo nombre pero SQL alterado escapaban control `Migrate/Open`. Se contrasta contenido DDL instalado con migraciones embebidas mediante tokenizer SQL; se ignora diferencia IF NOT EXISTS de sqlite_master y espacios/comentarios. Test RED seis subcasos; GREEN x2 PASS.
2. 6132-6133: reparacion de ADD COLUMN con CHECK inexistente aceptaba texto del CHECK dentro de comentarios o strings de DEFAULT (2 RED). Comparacion tokenizada del CHECK en SQL tabla, sin considerar comentarios o literales; pruebas positivas historicas PASS.
3. 6134-6135: indice `idx_signed_attempts_single_unresolved` eliminado o sustituido por indice non-unique del mismo nombre (2 RED) no impedia Open. Ahora coteja definicion contra migration 013. Reparacion autentica al eliminar marker 013 sigue funcionando.

6136: prueba de DDL con cambios equivalentes de espacios; PASS. 6137: regresion focal seleccionada `-count=2`, go vet y go build PASS. 6138: IP/abuso y chain simulado PASS x2. Solo `cmd/scavium-faucet/internal/store/sqlite/store.go` modificado en produccion; cuatro archivos nuevos de tests Go. Cero nuevas migraciones SQL (ultima 101). Documentos Corte6143 y auditoria append-only incluidos; ver manifiesto y logs. No declarar pruebas reales de produccion.

## Hitos y riesgos

PX1: upgrade real 069-101 con backup/restore/rollback y datos legados. PX5.1: desplegar firewall/proxy/XFF/roles. PX5.2: Flutter Web/Android + captcha/proof-IP/adapters/E2E. PX5.3: custodios/aprobadores Ed25519 independientes, rotacion. PX5.4: RPC EVM real con fallos de transporte/identidad. PX5.5: SQLite integral/race/E2E largos DIFERIDOS. PX6.1: finality/reorg real. Transversal: contencion multiproceso sostenida, drift esquemas fuera de 096-101, legacy audit y proof-IP/IPv6.

**Global historico 82% / 18% (+0pp); PX5/X.5 sin denominador ponderado. Cero hitos generales cerrados.** Ver corte de auditoria para estados anterior/actual y pendientes concretos. Los checks SQL detectan drift accidental/out-of-band, NO certifican autenticidad criptografica del schema ni datos frente a control total de SQLite. La verificacion de CHECK es lexica, no semantica universal.

**APLICAR recomendado** acumulativo 5995-6143 sobre la ultima base aplicada confirmada 5994, conservando copia SQLite antes de upgrades 074-101. No pedir SQLite integral ni race general ahora. Confirmacion expresa de aplicacion del usuario define la nueva base.

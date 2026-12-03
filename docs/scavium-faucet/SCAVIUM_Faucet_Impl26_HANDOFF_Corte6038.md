# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 6038

**Base aplicada confirmada: 5994; ultima generada: 6038; siguiente iteracion: 6039.** Entrega acumulativa `scavium-netgen-phaseX.impl26.iter5995-6038.zip`. No se confirmo aplicacion de 6011 ni 6024: quedan dentro del nuevo acumulativo. Aplicar sobre 5994 y NO aplicar 6024 por separado. Conservar prefijo auditoria integro; diferencia real siempre desde ultima base confirmada.

## Tres defectos nuevos RED -> GREEN

1. `CreateOwnerCampaignWithAuditKey`: RED en test 6025 con name modificado conjuntamente en fila campaigns y result_json; replay anterior devolvia nil. GREEN `ownerCampaignRequestedFieldsCurrent6027` valida 8 atributos controlados por request, en conjunto con audit, version y autoridad ya verificadas.
2. `UpdateOwnerCampaignWithAuditCASKey`: RED test 6026 para la misma falsificacion sobre update; mismo helper evita exito espurio. Horarios de schedule se comparan por instante y nil BudgetWei se conserva.
3. Create owner chronology: RED test 6028 si created_at se movia al pasado en fila+JSON y updated_at/audit permanecian originales. GREEN exige igualdad temporal CreatedAt/UpdatedAt de creacion keyed. Los replays tras vencimiento del schedule siguen permitidos cuando el estado esta intacto.

## Otras pruebas y consideraciones

- `migration_cancellation_iter6030_test.go`: lock sqlite externo, deadline corto, no DDL/marker en fallo y nuevo intento idempotente PASS x2; el busy handler puede demorar el retorno, no se afirma corte inmediato.
- `TestOwnerCampaign6031...`: ya rechazado por scanCampaign antes de esta intervencion. Se corrigio test para exigir rechazo sin atribuirle codigo nuevo.
- `TestOwnerCampaign6034...`: alteraciones de scope/budget/enabled/starts_at con fila y JSON falsificados: PASS x2.
- Regresion focal SQLite seleccion 29 tests / 85 fuentes productivas, -count=2 PASS. `go vet`, `go build`, iputil/abuse PASS. No se ejecutan suites SQLite integral, general race ni E2E prolongados por acuerdo.
- Ausentes: migracion 069-074 REAL con backup/restauracion, EVM RPC real, proxy/XFF deployed, Wallet Flutter E2E, Ed25519 independiente, hardware. Audit y ledger en misma DB no acreditan criptograficamente frente a reescritura completa.

## Hitos y faltantes

PX1: upgrade real 069-074 y restauracion. PX5.1: deploy XFF/firewall/proxy/roles. PX5.2: Flutter Web/Android, captcha, proof-IP y E2E. PX5.3: custodios Ed25519/rotacion. PX5.4: RPC externo real. PX5.5: SQLite integral/race general/E2E diferidos. PX6.1: reorg/finality real. Transversal: stress multiproceso y receipts legacy/lineage de upgrades. Ningun hito general cerrado 100%; global historico 82% (+0pp), pendiente 18%, X.5 sin denominador ponderado.

**APLICAR** acumulativo 5995-6038 sobre 5994 conservando backup antes de migracion 074. Si confirma aplicacion, base=6038 y siguiente ZIP 6039-N. Si no, conservar base 5994 y rango 5995-N. Tres documentos de continuidad Corte6038 incluidos con validaciones/diff/manifest y audit append-only.

**Verificacion final:** el ZIP fue aplicado a una copia independiente de la base 5994; 5858 hashes coincidieron; la seleccion SQLite de 29 test files/85 fuentes productivas `-count=2` paso sobre ese arbol (no solo el de desarrollo). CRC y SHA256 externo PASS.

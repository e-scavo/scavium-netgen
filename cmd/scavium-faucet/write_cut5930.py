from pathlib import Path
import shutil
w=Path('/mnt/data/impl26-5919-work')
r=w
p=r/'docs/scavium-faucet'
cut=5930
for name in ['RED_5919','GREEN_5922','REGRESSION_5923','GREEN_5924','RED_5925','GREEN_5926','REGRESSION_5927','VET_5928','BUILD_5928','GOFMT_5928']:
    source=w/(name+'.log')
    assert source.is_file(),source
    shutil.copyfile(source,p/f'SCAVIUM_Faucet_Impl26_{name}_Corte{cut}.log')

api=p/'api.md'
new_api='''

### Impl26 corte 5930: evidencia de auditoría en otros recibos keyed administrativos

Las operaciones keyed de control administrativo de claims (`retry_claim`/`cancel_claim`), creación de invitaciones, creación de tokens y deshabilitación de campañas validan ahora el registro original de auditoría dentro de la misma transacción de lectura SQLite usada para evaluar el recibo durable. Se exige **un único** evento cuya acción, actor, destino, detalle y marca temporal sean compatibles con el recibo; ausencia, alteración o duplicación de ese evento provoca un conflicto de estado en el replay y no ejecuta nuevamente la operación.

Para `retry_claim`/`cancel_claim`, además del estado y versión ya existentes, se comprueba que `reason` siga siendo la razón resultante de la operación y `next_attempt_at` permanezca NULL. Cambios silenciosos de estos campos sin actualizar `updated_at` tampoco pueden certificar el recibo anterior.

Los recibos y hashes históricos no se reescriben, no se introduce migración nueva y no se modifica el contrato de autorización. Esta es evidencia de evento en el esquema de auditoría existente (no una firma individual del contenido del payload). Pruebas focales con drift/repair/reapertura SQLite y regresiones multiproceso PASS; aceptación operacional y suites integrales diferidas.
'''
assert 'Impl26 corte 5930: evidencia' not in api.read_text()
with api.open('a',encoding='utf-8') as f:f.write(new_api)

audit=p/'phasex-impl26-static-implementation-audit.md'
prefix=audit.read_bytes()
assert b'## Corte 5918' in prefix and b'## Corte 5930' not in prefix
new_audit='''

## Corte 5930 - Iteraciones 5919-5930: integridad de auditoría en otros recibos administrativos keyed

**ULTIMA BASE APLICADA 5822. Base técnica GENERADA previa 5918. Acumulativo nuevo 5823-5930 NO aplicado. Próxima iteración 5931.** Se añadió esta sección SOLO al final, preservando byte por byte el prefijo histórico de 5918.

### Ejecución real y pruebas

- **5919-5921 — RED reproducido en base 5918:** tres pruebas nuevas: `TestAdmin5919ClaimControlReplayRequiresAuditAndState` (cancel/retry, drift audit y campos resultantes); `TestAdmin5920InvitationReplayRequiresOriginalAudit`; `TestAdmin5921TokenCreateReplayRequiresOriginalAudit`. Se reprodujeron tres grupos de pruebas FAIL con auditoría eliminada, actor modificado, evento duplicado o detalle alterado; en claims también cambio de `reason`/`next_attempt_at` sin variar `updated_at`. Log `RED_5919` guardado.
- **5922 — GREEN productivo:** helper `admin_receipt_audit_iter5922.go` exige evento único coincidente bajo `sql.Tx`, y se integró en `claim_control_key_iter4245.go`, `invitation_create_key_iter4213.go` y `token_create_key_iter4207.go`. Los replays alterados devuelven conflicto sin reejecutar mutación; los legítimos pasan. GREEN de los tres grupos `-count=2` PASS, log `GREEN_5922`.
- **5923 — regresión histórica:** cancel/retry, recibos inmutables, creación de invitaciones y token, fallos de ledger y escritura entre procesos, `-count=2` PASS. Log `REGRESSION_5923`.
- **5924 — durabilidad y reparación focal:** `TestAdmin5924KeyedAuditsSurviveSQLiteReopenAndRepair` crea cuatro recibos auditados, cierra/reabre SQLite, verifica replay, altera la identidad de auditoría, rechaza replay, repara audit y recupera sin duplicación. `-count=3` PASS.
- **5925 — segundo RED real:** `TestCampaign5925DisableKeyReplayRequiresOriginalAudit` reprodujo aceptación indebida de replay de deshabilitación administrativa aun con auditoría eliminada, actor modificado, duplicación o detalle alterado. Log `RED_5925`.
- **5926 — GREEN campaña:** `DisableCampaignKey4399` comprueba auditoría única de deshabilitación en la misma transacción y devuelve `ErrCampaignDisableReplayStale4431` cuando falta o difiere. Nuevos tests y regresión de 4399/4400 `-count=3` PASS.
- **5927 — regresión focal ampliada:** 54 ejecuciones principales PASS en `-count=3`, incluyendo multiproceso, recibos históricos, campañas, token, invitación, claim control y los tests nuevos. NO es la suite SQLite integral.
- **5928 — verificación estática:** Go 1.23.2 offline, `go vet -p 2 -tests=false` seis paquetes PASS, `go build -p 2 ./cmd/scavium-faucet/...` PASS y `gofmt -l` en archivos Go intervenidos vacío (PASS).
- **5929-5930 — documentación/entrega:** API, auditoría append-only, logs RED/GREEN/regresión, tres documentos de continuidad, manifiesto SHA256, ZIP y reconstrucción del árbol final frente a base 5822. Son etapas de consolidación, no se cuentan como implementación.

### Archivos productivos, integridad y alcance

- Cuatro modificados: `claim_control_key_iter4245.go`, `invitation_create_key_iter4213.go`, `token_create_key_iter4207.go`, `campaign_disable_key_iter4399.go`.
- Nuevo helper productivo `admin_receipt_audit_iter5922.go`; nuevos tests `admin_keyed_audit_iter5919_test.go`, `admin_keyed_reopen_iter5924_test.go` y `campaign_disable_audit_iter5925_test.go`.
- Las comprobaciones de auditoría se hacen junto con la comparación de estado en una transacción. No se altera el hash de receipts, firmas Wallet, política de autoridad verificada, proxy/XFF, `go.mod`, `go.sum`, ni migraciones 069/070. No hay migraciones nuevas en este corte.
- **Cierre focal:** replays keyed de control claim, creación de token/invitación y deshabilitación de campaña exigen evidencia única de auditoría, con regresión y reapertura SQLite. No equivale al cierre general de PX5.2 ni a una aceptación integral.
- **Limitación inherente:** esquema legacy de auditoría no contiene firma del payload; la prueba vincula acción/actor/destino/detalle/versión y unicidad de evento, no autenticidad criptográfica externa.

### Hitos generales, porcentajes y bloqueos

- **PX1:** anterior/actual PENDIENTE, snapshots históricos y aceptación real de migraciones 069/070 sobre datos del usuario.
- **PX5.1:** anterior/actual PENDIENTE, proxy, firewall, XFF y roles realmente desplegados.
- **PX5.2:** anterior PARCIAL, actual PARCIAL REFORZADO con cierre focal de replays administrativos; pendientes Flutter Wallet Web/Android, captcha/riesgo, proof-IP, adaptadores y E2E.
- **PX5.3:** anterior/actual PENDIENTE, custodia, rotación y aprobadores Ed25519 realmente independientes.
- **PX5.4:** anterior/actual PENDIENTE, RPC EVM externo y operaciones reales.
- **PX5.5:** anterior/actual DIFERIDO, SQLite integral concluyente, race general y E2E prolongados (por acuerdo).
- **PX6.1:** anterior/actual PENDIENTE, finality/reorg con cadena EVM real.
- **Transversal:** medición futura del costo del fallback blocklist IP legacy; discrepancias históricas SHA/logs gitignore en corte 5822 sin restauración especulativa.

**Global histórico previo/actual 82%/82%, +0 pp, restante 18%; X.5 sin ponderación histórica verificable; porcentaje funcional independiente no calculable. 0 hitos generales nuevos cerrados. NO APLICAR TODAVIA.** Las pruebas focales no suplen la aceptación de integración ni las suites integrales diferidas.
'''
audit.write_bytes(prefix+new_audit.encode('utf-8'))

validation='''SCAVIUM Faucet Impl26 Corte5930 - validaciones REALMENTE ejecutadas
Última base APLICADA: 5822. Base técnica anterior 5918; acumulativo 5823-5930 NO aplicado.
Go 1.23.2 linux/amd64, GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
RED_5919: tres grupos de tests FAIL reproducidos en base 5918: claim control cancel/retry (audit ausente/alterado/duplicado, reason y next_attempt), invitation create (audit ausente/alterado/duplicado), token create (audit ausente/alterado/duplicado).
GREEN_5922: los tres grupos nuevos x2 PASS después de verificar auditoría original única y estado dentro de sql.Tx.
REGRESSION_5923: claim control, invitation y token create históricas, incluidos fallos de ledger y multiproceso, x2 PASS.
GREEN_5924: cierre/reapertura SQLite; drift de auditoría, rechazo, reparación, reintento sin duplicados, cuatro subcasos x3 PASS.
RED_5925: cuatro subcasos FAIL de campaign disable keyed sin auditoría original intacta.
GREEN_5926: campaña x3 PASS junto a tests de disable históricos.
REGRESSION_5927: selección focal de 18 tests principales por repetición x3 = 54 PASS. NO es SQLite integral.
VET_5928: go vet -p 2 -tests=false seis paquetes PASS.
BUILD_5928: go build -p 2 ./cmd/scavium-faucet/... PASS.
GOFMT_5928: sin diferencias en los archivos Go intervenidos (PASS).
DIFERIDOS POR ACUERDO: SQLite integral concluyente, race general y E2E prolongados.
NO EJECUTADOS POR DEPENDENCIA EXTERNA: aceptación Flutter, proxy real, RPC EVM, custodia Ed25519, migraciones 069/070 sobre DB productiva.
LIMITACIÓN: auditoría histórica es evidencia de evento único compatible, NO firma criptográfica individual del payload.
'''
(p/f'SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte{cut}.log').write_text(validation,encoding='utf-8')

handoff='''# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5930

**ULTIMA BASE APLICADA 5822. Base tecnica previa 5918. Ultimo acumulativo GENERADO 5823-5930 NO aplicado. Siguiente 5931. NO APLICAR TODAVIA.** Diferencia acumulada respecto de 5822, nunca entregar solo el ultimo corte. Auditoria append-only: prefijo 5918 intacto.

## Implementacion efectiva 5919-5928

- 5919-5921: RED en 3 pruebas nuevas (claim cancel/retry, invitation create, token create) por replay keyed con audit eliminada, alterada o duplicada; claim reason/next_attempt tambien quedaban sin verificar.
- 5922: nuevo helper `admin_receipt_audit_iter5922.go` exige unico evento compatible bajo sql.Tx; integracion en cuatro metodos productivos a lo largo del corte; GREEN x2 para los 3 grupos.
- 5923: regresion historica keyed de control claims, invitaciones, tokens y multiproceso x2 PASS.
- 5924: reopen SQLite + alteracion, rechazo y reparacion audit para 4 operaciones, x3 PASS.
- 5925: RED campaign disable keyed sin evidencia de auditoria (4 variantes); 5926 GREEN x3 con regresion historica.
- 5927: 54 ejecuciones principales en regresion focal x3 PASS. 5928: vet seis paquetes, compilacion Faucet, gofmt PASS.
- 5929-5930: documentacion, logs, 3 archivos de continuidad, manifiesto, CRC, SHA256 y reconstruccion acumulativa (etapas de empaquetado, NO ciclos funcionales).

## Pendientes

PX1 snapshots y migraciones 069/070 sobre DB real; PX5.1 proxy/firewall/XFF/roles; PX5.2 Flutter Wallet web/android, captcha/riesgo/proof-IP/E2E/adaptadores; PX5.3 custodia/rotacion Ed25519 independiente; PX5.4/PX6.1 RPC externo/finality/reorg; PX5.5 SQLite integral concluyente, race general y E2E prolongados DIFERIDOS al usuario. Medir fallback IP legacy en blocklist grandes. Audit legacy no prueba payload criptograficamente; solo evidencia evento unico. Sin cambios en go.mod/go.sum, revocacion de tokens verificados, modelo de confianza proxy ni migraciones existentes.

**Global historico 82%/18% (+0pp), X.5 sin ponderacion; 0 hitos generales cerrados. NO APLICAR TODAVIA.**
'''
prompt='''# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5930

**Ultima base APLICADA 5822. Ultimo generado 5823-5930 NO aplicado. Proxima 5931.** Mantener nomenclatura `scavium-netgen-phaseX.impl26.iter5823-N.zip` y toda diferencia acumulativa respecto de base 5822, no solamente ultima intervencion. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` append-only (prefijo 5918 byte por byte). Tres docs HANDOFF/PROMPT_MAESTRO/PROXIMA_TAREA CorteN bajo docs/scavium-faucet, logs, manifiesto SHA256, CRC y reconstruccion necesarios.

Corte 5919-5930: RED reproducidos en claim control cancel/retry, invitation create, token create y campaign disable keyed cuando auditoria original ausente/alterada/duplicada; se corrigieron mediante helper de auditoria unica bajo transaccion, sin modificar hashes ni esquema. Claim control comprueba ademas reason y next_attempt_at sin depender exclusivamente de updated_at. Tres grupos GREEN x2; campaign GREEN x3; pruebas SQLite con reopen, drift y reparacion x3; regresion focal historica 54 ejecuciones principales PASS; vet seis paquetes, go build Faucet y gofmt PASS. No SQLite integral, no race general.

Pendientes PX1 snapshots+069/070 en DB real; PX5.1 proxy/firewall/XFF/roles; PX5.2 Flutter Wallet Web/Android, captcha/riesgo/proof-IP/E2E/adaptadores; PX5.3 Ed25519 independiente; PX5.4/PX6.1 RPC EVM externo/finality/reorg; PX5.5 integrales usuario DIFERIDAS. Fallback IP legacy requiere medicion de rendimiento; audit legacy no firma payload. No alterar autoridad verificada, confianza proxy, go.mod/go.sum ni migraciones sin necesidad. Hashes/logs gitignore historicos de 5822 sin falsa restauracion.

Global historico 82%/18%, +0pp; X.5 sin formula historica verificable, implementacion funcional separada no cuantificable. Cero hitos generales nuevos cerrados. NO APLICAR TODAVIA.
'''
nexttask='''# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5930

**Ultima base APLICADA 5822. Ultimo acumulativo generado 5823-5930 NO aplicado. Siguiente iteracion 5931.** Mantener todo el delta respecto de 5822.

## Pendientes sin dependencia externa

1. Revisar otros recibos keyed administrativos y reconciliacion/claims en busca de RED replicable con auditoria, autoridad o estado desactualizado. Priorizar cierre funcional y mantener semantica de idempotencia historica.
2. Explorar proof-IP y adaptadores internos sin modificar confianza del proxy, si hay pruebas focales posibles.
3. Medir rendimiento real del fallback historico IPv6 en blocklists grandes antes de considerar optimizacion sin migraciones destructivas.
4. Reforzar casos simulados de finality/reorg/canonical receipt y rollback cuando se detecten defectos, pero no sustituir aceptacion con RPC externo.

## Bloqueos y pruebas diferidas

PX1 snapshots y migraciones 069/070 en DB real; PX5.1 proxy/firewall/XFF/roles; PX5.2 Flutter Wallet Web/Android, captcha/riesgo/proof-IP/E2E; PX5.3 Ed25519 independiente; PX5.4/PX6.1 RPC EVM externo/finality/reorg. PX5.5 SQLite integral/race general/E2E prolongados SIEMPRE DIFERIDOS al usuario. Mantener auditoria append-only, nombres y corte. No inventar % individuales.

Focal 5927 54 ejecuciones PASS, vet 6 paquetes, build, gofmt PASS. Global historico 82%, restante 18%, X.5 sin ponderacion, NO APLICAR TODAVIA.
'''
for name,body in [('HANDOFF',handoff),('PROMPT_MAESTRO',prompt),('PROXIMA_TAREA',nexttask)]:
 (p/f'SCAVIUM_Faucet_Impl26_{name}_Corte{cut}.md').write_text(body,encoding='utf-8')
print('audit prior bytes',len(prefix),'new bytes',audit.stat().st_size)
print('continuity present',[(name,(p/f'SCAVIUM_Faucet_Impl26_{name}_Corte{cut}.md').is_file()) for name in ['HANDOFF','PROMPT_MAESTRO','PROXIMA_TAREA']])

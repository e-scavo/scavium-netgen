# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 6038

**ULTIMA BASE APLICADA CONFIRMADA: 5994.** Cortes 5995-6011 y 5995-6024 fueron generados SIN confirmacion de aplicacion. Ultimo corte generado 5995-6038 debe incluir TODO lo acumulado desde 5994. Proxima iteracion **6039**. Si usuario confirma aplicacion 6038, proximo ZIP 6039-N desde 6038; sin confirmacion, 5995-N desde 5994. Numeracion Impl26 PhaseX sin reinicios. Auditoria append-only.

## Implementacion nueva 6025-6038

- 6025 RED real: create owner campaign acepta fila+JSON alterados juntos sin cambiar request_hash/audit. 6027 GREEN con helper `ownerCampaignRequestedFieldsCurrent6027` y comprobacion antes de replay.
- 6026 RED real: CAS update admite mismo tipo de alteracion. 6027 GREEN con helper compartido, calendario por instantes.
- 6028 RED real: create owner admite `created_at` atrasado con JSON alterado; 6029 GREEN con identidad de created_at/updated_at para creaciones server-timestamped.
- 6030 prueba migration bajo lock externo/cancelacion: no hay marker ni DDL tras fallo; retry y segunda ejecucion PASS x2. Sin cambio productivo por ausencia de fallo.
- 6031 test de cronologia CAS imposible: la guardia preexistente scanCampaign ya lo rechazaba; se ajusta expectativa de error a rechazo generico. No contar como nuevo bug productivo.
- 6032 y 6035 regresiones cruzadas focales con 85 fuentes SQLite y 29 archivos de test `-count=2` PASS. 6033 go vet, go build, iputil/abuse PASS. 6034 cuatro variaciones scope/budget/enabled/schedule PASS x2. 6036-6038 auditoria/ZIP/reconstruccion.

Nuevas fuentes: `owner_campaign_requested_fields_iter6027.go`, `owner_campaign_payload_iter6025_test.go`, `migration_cancellation_iter6030_test.go`; modifica `authority_activation.go` y auditoria. No nuevas migraciones, `go.mod` o `go.sum`. Recibos legacy no reescritos.

## Estado, limites y decision

Global historico 82%/18% (variacion +0pp). X.5 no tiene pesos calibrados; hitos generales PX1/PX5.1/PX5.2/PX5.3/PX5.4/PX5.5/PX6.1 NO cerrados. Ver auditoria y HANDOFF para faltantes especificos.

Diferidas POR ACUERDO SQLite integral concluyente, `go test -race` general, suites completas/E2E prolongados. No verificado SQLite real del usuario, RPC EVM real, Flutter Web/Android, XFF/firewall productivo ni hardware Ed25519. SHA almacenados en la misma SQLite no autentican contra modificacion maliciosa completa de la base.

**Recomendacion APLICAR** acumulativo 5995-6038 sobre 5994, previo respaldo de SQLite por migracion 074 arrastrada. No pedir suite SQLite integral/race general todavia. Tres documentos nuevos de continuidad tienen sufijo original `Corte6038`, incluidos con los anteriores dentro del ZIP.

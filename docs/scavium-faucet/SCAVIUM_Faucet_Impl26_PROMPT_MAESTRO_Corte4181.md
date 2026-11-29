# SCAVIUM Faucet - Implementacion 26 - Corte 4174

**Base aplicada:** 3974. **Incremental acumulativo:** 3975-4174. **NO APLICAR AUN.**

## Iteraciones verificadas 4172-4174
- 4172: corregida huella de idempotencia en actualizaciones CAS de campañas: los limites starts_at y ends_at se normalizan a UTC antes de serializar el fingerprint, evitando falsos conflictos para el mismo instante en zonas horarias diferentes.
- 4173: regresion `TestOwnerCampaign4172UpdateKeyEquivalentTimezones` cubre replay con versiones CAS y limites de calendario en offsets distintos, conflicto por instante diferente y auditoria unica. Regresiones focales 4172,4170,4145,4148,4159,4162 PASS x3.
- Admin, App, HTTP completos PASS x2; go vet Admin, App, HTTP y SQLite PASS. No se ejecutaron SQLite integral ni race general, diferidos por acuerdo.
- 4174: documentos de continuidad y ZIP acumulativo, verificacion de integridad ZIP.

## Cambios de produccion
- `cmd/scavium-faucet/internal/store/sqlite/authority_activation.go`: normalizacion UTC de limites de calendario en huella de UpdateOwnerCampaignWithAuditCASKey.
- Prueba nueva: `cmd/scavium-faucet/internal/store/sqlite/owner_campaign_update_timezone_iter4172_test.go`.

## Hitos pendientes y cierre real
- PX1.1/PX1.2: aceptaciones documentales; PX1.3: snapshots originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa real.
- PX5.3: paridad SQLite/fallback, autorizaciones y roles.
- PX5.4: rollback y recuperacion post-commit para otras mutaciones administrativas.
- PX5.5: integrar Wallet real, extender idempotencia persistente a otras operaciones, retencion segura/archivado, certificar concurrencia integral y errores de commit.
- PX6.1: RPC/EVM real, finality y reorganizaciones.
- Validacion final: 46 E2E externos, SQLite integral y race general diferidos para ejecucion local del usuario.

## Retencion y seguridad
No eliminar automaticamente registros confirmados sin tombstones durables que impidan reutilizar `request_key`.

## Proxima tarea
Priorizar la integracion real con Wallet y el mecanismo de idempotencia de otras mutaciones, sin declarar cierres generales prematuros. Continuar desde 4175 con base aplicada 3974. No pedir aplicar hasta cierre amplio.

**Avance global historico:** 82%, restante 18% (estimacion sin recalcular). **X.5:** 5/5 criterios con evidencia focal, 0/5 certificados integralmente.


## Corte 4178 - Iteraciones 4175-4178

Base aplicada: 3974. Incremental acumulativo: 3975-4178. NO APLICAR AUN.

- 4175: produccion en `authority_activation.go`: replay de creacion y actualizacion CAS comprueba ID, owner y token del resultado persistido antes de devolverlo. Regresion `owner_campaign_ledger_integrity_iter4175_test.go` altera deliberadamente JSON de ambos resultados y exige rechazo.
- 4176: regresion `owner_campaign_update_rollback_iter4176_test.go`: un trigger SQLite falla al insertar el registro de idempotencia de actualizacion CAS. Se comprueba rollback de mutacion, version y auditoria; luego reintento exitoso y replay sin duplicar auditoria.
- 4177: regresiones 4175/4176/4172 PASS x3; Admin/App/HTTP completos PASS x2; go vet Admin/App/HTTP/SQLite PASS.
- 4178: consolidacion de documentos y ZIP acumulativo con integridad verificada. SQLite integral y race general no ejecutados, diferidos por acuerdo del usuario.

Pendientes reales:
- PX1.1/PX1.2: aceptaciones documentales; PX1.3: snapshots originales.
- PX5.1/PX5.2: aceptacion API integral y Wallet externa.
- PX5.3: paridad SQLite/fallback y roles.
- PX5.4: rollback/post-commit de otras mutaciones.
- PX5.5: ampliar idempotencia a otras mutaciones, integrar Wallet, retencion segura y certificacion integral.
- PX6.1: RPC/EVM real, finality/reorg.
- Validacion final: 46 E2E externos, SQLite integral y race general diferidos.

Avance global historico 82%, restante 18% (estimacion sin recalcular). X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente.
Proxima tarea: extender idempotencia a otras mutaciones y verificar flujo Wallet externo. Mantener el incremental sin aplicar hasta cierre amplio.


## Corte 4181 - Iteraciones 4179-4181

Base aplicada: 3974. Incremental acumulativo: 3975-4181. NO APLICAR AUN.

- 4179: regresion `owner_campaign_cross_operation_iter4179_test.go`: reutilizar una request_key de create para update/disable, de update para disable y de disable para update rechaza con ErrCampaignRequestKeyConflict; se verifican exactamente tres auditorias y tres registros persistidos. PASS x2.
- 4180: regresion `owner_campaign_disable_rollback_iter4180_test.go`: trigger SQLite fuerza fallo en insercion del resultado idempotente tras intentar deshabilitar; rollback conserva estado, version, cero auditorias y cero ledger. Tras retirar trigger, primera deshabilitacion y replay tienen una sola auditoria. PASS x2.
- 4181: Admin/App/HTTP completos PASS x2; go vet Admin/App/HTTP/SQLite PASS. Integridad ZIP comprobada. SQLite integral y race general diferidos por acuerdo del usuario.

Estas iteraciones aportan cobertura de integridad, no cambios de produccion ni cierre de hitos generales.

Pendientes reales:
- PX1.1/PX1.2: aceptaciones documentales; PX1.3: snapshots originales.
- PX5.1/PX5.2: aceptacion API integral y Wallet externa.
- PX5.3: paridad SQLite/fallback y roles.
- PX5.4: rollback/post-commit de otras mutaciones.
- PX5.5: ampliar idempotencia a otras mutaciones, integrar Wallet, retencion segura y certificacion integral.
- PX6.1: RPC/EVM real, finality/reorg.
- Validacion final: 46 E2E externos, SQLite integral y race general diferidos.

Avance global historico 82%, restante 18% (estimacion sin recalcular). X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente.
Proxima tarea: implementar idempotencia persistente en otra mutacion administrativa y pruebas de reintento/revocacion, no limitarse a pruebas de campañas. Mantener el incremental sin aplicar hasta cierre amplio.

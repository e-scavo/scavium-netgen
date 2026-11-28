# Implementación 26 — X.5: matriz de brechas de aceptación (corte 3962)

**Estado:** evidencia local focalizada; ninguna de las cinco condiciones constituye aceptación integral o E2E externo. Base aplicada 3616; acumulativo 3617–3962 sin aplicar. SQLite integral y race general diferidos al usuario.

| Criterio | Evidencia local ejecutada / disponible | Brecha concreta para cierre general |
|---|---|---|
| PX5.1 — APIs owner campaign | HTTP firmado POST/GET/PUT/disable con servicio SQLite: TestOwnerCampaign3944SignedLifecycleHTTPToSQLite; TestOwnerCampaign3956SignedListPaginationAndReplay | Aceptación formal del contrato completo (errores, navegador, origen/CORS y cliente Wallet externo) |
| PX5.2 — challenge y firma | TestOwnerCampaign3941SignedChallengeHTTPToSQLite, TestOwnerCampaign3942InvalidSignatureThenValid; replay y desafío único | Integración con billetera externa real, sesiones y escenarios E2E del contrato |
| PX5.3 — ownership | TestOwnerCampaign3956SignedListPaginationAndReplay (aislamiento GET); TestOwnerCampaign3960CrossOwnerSignedMutations (PUT/disable ajenos rechazados, persistencia intacta) | Matriz completa de operaciones/roles, cambios de propiedad y aceptación E2E |
| PX5.4 — auditoría durable | TestOwnerCampaign3947SignedHTTPAuditFailureRollsBack, TestOwnerCampaign3950ConcurrentSignedDisable | Validación integral de eventos, retención, consulta y aceptación E2E |
| PX5.5 — transacciones | TestOwnerCampaign3947SignedHTTPAuditFailureRollsBack (3 mutaciones), TestOwnerCampaign3950ConcurrentSignedDisable (competencia y recuperación) | SQLite integral/race local del usuario, fallos de proceso/energía y aceptación multiproceso/E2E |

## Alcance de las iteraciones
- 3960: nuevo test con dos billeteras ECDSA independientes y desafíos persistentes. Se rechazan PUT y disable ajenos; propietario legítimo puede actualizar.
- 3961: comprobación directa de que nombre, presupuesto y estado SQLite no cambian tras los rechazos; regresiones focales PASS -count=3 y go vet HTTP API PASS.
- 3962: consolidación de brechas verificables y continuidad acumulativa. No se ejecutan SQLite integral ni race general.

**Porcentajes:** global 82% histórico estimado, 18% pendiente, sin recálculo. X.5: 5/5 con evidencia focal, 0/5 certificados integralmente; porcentaje de implementación X.5 no medible con los datos actuales. 46 E2E externos pendientes. **NO APLICAR TODAVÍA.**

## Actualización 3963–3965 — titularidad transferida
- `TestOwnerCampaign3963TokenReassignmentRejectsOldOwner`: el antiguo titular no puede crear tras transferencia; el nuevo titular sí, sin auditorías de la operación denegada.
- `TestOwnerCampaign3964TransferRevokesExistingCampaignMutations`: PUT/disable del antiguo titular rechazados para campañas anteriores a la transferencia, sin modificación ni auditorías no autorizadas.
- Evidencia local focal PASS -count=3; no equivale a aceptación externa ni certificación integral.

## Actualización 3966–3968 — campañas históricas después de transferencia
- Firma real del nuevo titular no autoriza modificar ni deshabilitar campañas del anterior; la creación de campañas nuevas sí funciona. `TestOwnerCampaign3966TransferDoesNotHijackHistoricalCampaign` PASS.
- La campaña histórica continúa en SQLite, pero no figura en el listado Wallet del anterior ni del nuevo titular: el listado requiere titularidad vigente del token. Se necesita decisión de producto sobre acceso histórico administrativo, retención y eventual transferencia explícita de campañas; no se presupone que transferir el token transfiera campañas.
- Regresiones focales PASS -count=3 y go vet HTTP API PASS. Sin cambios productivos. No es certificación integral.

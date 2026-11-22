# PhaseX impl26 — iteraciones 1822–1823

## 1822 — Campañas de propietarios

**Defecto:** las verificaciones SQL con `julianday()` redondeaban intervalos de nanosegundos y podían rechazar horarios válidos en `CreateOwnerCampaignWithAudit` y `UpdateOwnerCampaignWithAudit`.

**Corrección:** eliminar exclusivamente los predicados SQL temporales redundantes. `validateOwnerCampaignSchedule985` continúa ejecutándose antes de la escritura y antes del COMMIT, dentro de la misma transacción; se conservan las restricciones de propiedad, token habilitado y registro on-chain.

**Prueba:** `TestOwnerCampaign1822OneNanosecondScheduleCreateAndUpdate` comprueba creación, actualización, offset horario y rechazo de horario invertido. PASS local, también con `-race` en la selección focalizada.

## 1823 — Activación de campañas con autoridad

**Defecto:** `RevalidateAndEnableCampaign` duplicaba en SQL la validación del intervalo mediante `julianday()`; podía rechazar un intervalo válido de un nanosegundo.

**Corrección:** eliminar exclusivamente los dos predicados temporales redundantes del UPDATE. La prevalidación en Go y `validateCampaignActivationSchedule1017` al final de la transacción permanecen; también permanecen la verificación RPC, la identidad y vigencia de evidencia, CAS de catálogo, restricciones de token/registro y auditoría atómica.

**Validación:** selección ampliada `Test.*(Authority|Campaign|WalletChallenge|ReconciliationFence|ExclusivePayout)` PASS local. No implica cierre contractual X.7.

## Pendientes y decisión

No se ejecutaron RPC ni transferencias reales. Suite integral y aceptación contractual X.1–X.7 pendientes. Avance histórico estimado 82%, 18% pendiente sin cambio acreditado. NO APLICAR aún.

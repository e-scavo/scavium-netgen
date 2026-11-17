# Implementación 26 — Iter886 — snapshot común del preflight

## Riesgo
`inspectRecoveryPreflightInventory424` comparaba el inventario `sending` con el contador global de intentos sin resolver obtenido mediante **otra** transacción. Una resolución concurrente entre ambas consultas podía producir una discrepancia artificial. El callback de verificación final repetía la misma separación.

## Corrección
`InspectSendingRecoveryEvidence` conserva su API pública y delega en `inspectSendingRecoveryEvidenceWithCount886`, que puede obtener el recuento global dentro de la **misma transacción de lectura** que el inventario. Publica el recuento solamente después de confirmar la transacción. Los dos controles del preflight utilizan el resultado conjunto. No se autoriza emisión RPC, liberación ni reintento por esta modificación.

## Regresiones
`TestRecoveryPreflight886SharedSnapshotInventory` comprueba la clasificación y el contador antes y después de una resolución, conservando la API pública. `TestRecoveryPreflight886DoesNotPublishCountOnFailure` comprueba que una inspección fallida no exponga un recuento como si fuera válido.

## Límites
Cada preflight obtiene un snapshot coherente, pero las decisiones externas RPC y la adquisición de fencing tienen sus propias transacciones y comprobaciones. Go 1.24+, race y E2E de blockchain permanecen pendientes de aceptación. Implementación 26 inalterada; base completa 864; acumulativo 865–886.

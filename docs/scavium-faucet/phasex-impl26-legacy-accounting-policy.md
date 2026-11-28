# Implementación 26 — política de contabilización histórica (iter3811)

## Decisión de compatibilidad

Los registros anteriores a la captura de la evidencia de aprobación no contienen un instante de aprobación reconstruible. **No se debe inventar ese instante** ni convertir la fecha de migración en fecha de aprobación. Para esos registros, `requests.created_at` permanece como referencia de contabilización histórica, con las limitaciones expresas de que representa creación, no aprobación.

La prioridad de evidencia para el cálculo es: `claim_approval_policy_snapshots_3300.approved_at` (aprobación persistida), luego `requests.accounting_at_3675` (instante contable persistido), y por último `requests.created_at` (compatibilidad heredada). Una evidencia prioritaria corrupta debe causar error y no sustituirse silenciosamente por la fecha histórica. La lectura no reescribe los registros heredados.

## Criterio de aceptación y limitación

La aceptación local comprueba prioridad de evidencia, límites de ventana UTC, aislamiento por token, rechazo de fechas inválidas y ausencia de escrituras durante lecturas. El instante real de aprobación de un registro antiguo sin snapshot **no puede certificarse retroactivamente**; cualquier reconciliación externa debe preservar esa incertidumbre en vez de presentar la fecha de creación como aprobación comprobada.

Esta decisión documenta la política de compatibilidad implementada; no constituye una certificación de la suite integral SQLite, de race general ni de E2E RPC/EVM.

## Regresiones adicionales (iter3813–3814)

- Las ventanas de contabilización son semiabiertas `[inicio, fin)` a precisión de nanosegundos, incluyendo los registros heredados sin evidencia de aprobación.
- Un `created_at` histórico corrupto se rechaza para el token correspondiente y para consultas globales; la corrupción de otro token no contamina el consumo de un token sano.
- Estas pruebas no convierten una fecha de creación heredada en evidencia de aprobación ni reemplazan la aceptación integral.

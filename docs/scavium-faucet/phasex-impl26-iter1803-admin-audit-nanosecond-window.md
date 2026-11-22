# Implementacion 26 / iteracion 1803: ventana de auditoria administrativa

## Hallazgo y correccion

`ListAdminAudit` seleccionaba las ultimas N entradas con `julianday(created_at)` y despues las ordenaba ascendentemente con la misma funcion. SQLite redondea a milisegundos; cuando dos eventos ocurren dentro del mismo milisegundo, el desempate por ID podia excluir la entrada cronologicamente mas reciente. Se usa `unixepoch(created_at)` mas la fraccion decimal RFC3339, conservando el desempate por ID. No se alteran las escrituras, los esquemas ni los contratos publicos.

## Validacion

- `TestAdminAudit1803NanosecondRecentWindow`: PASS local Go 1.23.2 offline.
- `TestAdminAudit857*` y `TestClaimChronology1802NanosecondOrdering`: PASS local Go 1.23.2 offline.
- Suite SQLite completa: INTERRUMPIDA por limite de tiempo de ejecucion de herramienta; NO se declara PASS.
- Aceptacion integral y race: PENDIENTE para el bloque acumulado.

## Limitaciones

Este cierre corrige la precision del orden de lectura de auditoria, no certifica PhaseX ni autoriza operaciones reales. Se deben priorizar despues fencing, finality/reorg y autoridad X.7. No aplicar un diferencial aislado sin regresion integral.

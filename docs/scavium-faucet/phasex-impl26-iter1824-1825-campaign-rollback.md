# PhaseX impl26 — iteraciones 1824–1825

## 1824: SetCampaignEnabled y cronologia de activacion

La ruta administrativa de restauracion de enabled utilizaba julianday() para validar starts_at y ends_at, redondeando ventanas de un nanosegundo. Ahora lee el horario persistido, lo interpreta como instante Go, valida el intervalo y realiza una actualizacion condicional (compare-and-swap) sobre los mismos campos de horario. Conserva las protecciones SQL contra aprobaciones automaticas sin revalidacion, tokens deshabilitados y ERC20.

## 1825: expiracion con offsets y fail-closed

Una campana vencida con offset +09:00 no puede activarse y sigue pudiendo deshabilitarse. Las ventanas invertidas son rechazadas.

## Evidencia local

- Pruebas normales focalizadas 1824–1825 y regresiones de activacion: PASS.
- Pruebas -race focalizadas 1824–1825 y schedule 1034: PASS.
- Suite completa, integracion X.7 y pruebas EVM reales: pendientes.

## Limitaciones

La comprobacion del vencimiento es una instantanea temporal; no constituye una garantia de que una campana que venza durante el UPDATE permanezca vigente. La actualizacion condicional evita que cambios concurrentes en los campos de horario eludan la validacion, pero no sustituye una transaccion de autoridad EVM. No se incrementa el porcentaje contractual sin cerrar X.7.

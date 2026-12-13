# Revisión independiente de reparaciones históricas SQLite — 6569.6

**Resultado: sin bloqueantes para la integral.** No se editaron fuentes durante esta revisión. La aprobación se limita a las reparaciones examinadas y al alcance productivo; no equivale al sellado de la entrega ni a una auditoría de todas las intenciones históricas de la suite.

## Alcance y método

Se contrastó el candidato con la base inmutable 6569.5, incluyendo el diff histórico suministrado y los tres cambios posteriores de lectores históricos (1388, 1393 y 134). Se inspeccionaron las implementaciones productivas pertinentes, las definiciones originales de fixtures, los cambios completos y la evidencia JSON de pruebas ya ejecutadas.

El análisis AST independiente cubrió **302 archivos de tests SQLite existentes modificados**. **292** conservan exactamente todas sus declaraciones después de revertir únicamente las **404** llamadas al nuevo preparador de esquema y descartar diferencias de imports, comentarios y formato. Los otros **10 archivos** se revisaron semánticamente. No desapareció ninguna función de test ni se agregó ninguna llamada a Skip.

## Financiación y receipts

Los cinco preparadores de campañas ahora obtienen un propietario con clave de firma, asignan esa misma identidad a la campaña y acreditan token y gas mediante el flujo existente de challenge y `CreditVerifiedFunding`. Se comprueba el saldo resultante: 1000 unidades de token y 1000000 de gas. La solicitud de 100 tokens con cotización de gas de 100000 deja fondos para otra solicitud, por lo que un rechazo posterior a la revocación no queda explicado por agotamiento de fondos.

Los receipts se construyen desde la misma transferencia ERC20 firmada: selector y longitud, destinatario y cantidad, sender recuperado, contrato, hash de transacción, identidad de bloque, gas consumido y evento Transfer. Se incluye el precio efectivo necesario para la contabilización. Las transacciones de estos casos son legacy y usan precio 1; el helper no pretende ser una implementación genérica de receipts EIP-1559.

Se mantienen las aserciones originales sobre admisión previa y posterior a la activación, revocación, conservación de solicitudes aceptadas, ausencia de reserva duplicada, confirmaciones suficientes, resolución del journal, recuperación desde otro proceso y ausencia de retransmisión. La financiación acreditada es evidencia controlada para probar el store; no se presenta como certificación de un depósito observado en una cadena real.

## Capacidad RPC

Los tres casos HTTP ahora crean `chain.NewClient`, el adaptador productivo que ofrece la capacidad de leer la identidad de bloque publicada por RPC. Conservan el servidor HTTP JSON-RPC y las aserciones originales de estado, cursor, alertas y recuperación. No se agregó una capacidad ficticia que devuelva éxito sin leer la respuesta ni se modificó el contrato productivo de rechazo cuando falta esa capacidad. La prueba sigue limitada a un servidor controlado, sin certificar un nodo desplegado.

## Restauración de guardas antes de reapertura

En 3352 se captura el SQL real de cada trigger afectado antes de sembrar la fila histórica corrupta y se ejecutan exactamente esas definiciones antes de cerrar. La reapertura continúa usando `Open` productivo, y el lector rechaza los límites de campaña fabricados antes y después del reinicio.

En 5935 se captura y restaura la definición original de `admin_policy_receipt_no_update`. Solo cambia la representación histórica de la fila. Después de la reapertura, el replay válido funciona, el audit alterado produce el conflicto esperado y la reparación vuelve a aceptarse. No se sustituyeron triggers por versiones permisivas ni se anuló la validación del esquema al abrir.

## Lectores históricos que antes quedaban omitidos

Los casos 1388 y 1393 ahora distinguen dos comprobaciones: el escritor actual debe rechazar la mutación, y el lector debe rechazar una fila histórica ya existente. El helper elimina únicamente guardas nombradas dentro de una transacción de la DB privada del test, modifica exactamente una fila, restaura y compara el DDL exacto y confirma la transacción antes de ejecutar el lector. En 1393 cada subtest tiene su baseline independiente y comprueba prueba válida, corrupción rechazada y reparación aceptada, manteniendo la ausencia de broadcast.

El caso 134 elimina el Skip y la salida anticipada por restricción. Comprueba el rechazo del escritor a una identidad no canónica, prepara una historia resuelta válida y reescribe atómicamente las dos identidades vinculadas. La postergación de claves foráneas dura esa transacción y conserva ambas relaciones al confirmar. Se verifican una fila por actualización, identidad, estado y fecha de resolución; el lector debe devolver el error específico sin mutar los registros, y la historia reparada vuelve a aceptarse.

Los cambios de aserciones detectados por el análisis mecánico en esos tres archivos corresponden a estos reemplazos explícitos por controles más fuertes. No hay un nuevo PASS obtenido omitiendo el lector.

## Alcance productivo

- **295 archivos Go existentes fuera de tests:** idénticos a la base.
- **115 migraciones SQL:** idénticas a la base.
- **go.mod y go.sum:** idénticos a la base.
- **Un único Go nuevo fuera de `_test.go`:** el helper de esquema, fuera del grafo productivo.
- **24 programas principales y 319 dependencias en su cierre conjunto:** ninguno incorpora `internal/testfixture`.
- **11 paquetes importan el helper desde tests.** No existe un import desde otro archivo Go productivo, incluida la inspección de fuentes de otras plataformas.

El Makefile y el nuevo tooling pertenecen a la ejecución y verificación de pruebas. El target de tests agrega ejecución sin caché, paralelismo de paquetes configurable con valor inicial 1 y timeout configurable de 1800s por paquete. Esta revisión inventaría esos archivos; la corrección del verificador, sus inventarios finales y el sello corresponden a las comprobaciones de entrega de root.

## Evidencia y límites de aceptación

En la base inmutable se reprodujeron cuatro fallos representativos: falta de financiación, falta de capacidad canónica y dos reaperturas con triggers ausentes. La evidencia focal del candidato contiene **23 ejecuciones y 23 PASS**, sin fallos ni omisiones. Los dos casos 1388/1393 y sus **13 subtests** también pasaron sin omisiones según el resultado ya disponible. Para el tercer cambio, 134, esta revisión afirma la revisión de fuente y no añade una afirmación de ejecución separada.

Quedan bajo aceptación de root la integral conjunta silenciosa y la ejecución JSON con inventario sobre el ZIP aplicado limpio. No se lanzó otra repetición desde esta revisión.

El inventario previo de SQLite conserva su snapshot de 299 archivos; el inventario consolidado final debe registrar separadamente las tres reparaciones adicionales, con **302 archivos SQLite existentes modificados**. Los hashes exactos del código revisado y de los artefactos de evidencia están en `independent_sqlite_historical_review.json`. El inventario de alcance representa el momento de revisión y no reemplaza el inventario del sello final.

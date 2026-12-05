# AUDITORIA ESTATICA - Corte6488.20

- Base: ZIP del operador 6488.19 aplicado, diferencias solo adicionales; no se quitan archivos previos.
- Diagnostico: la transicion receipt-bound `terminalObserved642` usaba BEGIN DEFERRED, lectores antes de escritor. Carrera read->write con segundo escritor WAL reproducida explicitamente en una prueba de DEFERRED; no consta error extendido del motor en VPS, por lo que hipotesis no es prueba de causa unica en produccion.
- Cambio: `BEGIN IMMEDIATE` en la conexion pinneada y misma transaccion para evidencia, UPDATE y postcondiciones. Las funciones antiguas `ConfirmTransaction/FailTransaction` conservan `*sql.Tx` y pasan la misma interfaz. No tocar firmas, nonces, broadcast, fence, SQL DDL ni politica canonicidad.
- Riesgos remanentes: otros procesos pueden mantener BEGIN IMMEDIATE mas de busy_timeout; si sucede, log precisara fase. Otra carrera de lease/autoridad debe investigarse segun evidencia real; no permitir reenvios. Dos cuarentenas intactas, tercer claim pagado aun sent en el ultimo log.
- Comprobaciones static: Go fmt, pruebas de bloqueo sobre segunda conexion, correcto rollback y commit, rechazo de hash falso, transicion revertida, regresiones previas de terminal/watchers. No pruebas integrales generales ni race.
- Estado hito: PX5.2/PX5.4 siguen sin cierre; falta transicion a confirmed en VPS y ver estabilidad. Global historico 82% / pendiente 18%; PX X.5 no reevaluado.

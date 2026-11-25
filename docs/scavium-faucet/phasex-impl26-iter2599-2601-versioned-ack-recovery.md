# Iteraciones 2599–2601 — ACK de reservas versionadas

Se incorporan pruebas de reinicio SQLite y ACK de un journal version 1, cuatro conexiones independientes concurrentes y rechazo de reatribucion a otro hash despues de Commit. Se usa una transaccion firmada nativa valida (destinatario no nulo), para respetar la vinculacion semantica de la reserva.

Verificacion: diez repeticiones de las pruebas nuevas PASS; dos repeticiones de regresiones ACK/crash/preparacion PASS; dos repeticiones focalizadas con -race PASS; go vet SQLite PASS. No se modifico codigo de produccion. Suite SQLite integral diferida; sin pruebas blockchain/Wallet/fondos reales.

Pendientes: SIGKILL en Commit de ACK versionado, recuperacion RPC/reconciliacion multiproceso completa, version 0, finalidad y reorganizaciones, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E. Estado estimado conservador 82%/18%, 0/46 certificados. No aplicar aun.

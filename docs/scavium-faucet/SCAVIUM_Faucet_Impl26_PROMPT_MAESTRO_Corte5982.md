# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5982

**ULTIMA BASE APLICADA POR EL USUARIO: 5968 (ZIP completo corrected). ULTIMO INCREMENTAL GENERADO: 5969-5982; si no se aplica, sigue siendo no aplicado. PROXIMA ITERACION: 5983.** El siguiente ZIP sera acumulativo desde 5968 hasta N salvo que el usuario confirme haber aplicado el corte 5982. Nunca usar 5956/5822 como base vigente.

## Resultado material 5969-5982

Se detectaron nuevos fallos REALES por RED local: los replays de disable de campana aceptaban 4 alteraciones silenciosas de metadatos con `updated_at` sin cambio; los replays de update aceptaban auditoria borrada/falsificada/duplicada y cambio silencioso de fecha de creacion. Se introdujo la migracion **073 aditiva** `campaign_snapshot_sha256` sobre `admin_campaign_mutation_results`, compartida por disable y update. Cada recibo NUEVO guarda SHA256 de la fila persistida en la misma transaccion; replay exige estado/digest/timestamp y evento de auditoria unico. Los recibos anteriores a 073 conservan sus garantias historicas, sin snapshot retroinventado. Simulacion upgrade y reopen PASS.

Tercer RED real: un ciclo de reintento SQLite que confirmaba commit y recibia cancelacion inmediatamente despues reportaba `context canceled` en lugar de exito. Se preserva el exito confirmado, sin relajar el manejo de errores/cancelacion de operaciones fallidas. Cuarto grupo: prueba antigua 4717 reactivaba tokens revocados para preparar la siguiente carrera, prohibido por autoridad actual. Se aislo cada ciclo usando nuevos tokens/campanas y se comprobaron resultados concurrentes; no se modifico ninguna regla productiva de autoridad.

**Iteraciones 5969-5982:** 5969 RED disable; 5970 GREEN migration/disable; 5971 RED update; 5972 GREEN update/audit; 5973-5974 tests upgrade y reopen; 5975 RED commit/cancel; 5976 GREEN; 5977 regresion descubre 4717; 5978 fixture GREEN x8; 5979 regresion + vet + build; 5980 HTTP/faucet focal; 5981 nombre migracion coherente y revalidacion; 5982 auditoria y empaquetado. **4 ciclos funcionales reales con cambio efectivo de codigo** (3 produccion, 1 prueba corregida); no contar etapas documentales como implementaciones. Archivo de auditoria historica append-only preservado.

**Verificaciones:** tests focales sqlite/claims/campanas/revocacion x2 PASS; 4717 x8 PASS; carrera invitaciones x3 PASS; 5 casos HTTP/faucet focales PASS; vet seis paquetes y build comandos PASS. Los RED se conservan como evidencia previa a los GREEN. No se corrio SQLite integral, race general, ni E2E extensos por acuerdo. Las pruebas sobre SQLite real del usuario y RPC EVM/Flutter externos NO se ejecutaron.

**Estado:** global historico 82% implementado/18% pendiente, variacion +0pp; PX5/X.5 carece de pesos verificables, sin cifra puntual. Cierres focales nuevos: receipts keyed de campanas y limite de confirmacion del retry. Ningun hito general PX1/PX5.1/PX5.2/PX5.3/PX5.4/PX5.5/PX6.1 declarado 100% cerrado. Los cinco hashes 5968 previos desactualizados por cambios de formato siguen en el manifiesto historico y NO se reescriben.

**Aplicacion recomendada: APLICAR** una vez revisado el ZIP 5969-5982, por correccion de garantias de auditoria/estado sobre base 5968. El usuario decide y confirma la nueva base aplicada antes de 5983. No pedir suite SQLite integral/race general antes del cierre general acordado.

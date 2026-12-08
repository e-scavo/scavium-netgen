# SCAVIUM Faucet — Impl26/6559 — Wallet proof 503 intermitente

Fecha: 2026-12-08. Base de verdad: ZIP completo DEV 6558 aplicado y validado por el operador (54/54 PASS + SHA 15/15). Este documento no certifica despliegue de 6559 ni solución real en TESTNET.

## Evidencia real de la Wallet Desktop (Phase 10 impl16.1/16.2)

- `GET /api/v1/wallet/campaigns` con desafío nuevo por operación: 503 (`wallet_proof_unavailable`) a 23:03:05Z `fd93cad2a751a4e199959246fcca1a92` y 23:04:35Z `9c71c9acbef02ea72201942654a0aa49`.
- Mismo endpoint y proceso respondieron **200** a 23:03:43Z y 23:04:29Z según journal, demostrando intermitencia real, sin atribuir éxito definitivo al reporte vacío de la interfaz.
- `wallet_proof_unavailable` se produce antes de consultar campañas (`owner_campaigns_unavailable` sería otro código). El preflight de SQLite local `SELECT` devolvió PASS y 0 campañas; no evalúa el consumo del desafío.
- `SCTEST1` fue desplegado, registrado, aprobado y publicado. NO repetir registro, pago o aprobación. No crear campañas para diagnosticar el GET.

## Riesgo técnico y cambio 6559

En `store/sqlite/store.go`, `ConsumeWalletChallenge` abría una transacción de lectura, hacía `SELECT` y luego `UPDATE` para consumir el desafío. En SQLite WAL, otro escritor puede confirmar entre lectura y actualización y producir `SQLITE_BUSY_SNAPSHOT` inmediatamente: `busy_timeout(5000)` no resuelve ese tipo de upgrade. Los errores observados tardaron ~1–2 ms; **la causa concreta aún no está demostrada** porque no se capturó el código SQLite subyacente del servicio en producción.

El cambio 6559 reemplaza el par `SELECT`+`UPDATE` por una sentencia SQL **`UPDATE ... RETURNING`** como primera operación de la transacción, adquiriendo primero el turno de escritura. Después aplica las mismas validaciones Go (propietario, nonce/mensaje, tipos TEXT, created/expiry, caller time, reloj real, contexto cancelado). Si una falla, la transacción hace ROLLBACK; el desafío permanece sin consumir. Se conserva `consumed_at` de tiempo real, transacción atómica y rechazo de replay. No hay reintentos de peticiones, no se reusan challenges ni se alteran las respuestas 401/503.

Tests 6559 incluidos: prueba con escritor WAL concurrente independiente y espera de desbloqueo; ganador único bajo tres handles SQLite; regresiones focales de malformed/expired/future/duplicated challenge y contratos HTTP. Pruebas sobre DB temporal: **no reproducciones de carga de producción**, no prueba de compatibilidad real hasta aceptación operativa.

## Gate de operación

1. Aplicar diferencial 6559 sobre DEV completo 6558, ejecutar runner focal y verificador SHA; NO desplegar si falla.
2. Si se planifica TESTNET: confirmar base de código y versión del binario actual, backup consistente de DB y config/servicio, build con toolchain del operador, parada/arranque supervisados y rollback disponible; sin ejecutar esos pasos automáticamente desde este ZIP.
3. Verificar health/ready, roles y flujos existentes, y con la **misma Wallet Desktop** realizar varias consultas manuales con desafíos frescos (nunca reusar). Exigir 200 en cada intento y 0 filas si sigue sin campañas. Mantener capturas sanitizadas `request_id`, estado y `code`, sin firmar/consultar otras cuentas.
4. Si persiste 503, NO reintentar a ciegas: correlacionar el ID y capturar la clase SQLite (`BUSY`, `BUSY_SNAPSHOT`, `LOCKED`, `I/O`, cancelación) sin publicar contenido de desafíos, firmas, query URI, secretos, DB ni `/proc/environ`.

**Estado:** corrección de un riesgo WAL plausible, validada localmente; aceptación real pendiente. No cerrar PX5.2 owner campaigns hasta que haya prueba real estable y creación de campaña autorizada.

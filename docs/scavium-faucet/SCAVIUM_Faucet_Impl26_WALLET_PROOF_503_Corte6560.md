# SCAVIUM Faucet — Impl26/6560 — Diagnóstico causal de Wallet 503 en TESTNET

**Fecha:** 2026-12-08. **Base efectiva:** ZIP completo 6559 ya aplicado y validado en DEV por operador, 2 pasadas focales PASS, SHA 11/11, salida 0. **TESTNET:** el operador ejecutó plan/execute de Phase30 y desplegó el binario compilado 6559 con SHA256 `20d1bb7ecd9d7b077983252a305a39037ca4be1c8c56f57c7983c9b749caa49e`, smoke PASS y salida 0. Instalación `direct_binary` en `/opt/scavium-faucet/bin/scavium-faucet` con backup `/var/backups/scavium-faucet/scavium-faucet-backup-impl26-6559-20261208T234819Z-pre.tar.gz`.

## Observación real tras desplegar 6559

Entre las 23:52 y 23:55 UTC del 8-dic-2026, la **Wallet Desktop existente** produjo 13 GET `/api/v1/wallet/campaigns` HTTP 200 y 1 HTTP 503 (`wallet_proof_unavailable`, request ID `4d584088e64daf134e515e82bf92f37e`, 23:53:27Z), así como 14 POST `/api/v1/wallet/challenge` HTTP 201 y 1 HTTP 503 (request ID `72485f1365e17333078abb930a04c6e2`, 23:53:49Z). Ambos 503 duraron ~5,016 segundos. El SQLite operativo de producción usa `_pragma=busy_timeout(5000)` en conexiones; **la coincidencia temporal sugiere un escritor bloqueante, pero no identifica cuál ni demuestra por sí misma SQLITE_BUSY**. El primer correctivo 6559 mejoró el recorrido, pero NO eliminó todos los fallos. Health/ready y SCTEST1 siguieron correctos tras despliegue. No repetir pagos, registro, aprobación ni despliegue de SCTEST1.

## Implementación técnica 6560

1. `PersistentReadService` encapsula errores **inesperados** del store con un tipo que conserva `errors.Is/As` y expone exclusivamente la fase `challenge.create`, `challenge.read` o `challenge.consume`. Errores esperados de challenge/firma se siguen mapeando a 401 sin diagnosticar como infraestructura. No hay cambios en firma, expiración, consumo único ni SQL del esquema.
2. Los handlers de creación de challenge y campañas owner escriben una entrada estructurada `wallet proof storage diagnostic 6560` **solo ante fallo de infraestructura**, asociada al `request_id`. Campos permitidos: `operation`, `error_class`, `sqlite_primary`, `sqlite_extended`, `elapsed_ms`, `request_id` (solo 32 hex ASCII; un header no confiable se omite). Nunca llaman a `err.Error()` ni registran URLs, query string, address, token, firma, ID de challenge, message, nonce, SQL, credenciales o contenido SQLite. Fallos reconocidos continúan siendo 401; infraestructura continúa 503. Una llamada 200 no produce entrada extra.
3. Se clasifican `sqlite_busy` (primario 5, incluido `BUSY_SNAPSHOT` 517), `sqlite_locked` (6), `context_canceled`, `context_deadline`, `adapter_missing`, `sqlite_other` y `other`. El código primario/extendido procede del error del driver envuelto, **no se inventa a partir de duración**.
4. Prueba real LOCAL con dos conexiones SQLite y WAL: una retiene `BEGIN IMMEDIATE`, la otra recibe código SQLITE_BUSY tanto en `CreateWalletChallenge` como en `ConsumeWalletChallenge`. Al liberar el lock, ambas operaciones terminan y el desafío continúa siendo de uso único. El test acorta el busy_timeout solo en su conexión temporal; la configuración productiva de 5000 ms no cambia. Sin reintentos de firmas/desafíos ni cambios de timeouts.
5. Pruebas focales de clasificación/redacción verifican que valores con aspecto de firmas, secretos, SQL/URI y request IDs manipulados no aparecen en los logs. Pruebas de regresión de rechazo 401, error 503, desafíos expirados/consumidos/cancelados, un único consumidor y verificación de contrato owner.

## Interpretación y próximos pasos

**6560 es una intervención de trazabilidad y reproducción controlada, no una cura declarada del 503**. Es intencional: introducir reintentos, aumentar el timeout o cambiar transacciones del worker sin identificar quién retiene el escritor podría ampliar el daño. Primero aplicar en DEV y validar runner/verificador; después el operador decidirá el despliegue TESTNET con el mismo procedimiento Phase30 plan/execute, respaldo y rollback, sin operaciones de fondos. Solo entonces, ante una falla real (no provocarla artificialmente), correlacionar el ID que genera la Wallet con una entrada en el journal:

```bash
sudo journalctl -u scavium-faucet --since '2026-12-08 00:00:00' --no-pager -o cat \
  | grep 'wallet proof storage diagnostic 6560' \
  | tail -n 25
```

La hora de `--since` debe adaptarse a la fecha local de la prueba; solo se piden **entradas de diagnóstico sanitizado**, no el journal completo. El campo `operation` separa create/read/consume; los códigos `5`, `6`, `517`, `context_*` y duración permiten elegir un correctivo de la causa real. La instrumentación **no revela cuál es la transacción bloqueante por sí sola**; eso puede requerir un análisis adicional, guiado por el resultado. No ejecutar campañas, créditos, ERC-20 ni otros efectos secundarios para investigar un GET.

**Estado operativo al producir 6560:** TESTNET tiene binario 6559; no se ha aplicado 6560 en DEV ni TESTNET por el operador. Permanece el 82% completado/18% pendiente histórico sin reponderar; 0 hitos generales nuevos cerrados. PX1 legacy N/A en primera instalación, restore real pendiente; PX5.4 failover distribuido Mainnet; PX6.1 formalidad/custodia pendiente. Wallet evoluciona en chat paralelo.

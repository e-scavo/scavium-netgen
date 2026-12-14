# SCAVIUM Faucet — corte 6570 — Registro ERC-20 y recuperación Wallet

Base DEV: ZIP completo 6569.7 del operador. TESTNET de partida: 6569.2, autoapprove habilitado según aceptación previa. No se realizó ninguna operación remota. Contrato complementario a `SCAVIUM_Faucet_Impl26_WALLET_OWNER_CATALOG_Corte6569.md` (conservado).

## Contrato de registro conservado

`POST /api/v1/wallet/tokens/register` (alias `/api/v1/faucet/wallet/tokens/register`). JSON, proof de Wallet existente. Conservar los campos `owner_address`, `token_id`, `symbol`, `name`, `type`, `address`, `decimals`, `amount_wei`, `daily_budget_wei`, `wallet_challenge_id`, `wallet_signature`, `fingerprint` opcional. Cantidades de entrada como strings decimales exactos. El importe y presupuesto originales de SCPROV1 deben recuperarse del journal de Wallet; no se conocen en el informe recibido ni deben inventarse.

- HTTP 202: mismo objeto `FaucetTokenRegistration` de la API anterior (campos Go históricos como `ID`, `TokenID`, `Status`, `Reason`, `AmountWei`, `DailyBudgetWei`; conservar la decodificación compatible). `approved` con `Reason=verified_owner_onchain` o `verified_role_onchain` indica registro automático verificado; `pending` requiere revisión manual y no publica. Para la vía aprobada se persisten registro, token deshabilitado, publicación `listed=true`/`provisional` y auditoría con el challenge, en una única transacción. No se concede autorización de distribución por autoapprove.
- HTTP 400: validación, proof inválido/consumido o token existente (`token_registration_failed`, reason conocido `token_already_exists` entre otros; validaciones sintácticas mantienen sus códigos). No implica ausencia de un registro anterior.
- HTTP 409 `token_registration_conflict`, reason `token_registration_pending`: registro pendiente ya existente; no crear otro ID ni reintentar a ciegas.
- HTTP 503 `token_registration_unavailable`: error interno, no prueba ausencia. Si se perdió la respuesta, el commit podría existir. Conservar la intención y consultar antes de decidir.
- HTTP timeout, cancelación, pérdida de respuesta: mismo tratamiento de incertidumbre. No crear otro contrato ni otro registro automáticamente.

No se introduce `request_key` obligatorio ni se promete un replay POST con HTTP 202. La exclusión atómica de duplicados por ID ya registrado (pendiente/aprobado o entrada en catálogo), junto con lectura autenticada, permite recuperar el resultado sin reenviar la mutación. No equivale al protocolo de recibos `request_key` de las demás mutaciones owner. No se impone una restricción nueva de unicidad global por dirección contractual bajo IDs diferentes: el operador debe comprobar también la dirección del contrato y no cambiar el ID para resolver un conflicto.

## Recuperación de resultado (sin repetir POST)

GET `/api/v1/wallet/token-registrations?owner_address=...&wallet_challenge_id=...&wallet_signature=...&limit=100&offset=0` (alias `/api/v1/faucet/wallet/token-registrations`). Autenticación original; challenge fresco y firma nueva **para cada página**. GET consume su proof de lectura, no registra ni modifica token/publicación/distribución. No incluir firmas ni URL completas en logs. Aislamiento por propietario; Cache-Control no-store. Paginar hasta página incompleta, sin interpretar 503 como lista vacía. Campos anteriores preservados, cuatro campos aditivos:

| Campo | Tipo | Semántica |
|---|---|---|
| `token_type` | string | `erc20` |
| `decimals` | entero | precisión contractual registrada |
| `amount_wei` | string | entero decimal exacto registrado |
| `daily_budget_wei` | string | decimal exacto; `""` si se almacenó omitido |

Se conservan `id`, `token_id`, `symbol`, `name`, `address`, `status`, `reason`, `created_at`, `updated_at`. `address` corresponde al contrato. La identidad del propietario se deriva del proof, no de un campo en la respuesta. No se exponen la firma, challenge anterior, fingerprint ni IP en esta proyección. Los campos nuevos son aditivos, no requieren cambios para continuar con POST vigente; Wallet debe tolerarlos y utilizarlos para reconciliación exacta cuando corresponda.

Comparar el ID lógico original, contrato normalizado, propietario autenticado, símbolo, nombre, tipo, decimales, importe y presupuesto del journal. Si una sola fila coincide, recuperar su ID y estado; comprobar además `GET /api/v1/wallet/tokens` autenticado y `GET /api/v1/catalog/tokens` público. No exigir publicación de un pendiente. Si hay divergencia, múltiples registros posibles, registro rechazado, pagina ausente o fallo, mantener pendiente de revisión; no generar otra intención. La ausencia de una coincidencia en la lectura owner no demuestra ausencia global bajo otro propietario ni autoriza reenvío automático. El caso real requiere comprobación global de ID y contrato por el operador antes de una nueva autorización firmada. Los campos del journal original se conservan; no alterar el resultado histórico incierto.

## Diagnóstico interno

Arranque: `token registration authority binding 6570`, campos `auto_approve`, `authority_reader_available`, `registration_reader_bound`; para TESTNET autoapprove esperamos los tres true. Esto verifica el binding, no una prueba positiva de autoridad de un contrato concreto. El cliente productivo implementa `CodeAt` y `StorageAt` a altura explícita. Conserva todas las comprobaciones de cadena, metadata, código, slots, owner/rol, canonicalidad publicada y profundidad. La misma interfaz habilita el mecanismo existente de autoridad administrativa que usa ese cliente; no otorga permisos ni activa fondos.

Request: `token registration diagnostic 6570`, `request_id`, `operation` (vocabulario fijo), `authority` (disabled/reader_unavailable/verification_failed/verification_timeout/metadata_mismatch/verified/not_checked), `error_class`, `sqlite_primary`, `sqlite_extended`, `elapsed_ms`, `outcome`, `writer_returned_success`. Nunca se imprime error crudo, proof, dirección, infraestructura ni SQL. `writer_returned_success=false` no demuestra ausencia si el adaptador/commit devolvió un error incierto; utilizar recuperación. El 503 público conserva su forma y no expone diagnóstico. Una pérdida de respuesta posterior al commit no provoca un nuevo envío ni un segundo status HTTP.

## Aceptación real SCPROV1, después de desplegar 6570 y autorización independiente

Contrato existente: `0x5bD9C106c62c47c19B61613E03E38AB952ef765e`, owner `0x22D35D752A4204CC58E3FA93E944A8cceD35c310`, chain 1987374788, deploy TX `0xa4f65dd3420bd1be79357f7582bcd9b9c5a226acc505056dcaf785be9495381d`. Token ID `sctest-provisional-1`, nombre `SCAVIUM Provisional Test 1`, símbolo `SCPROV1`, decimals 18. Request histórico `e30dbc89a3d5d7c6faf92d05e760a80b`. No repetir despliegue. El challenge histórico venció y no se reutiliza.

1. Confirmar DEV PASS y despliegue Phase30 6570 (backup verificado, SHA ejecutable vivo, health/ready, configuración AUTO_APPROVE efectiva, startup binding tres true). Preservar el backup del incidente SCTEST1 y auditoría histórica. No modificar SQLite.
2. Inspección global de solo lectura (no mostrar secretos):

```bash
DB=/var/lib/scavium-faucet/scavium-faucet.db
sqlite3 -readonly -header -column "$DB" <<'SQL'
SELECT id,token_id,token_address,status FROM token_registrations
 WHERE token_id='sctest-provisional-1' OR lower(token_address)=lower('0x5bD9C106c62c47c19B61613E03E38AB952ef765e');
SELECT id,token_address,enabled FROM faucet_tokens
 WHERE id='sctest-provisional-1' OR lower(token_address)=lower('0x5bD9C106c62c47c19B61613E03E38AB952ef765e');
SELECT token_id,token_address,listed,curation_status FROM wallet_token_publication_6569
 WHERE token_id='sctest-provisional-1' OR lower(token_address)=lower('0x5bD9C106c62c47c19B61613E03E38AB952ef765e');
SQL
```

3. Si existe cualquier fila, detenerse y recuperar/comparar el registro. Si no existen filas y el operador autoriza, comprobar nuevamente chain/contrato/autoridad on-chain, usar la misma intención del journal con **challenge nuevo**, y realizar un único POST desde Wallet. No registrar otro ID ni consumir SCTEST1. Conservar request ID nuevo. No se autoriza desde este documento la ejecución.
4. Esperar HTTP 202, `Status=approved`, `Reason=verified_owner_onchain`, una fila de registro, una de token `enabled=0`, una de publicación `listed=1`, `curation_status=provisional`, auditoría `token_registration_auto_approved` para el ID del registro; el challenge del registro se consume exactamente una vez. Si fallback `pending` o 503, no repetir automáticamente: revisar diagnóstico y reconciliar la respuesta. La consulta pública `/api/v1/catalog/tokens` incluye SCPROV1 provisional; `/api/v1/tokens` no lo incluye hasta activación autorizada.
5. Consultar desde Wallet el registro y token propios, verificar aislamiento, persistencia al reiniciar y que la nueva publicación no habilita distribución. Preservar saldos, reclamos y auditoría del piloto SCTEST1. No habilitar SCPROV1, crear campañas, depositar ni reclamar como parte de esta aceptación.

Diagnóstico remoto de solo lectura por request ID después del único registro autorizado: `journalctl -u scavium-faucet --since '10 minutes ago' --no-pager | grep -F '<request ID nuevo>'`. Compartir exclusivamente líneas de diagnóstico seguro, no variables completas ni firmas. Para binding usar `journalctl -u scavium-faucet --since '10 minutes ago' --no-pager | grep -F 'token registration authority binding 6570'`.

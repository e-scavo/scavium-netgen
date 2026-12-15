# Integración Wallet Phase 10 impl26 — Faucet 6572 r2

## Contrato de referencia (inmutable)

`contrato-6572/SCAVIUM_Faucet_Impl26_CONTRATO_OWNER_ECONOMICO_Corte6572.md`, SHA256 `9e292cfa66df0207ecba84963f674a98275126c023fac66905d2a7119b7df973`. Incluye fixtures y verificador originales. Esta guía operativa no modifica el contrato, no autoriza TESTNET ni constituye una nueva revisión.

## Descubrimiento y configuración

GET `/api/v1/config`: `owner_economic_lifecycle.enabled=true`, version `6572`, `intent_proof=eip191-v1`, `intent_encoding=SCAVIUM-INTENT-LP1`, `operation_recovery=fenced-v1`, `managed_deposit_policy=durable-v1`, `intent_audience` exactamente igual al origen HTTPS esperado. El servidor solo vincula el lifecycle cuando no es dry-run, autoapprove está habilitado, existe el procesador económico y `SCAVIUM_FAUCET_PUBLIC_BASE_URL` es un origen HTTPS canónico. No deducirlo de Host ni añadir paths. No cambiar configuración operativa por esta entrega. Si capability falta o es false, detener nuevas mutaciones managed; nunca fallback con prueba genérica. Los guards duraderos siguen activos.

## Rutas y compatibilidad

Base `/api/v1`, alias wallet `/api/v1/faucet`. Consultas owner autenticadas: `/wallet/tokens`, `/wallet/campaigns`, GET `/wallet/campaigns/{id}/funding`, GET `/wallet/campaigns/{id}/funding/deposits/{tx_hash}` y GET `/wallet/operations/{request_key}`. No hay GET individual de campaña. Conservar casing histórico: `ID`, `Enabled`, `BudgetWei` en la proyección histórica de campaña; `owner_lifecycle` aditivo contiene strings económicos exactos y versiones. No derivar elegibilidad a partir de `BudgetWei` numérico o del catálogo público. Conservar timestamps RFC3339Nano, cantidades BigInt, dueño/contrato/red/id. El selector de reclamos mantiene `/tokens` y descubrimiento público, separados del catálogo owner.

La firma específica es obligatoria para POST `/wallet/campaigns`, PUT `/wallet/campaigns/{id}`, POST `/wallet/campaigns/{id}/disable`, POST `/wallet/tokens/{id}/enable-verified`, POST `/wallet/tokens/{id}/disable`, POST `/wallet/campaigns/{id}/enable-verified`, POST `/wallet/campaigns/{id}/funding/deposits` cuando el recurso es managed. Preparar el esquema de intención exacto del apartado 4.4 r2, persistir key, versiones, payload y consentimiento, solicitar POST `/wallet/intent-challenge` con proof genérica fresca, validar por separado bytes LP1/digests y mensaje, firmar EIP-191, presentar proof específica y payload exacto. No enviar autorización genérica como mutación managed ni duplicar el ledger.

## Flujo económico seguro (solo después de autorización posterior)

1. Crear campaña en borrador con distribución false. No re-registrar SCPROV1. Revisar identidad de token/campaña en GET autenticado.
2. Obtener policy positiva con `policy_id`, `issued_at`, `expires_at`, recipient, chain, contract y revisión. Mostrar consentimiento de custodia y no disponibilidad de retiro. Persistir policy origin antes del único broadcast autorizado por owner. ERC-20 y SCV se manejan por separado; confirmaciones canónicas y amounts se obtienen del contrato de política y recibo real, no se inventan.
3. Para acreditar, conciliar hash y consultar operations con `deposit:<hash hexadecimal minúsculo con 0x>`. En una renovación compatible conservar origin_policy_id y request_sha256; usar policy_id vigente y nuevo intent_sha256. Nunca enviar otra transferencia. Hold/rotación incompatible → bloqueo y procedimiento supervisado §7.4 r2. Crédito persistido con snapshot pendiente conserva respuesta 201; reconciliar y refrescar datos live, no volver a acreditar.
4. Confirmar crédito disponible y solvencia para por lo menos un reclamo; no es necesario cubrir presupuesto completo. Activación explícita de token con campaña candidata, seguida de activación independiente de campaña. No se concede autorización de pago con financiación sola. No efectuar primer claim sin autorización expresa separada.

## Recuperación de mutaciones

GET operations con proof genérica nueva. `committed` y `superseded` son resultados durables; en superseded no restaurar ni declarar vigente la activación original. `not_committed` no implica ausencia definitiva si hay ejecución activa. `execution_state` y `retry_eligible` orientan, la emisión de nueva intención realiza el fence transaccional definitivo. Mantener request_key y payload estable; no crear key nueva para evadir una pendiente. Verificar receipt/digest/identidad/estado actual. Si discrepancia, bloquear automatismo. Timeout o 503 no prueba rollback. No usar status recorder ni Request ID como recibo económico.

Budgets: genérica/emisión específica/GET operations/conciliación 12s contexto, 15s escritura, 20s cliente. Mutaciones managed, GET funding y control admin 25/28/40s. El proxy efectivo deberá verificarse al futuro despliegue (6571 tenía 30s). TTL 120s no es timeout HTTP. Autoridad 18s dentro del total, canonicalidad final acotada; no encadenar nuevas operaciones con deadline vencido. Mantener flujos legacy sin requerir el nuevo esquema.

## Procedimiento administrativo autenticado (no ejecución incluida)

Solo rol `admin` autorizado, no viewer/operator ni credenciales en Wallet. GET `/api/v1/admin/owner-lifecycle/{kind}/{id}` con `Authorization: Bearer <credencial admin>`, kind `token|campaign`. Retorna `held`, `requires_reactivation`, `resource_version`. Mantener los permisos de curaduría y revocación extraordinaria existentes. Para managed las rutas administrativas enable-verified antiguas devuelven 409; no suplir la firma owner.

Ejemplo de uso local para operador autorizado, en una etapa de aceptación explícitamente aprobada. No contiene credenciales ni un recurso de TESTNET; rellenar valores solo después de autorización. No usar `set -x`, no registrar bearer ni pegarlo en el historial. El ejemplo usa curl config vía stdin, fichero de respuesta privado y CAS. GET es lectura; **PUT modifica el estado**, no ejecutarlo durante DEV ni como comprobación del despliegue.

```bash
umask 077
read -r -s -p 'Admin bearer: ' ADMIN_BEARER; printf '\n'
# API_ORIGIN: origen HTTPS del entorno autorizado; KIND e ID exactos.
: "${API_ORIGIN:?}" "${KIND:?}" "${ID:?}"
case "$KIND" in token|campaign) ;; *) exit 2 ;; esac
URL="$API_ORIGIN/api/v1/admin/owner-lifecycle/$KIND/$ID"
api() { printf 'header = "Authorization: Bearer %s"\n' "$ADMIN_BEARER" | curl --config - --silent --show-error --fail-with-body --max-time 40 "$@"; }
api "$URL" > state.json
# Revisar state.json; confirmar autoridad y necesidad antes de preparar PUT.
# ACTION: hold o release. REASON: justificación. KEY: clave única persistida.
# EXPECTED_VERSION: resource_version exacta del GET.
```

Payload PUT (ejemplo de estructura, no de orden de actuación):

```json
{"action":"hold","reason":"motivo autorizado y documentado","request_key":"clave-original-persistida","expected_version":"sha256:<version obtenida del GET>"}
```

Persistir el payload aprobado como `admin-operation.json` antes de enviar. Solo tras aprobación explícita: `api -X PUT -H 'Content-Type: application/json' --data-binary @admin-operation.json "$URL" > result.json`. Revisar receipt audit_id/version. Ante timeout, hacer GET del recurso; no inferir causalidad por estado observado. Recuperar el resultado con la **misma** petición administrativa, actor, key y payload si corresponde; backend verifica receipt/auditoría y estado resultante, devuelve replayed o conflicto si supersedido. No crear una key nueva automáticamente. Guardar evidencia privada. `unset ADMIN_BEARER` al terminar. Release exige motivo y CAS nuevo y deja `requires_reactivation=true`; no habilita automáticamente. Si quedan firmas o envíos en curso, no declararlos cancelados por hold: conservar conciliación y reservas. No modificar SQLite manualmente.

## Validación y límites

DEV Go focal y build primero. Wallet impl26 deberá probar parsing real Dart/BigInt, firma LP1, estado de recuperación, identidad/policies y pérdida de respuesta contra la misma versión. La auditoría local Go no sustituye esta validación ni la aceptación conjunta. No repetir PRE/POST de publicación SCPROV1, no activar ni financiar en TESTNET ahora. Retiros/devoluciones y casos de rotación permanente incompatible quedan fuera de 6572; preservar journal y aplicar §7.4 r2, no inventar una acreditación alternativa.

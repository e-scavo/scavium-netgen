# SCAVIUM Faucet — Implementación 26 — Auditoría U1000 — corte 6569.4

## Fuente y alcance

Base única: `scavium-netgen-phaseX.impl26.iter6569.3.implementado.zip`, SHA256 `32deaaa2361bce294bc9b336e33604494d22efca7ba40b209a6602c5403f19d3`, 24.308.113 bytes y 7.665 entradas ZIP. Se comprobó CRC y se aprobó su verificador íntegro antes de intervenir.

Evidencia del operador: `staticcheck-report(2).txt` (SHA256 `c9149b3ee31d365cc9687ccb8b59df378ae03b3c1949c5c0d34f200e2e2fb2c5`), `gopls-report(2).txt` y `scavium-warnings-audit(1).log`. El entorno que generó estos informes usa Go 1.24.13, Staticcheck 2025.1.1/v0.6.1 y gopls 0.19.0, con `GOTOOLCHAIN=local`. `go.mod` continúa declarando Go 1.23.2; no se modifican dependencias ni herramientas del operador.

El informe Staticcheck de entrada contiene **141 diagnósticos**, de los cuales **19 son U1000: 15 declaraciones de producción y cuatro de pruebas**. Este corte aborda exclusivamente las 15 de producción. No equivale a declarar el repositorio completo libre de advertencias.

Se revisaron las reglas `.agent/rules.md`, los ocho archivos productivos alcanzados, sus referencias en código/pruebas/scripts, los reemplazos transaccionales, los tests asociados y la infraestructura de entrega 6569.1/6569.2/6569.3. Las búsquedas también contemplaron archivos Go, C y ensamblador, build tags y `go:linkname`. No aparecieron consumidores activos de los nombres retirados.

## Decisiones individuales

Las rutas de esta tabla son relativas a `cmd/scavium-faucet/`. Las referencias corresponden a nombres de funciones, no a números de línea que cambiarían al aplicar el corte.

| N.º | Declaración retirada | Archivo | Control o camino activo conservado | Decisión |
| --- | --- | --- | --- | --- |
| 1 | `(*ProgressiveEnforcer).evaluateScope` | `internal/abuse/enforcer.go` | `Evaluate` llama a `scopeScore` para IP, dirección y fingerprint y después aplica las heurísticas avanzadas; `app` conecta este motor al servicio | Eliminar wrapper e import `fmt` que solo utilizaba |
| 2 | `campaignRollbackStore` | `internal/admin/admin.go` | Create/Update/DisableCampaign, invitaciones y allowlist exigen writers `*WithAudit`; adaptadores incompletos devuelven `ErrAtomicAuditRequired` | Eliminar interfaz de compensación posterior obsoleta |
| 3 | `tokenRequestFromRegistration` | `internal/admin/admin.go` | Revisión en memoria usa `mustTokenFromRegistration` bajo mutex; SQLite usa `ReviewTokenRegistrationAtomic` | Eliminar conversión sin callers |
| 4 | `tokenAddressForAdmin` | `internal/admin/admin.go` | Su único caller era la conversión muerta anterior; los caminos vigentes conservan `common.Address` y validación persistente | Eliminar junto a su único caller |
| 5 | `requireOwnerCampaignToken` | `internal/admin/admin.go` | Memoria valida propietario y token bajo mutex; writers SQLite revalidan atribución dentro de la transacción | Eliminar preflight antiguo sin callers |
| 6 | `(*PersistentReadService).enforceDailyBudget` | `internal/faucet/persistent_service.go` | `createClaim` resuelve `dailyBudgetForClaim` y utiliza writers atómicos por token, campaña y proof; falla si la capacidad requerida no existe | Eliminar comprobación global/default-token separada de la inserción |
| 7 | `tokenRegistrationStore` | `internal/faucet/persistent_service.go` | `SubmitTokenRegistration` exige capabilities conjuntas de registro, auditoría y consumo del challenge | Eliminar interfaz simple sin uso |
| 8 | `tokenRegistrationRollbackStore` | `internal/faucet/persistent_service.go` | El writer atómico evita depender de un borrado compensatorio posterior | Eliminar interfaz; conservar métodos del store con otros usos |
| 9 | `tokenRegistrationAuditStore` | `internal/faucet/persistent_service.go` | Auditoría y registro comparten writer/transacción | Eliminar interfaz de auditoría separada sin uso |
| 10 | `(*InMemoryReadService).consumeWalletChallenge` | `internal/faucet/service.go` | `CreateClaim` valida y consume bajo el mutex que protege inserción/cuotas; proof standalone conserva su helper Locked | Eliminar wrapper con bloqueo propio sin callers |
| 11 | `(*InMemoryReadService).verifyOptionalWalletProof` | `internal/faucet/service.go` | Claims usan `checkOptionalWalletProofLocked5547`; APIs standalone usan `verifyOptionalWalletProofLocked` bajo mutex | Eliminar solo el wrapper; conservar ambos helpers Locked |
| 12 | `rejectUnpersistedAdminKey4254` | `internal/httpapi/handler.go` | Cada handler verifica `claimControlKey4247` y su capability de persistencia; falta de capacidad devuelve `admin_idempotency_unavailable` | Eliminar rechazo indiscriminado obsoleto; conservar idempotencia por operación |
| 13 | `(*Store).verifyAbuseMaintenanceIPIndex6202` | `internal/store/sqlite/abuse_maintenance_open_iter6178.go` | `verifyAbuseMaintenanceIndexes6205` comprueba seis índices, incluido remote_ip, mediante el mismo verificador de claves | Eliminar wrapper limitado a un índice |
| 14 | `isPostSendOrTerminalReservation2647` | `internal/worker/worker.go` | `isActiveReservation2650` solo admite queued/sending en reserva y limpieza; también rechaza estados vacíos/desconocidos | Eliminar helper antiguo; corregir comentario del helper activo |
| 15 | `verifyBundle6333` | `maintenance/sqlite-upgrade-rehearsal/main.go` | CLI y postvalidación usan `verifyBundleWithRequiredPrefix6466`, propagando el prefijo requerido y validando hashes/inventario/SQLite | Eliminar wrapper que fijaba prefijo cero; conservar explicación en el helper actual |

**Resultado:** las 15 declaraciones son restos de caminos reemplazados. No se halló un control desconectado que deba reconectarse. Volver a utilizar varios wrappers sería contraproducente: separar consumo de proof e inserción, imponer un presupuesto global antiguo o rechazar idempotencia donde ya está implementada.

## Revisión independiente de la modificación

La comparación AST de los ocho archivos contra la base identifica exactamente **15 declaraciones retiradas**. Las declaraciones sobrevivientes conservan su AST, excluyendo comentarios/importaciones. El diff adicional se limita al import `fmt` ahora innecesario y tres ajustes de comentarios.

No se cambia un cuerpo de función alcanzable, condición, caller, endpoint, esquema ni dependencia. Se conservan expresamente `dailyBudgetStore`, los helpers de proof terminados en `Locked`, `scopeScore`, los writers atómicos y los verificadores de índices/bundles. No aparecieron referencias activas restantes ni dependencias privadas inmediatamente huérfanas. Esta revisión AST no se presenta como ejecución de Staticcheck o gopls.

## Cobertura focal

El inventario exacto está en `scripts/impl26/focused_go_selection_6569_4.json`: **56 tests top-level en siete paquetes**, con todos sus subtests, dos pasadas sin caché de resultados.

| Paquete | Tests top-level | Riesgos concretos cubiertos |
| --- | ---: | --- |
| abuse | 8 | Umbrales, heurísticas y errores de almacenamiento |
| admin | 8 | Auditoría atómica, aprobación de token, propiedad y snapshots monetarios |
| faucet | 13 | Presupuestos, capacidades atómicas, expiración/cancelación y consumo de proof, registro autenticado |
| httpapi | 8 | Idempotencia admin, CAPTCHA/Web, proof inválida/concurrente, controles de riesgo y financiación ERC-20 |
| store/sqlite | 12 | Propiedad durable, rollback de auditoría, índices físicos, consumo único concurrente, rechazo presupuestario |
| worker | 5 | Reservas terminales/inválidas, aceptación queued/sending y limpieza cancelada |
| sqlite-upgrade-rehearsal | 2 | Verificación independiente de bundles, alteraciones y prefijo histórico exacto |

El archivo nuevo `enforcer_scopes_iter6569_4_test.go` cierra una carencia concreta de cobertura mediante `Evaluate`: seis casos de umbral (IP/dirección/fingerprint, debajo/en el límite) y tres casos de error del contador. Comprueba aislamiento del filtro, ventana temporal, categorías negativas y ausencia de autorización ante el error. No llama al helper retirado.

Se reutilizan el validador de eventos test2json 6568.1 y el supervisor de compilación 6569.2. Cada paquete se compila una vez por ejecución del runner; cada top-level y sus subtests reciben un presupuesto independiente de **180 s**, y cada compilación **600 s**. Una selección vacía/incompleta, FAIL o SKIP no se transforma en PASS.

## Evidencia y límites

La evidencia ejecutada está en `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.4.log`. Se incluyen auditoría de declaraciones, dos pasadas focales, vet de los paquetes alcanzados, guard de canonicalidad y build de Faucet y la CLI afectada. La validación posterior del ZIP final se entrega también como log separado para evitar un ciclo entre su contenido y el sello.

Las pruebas locales usan el SDK disponible **Go 1.23.2**, que satisface la directiva del módulo. La aceptación del operador debe repetirse con su **Go 1.24.13** y las herramientas ya fijadas. No se ejecutaron localmente Staticcheck 2025.1.1 ni gopls 0.19.0 y no se informa un análisis total limpio. La expectativa del nuevo informe Staticcheck es retirar estas 15 entradas (141 → 126, U1000 19 → 4), pendiente de medir con los mismos analizadores; no es un resultado observado.

## Pendientes fuera del corte

- Cuatro U1000 en pruebas: `stringError`, `stringError.Error`, `errorf` y un campo `cancel`.
- 108 SA1012 en pruebas históricas de contexto nil; requieren clasificación/justificación individual, sin sustituir entradas inválidas por `context.TODO` ni desactivar la regla globalmente.
- Seis S1038, cinco ST1013, dos ST1018 y un S1023.
- Gopls: 116 posiciones únicas del informe recibido (232 líneas por duplicación de plataforma); esta eliminación no pretende resolverlas.
- Gofmt histórico: 53 archivos reportados; no se reformatea masivamente código sellado ajeno al alcance.

## Integridad y operación

Se archivan las preimágenes exactas de los ocho Go. Los manifiestos y scripts anteriores se conservan; el audit global recibe solo un apéndice. El verificador 6569.4 reconstruye 6569.3 y verifica la cadena íntegra por copias independientes. Incluye pruebas negativas y verificación real en otro filesystem cuando está disponible, sin hardlinks ni regeneración de hashes durante la aceptación.

Este corte no modifica los contratos financieros 6564/6565/6566, la admisión 6567 ni los avances 6568/6569. No se realiza despliegue, transferencia, acreditación, cambio de campaña, reclamo, limpieza manual de SQLite ni operación Mainnet. La limpieza de advertencias no constituye una aceptación financiera ni aumenta por sí sola el avance funcional X.5.

# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6451

**Base APLICADA confirmada: 6428.** Último incremental generado antes de esta intervención: `6429–6442`, NO aplicado. Incremental actual: `6429–6451`, acumulativo y NO confirmado aplicado. Siguiente iteración 6452. Documento normativo de prioridades: `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. No reescribir auditoría histórica ni SQL 001–101.

## Iteraciones efectivamente realizadas

| Iteración | Acción | Validación / corrección |
|---|---|---|
| 6443 | PX5.2: HTTPAPI+SQLite+captcha HTTP+Web asset sobre reverse proxy TLS simulado; prueba XFF hostil, rechazo CAPTCHA, POST/idempotencia/GET | Go PASS |
| 6444 | PX5.4: inspector read-only en journal firmado sin `broadcast_inflight` cuando hay exactamente uno y coincide red/reserva `sending`; consulta RPC sin conceder permiso | Go anterior PASS |
| 6445 | PX5.4: doble corroboración, cadena/génesis, estado/identidad y denegaciones explícitas | Go focal PASS |
| 6446 | Casos RPC no canónico, NotFound, wrong-chain, génesis contradictoria, cambio de marcador | Go focal PASS |
| 6447 | PX5.1/5.2: nginx real con TLS/CA de laboratorio, CSP público y `X-Forwarded-*` | Python primera falla sólo de expectativa de header; corregido y PASS |
| 6448 | PX5.4: CLI a dos JSON-RPC HTTP locales reales, sin `eth_sendRawTransaction`, recibe `detached_signed_receipt_manual_reconciliation` | Go focal PASS |
| 6449 | PX5.4: red distinta en journal detached no marca validación ni consulta RPC | Go focal PASS |
| 6450 | Regresiones focales x2 Go, Python, Node, `go vet`, build Faucet/inspector/approver | PASS documentados |
| 6451 | Auditoría append-only, 3 documentos, runbooks, manifiesto, DIFF, ZIP y reconstrucción | Ver INTEGRIDAD_Corte6451.log |

**Límites de seguridad:** inspector NO modifica SQLite, NO retransmite ni libera fences; incluso `corroborated:true` conserva `payout_authorized:false`, `fence_release_authorized:false`, salida no cero. La ruta de recuperación normal del worker/sender no se alteró; no son equivalentes reporte y reconciliación autorizada.

## Estado detallado por hito (antes → ahora → pendientes)

| Hito | Capacidad local antes (6442) | Capacidad local actual (6451) | Código/integración pendiente | Validación externa/bloqueo y cierre |
|---|---|---|---|---|
| PX1 | Ensayo sintético upgrade/restore 068→101 y procedimiento | Sin cambios | Resolver sólo incidencias que surjan con datos legados representativos | Backup, migraciones 069–101 y rollback/restauración sobre SQLite real del usuario |
| PX5.1 | nginx/Go CSP y listener preflight | nginx auténtico+TLS local comprobado con plantilla y upstream fixture | Adaptar topología distinta si preflight del host lo descubre | Firewall cloud/host, nginx/TLS/CA reales, XFF, roles, puertos y despliegue en VPS |
| PX5.2 | Web CAPTCHA/proof-IP, reCAPTCHA/Turnstile/hCaptcha y CSP | HTTPS/proxy simulado→config/asset→CAPTCHA→claim persistido→consulta/idempotencia; nginx real fixture separada | Adaptadores Flutter externos y ajustes tras browser real; no hay Flutter en este repo | Wallet/navegador/proveedor CAPTCHA y conexiones reales, Flutter Web/Android E2E |
| PX5.3 | Dos firmas Ed25519 válidas en CLI por custodios declarados | Sin cambio | Promoción sigue operativa manual, nunca automática; evaluación de claves tras despliegue | Custodios/hardware independientes, overlap→promoción→rechazo antigua y auditoría durable |
| PX5.4 | Inspector barrera RPC dual y clasificación manual | También inspección dual de journal verificado SIN marker, con rama de operador específica y prueba HTTP local | Integración final de reconciliación autorizada worker↔RPC, sin automatismos ambiguos | Reinicio/incidente, RPC EVM/consenso real y permiso humano verificados sin doble pago |
| PX5.5 | Regresiones focalizadas PASS | Nuevos recorridos GO x2, Python nginx y Node PASS | Integración faltante de aceptación por hito | Integral SQLite, general Go, race y E2E prolongados diferidos |
| PX6.1 | Anclaje sintético reorg/recibos | Observa recibo detached no canónico local, sin finality real | Integración con consenso real | Reorg/finality real y recuperación posterior |
| Transversal | ACK/SQLite/nonce y linaje reforzados | Inspector no añade rutas de escritura; proxy prueba IP hostil | Contención/hardening profundo después de cierres | multiproceso sostenido y auditoría de linaje real |

**Porcentaje histórico global 82% antes/después (+0pp), 18% pendiente. PX5/X.5 sin ponderación auditada. Ningún hito general cerrado 100%.** Sí quedaron cerrados contratos locales del proxy HTTPS y del journal detached; no son aceptación operativa externa.

**Pruebas realizadas:** `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6451.log` y `SCAVIUM_Faucet_Impl26_BUILD_VET_Corte6451.log`. No ejecutadas: SQLite integral, `go test ./...`, race general, E2E largos, pruebas sobre EVM/SQLite/infraestructura real, navegador/Flutter/proveedores/CAPTCHA/hardware/custodios reales.

**Acción:** NO APLICAR todavía. Continuar desde 6452 acumulando **6429–N** sobre base aplicada 6428. Si se cambia de chat, usar árbol 6451 o snapshot 6428 más diferencial 6429–6451, junto a los 3 documentos Corte6451, la política y la auditoría.

# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6351

**ULTIMA BASE APLICADA CONFIRMADA: 6143.** Generado 6144-6351 sin confirmacion de aplicacion; diferencial acumulativo de 6144 a 6351 desde 6143. Ultimo corte anterior 6339; proxima iteracion 6352. No reiniciar numeracion ni reescribir auditoria append-only. ZIP con tres documentos de continuidad, manifiesto, diff y reconstruccion independiente.

## Cambio de enfoque funcional

Priorizar el cierre de capacidades funcionales y pendientes de despliegue; diferir hardening marginal sin descuidar seguridad. **6340-6351** agrego:
- `cmd/scavium-faucet/maintenance/approver-rollover`: verificador offline de autorizacion Ed25519 en fases current/overlap/promoted con clave principal y standby publicas; vincula chain/token esperados, fechas y firma, no maneja claves privadas ni cambia DB.
- `scripts/scavium-faucet-deployment-preflight.py`: inspeccion estatica sin secretos de config de nginx, systemd, env, roles, proxy/XFF; `--probe-live` HTTPS opcional hacia /health y /ready sin credenciales.
- Dos runbooks PX5.1/PX5.3 y ejemplos de claves PUBLICAS y roles en env template.

Pruebas: Go CLI x2, aprobador previo x2, rotacion HTTP/SQLite con nonce y firma x2, Python 8 tests PASS, go vet/build faucet y CLI PASS. El primer intento HTTP/SQLite fallo por GOPATH sin dependencias offline; repeticion correcta PASS. Se corrigio un fallo del extractor proxy_pass en preflight. El probe HTTPS fue exclusivamente sintetico sin red real. Migraciones 001-101 intactas.

## Estado hito general

PX1: upgrade/rollback real en copia SQLite pendiente. PX5.1: desplegar firewall/proxy/roles y probar TLS, XFF y service reales. PX5.2: Flutter/Android/captcha/proof-IP/adapters E2E pendiente. PX5.3: custodios independientes, firma externa, promocion real pendiente. PX5.4/PX6.1 RPC EVM real, finality/reorg. PX5.5 SQLite integral/race/E2E prolongados DIFERIDOS. Transversal: contencion, linaje/drift para fase posterior. **82% global historico, 18% pendiente, +0pp. X.5 no ponderado, cero hitos generales 100%.**

**NO APLICAR TODAVIA:** continuar acumulando desde 6143; no pedir pruebas reales hasta que corresponda. Si el usuario confirma aplicado otro paquete, recalcular base antes de entregar.

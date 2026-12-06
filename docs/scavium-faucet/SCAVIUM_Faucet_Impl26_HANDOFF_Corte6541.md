# SCAVIUM Faucet — HANDOFF Impl26 PhaseX — Corte 6541 (2026-12-06)

## Bases efectivas
- **DEV confirmado por operador:** ZIP completo `scavium-netgen-phaseX.impl26.iter6529-6538.1.implementado.zip`, correctivo QBFT `scripts/check-impl26-px61-6538.1.sh` PASS x2: 26 tests cada pasada, resultado 0. No errores residuales observados en el runner enviado.
- **TESTNET:** binario 6524 activo; admin/operator/viewer autenticados mediante GET por loopback; `/health` y `/ready` PASS en última evidencia. No se instaló binario nuevo ni se modificó VPS en 6539–6541.
- **6539–6541:** NUEVO incremental solo local, aún no aplicado por el operador. Diferencial sobre ZIP completo DEV 6538.1. Próxima principal **6542**.

## Implementación real 6539–6541
- **6539:** capturador root-only de SQLite online consistente en ruta nueva protegida, mediante SQLite backup API, verifica integridad, esquema mínimo, mode 0600 y SHA256; sin cambios en DB activa. `--plan` solo inspección, `--execute` requiere confirmación.
- **6540:** registro privado de reclamaciones `paused` sobre backup offline; stdout solo agregados; estado `REVIEW_REQUIRED` para pausados; sin mutaciones.
- **6541:** prueba integrada de captura->registro->preflight; runner de dos pasadas y documentación operativa con limitaciones. Se preserva el rechazo del preflight con pausados históricos.

## QA
- Runner `scripts/check-impl26-px54-6539-6541.sh`: 15 casos nuevos/integrados + 12 regresiones previas por pasada, **PASS x2** (54 ejecuciones de tests). Python `-W error::ResourceWarning`, `py_compile` y `bash -n` PASS.
- No suites integrales, race, pruebas de RPC real, captura en VPS, failover, nuevas transferencias ni modificaciones de SQLite productiva. ZIP acumulativo, diff, SHA256, auditoría y reaplicación deben verificarse antes de entregar.

## Hitos de cierre
- **PX5.1:** identidades y matriz técnica aceptadas, custodia segregada de tokens del equipo pendiente de constancia.
- **PX5.2:** consulta histórica web aceptada; MetaMask pendiente de registrar red SCAVIUM Testnet y conexión sin pago.
- **PX1:** una SQLite **legada auténtica** consistente y ensayo offline pendientes (no hay esa evidencia en ZIP).
- **PX5.3:** custodios/hardware independientes pendientes.
- **PX5.4:** dos pausados requieren revisión humana, captura real pre y post, ventana autorizada, failover real y evidencia sender/RPC. Herramientas de captura/revisión implementadas localmente; no hito general cerrado.
- **PX5.5:** integral y race diferidas por acuerdo.
- **PX6.1:** segundo operador RPC realmente independiente y criterio/evidencia de finalidad QBFT pendientes; observación sintética no prueba independencia.

**Estado histórico ponderado: 82% global / 18% pendiente. PX X.5 sin denominador ponderado auditado. Hitos generales nuevos cerrados: 0.**

## Decisión
Aplicar 6539–6541 **en DEV** cuando se vaya a preparar evidencia real PX5.4; ejecutar runner focal sin sudo. No desplegar binario 6524 ni modificar nginx/env. Requiere plan, autorización y copia de respaldo antes de cualquier intervención en VPS. No subir snapshots con secretos a chats o ZIPs.

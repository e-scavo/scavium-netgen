# SCAVIUM Faucet — Implementación 26 — Corte 5323

**Última base realmente aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5323.zip`. **Próxima iteración:** 5324.

## Trabajo efectivo desde el corte 5317

- 5318: validación productiva de puertos RPC explícitos para el comando `recover` (1..65535).
- 5319: verificación productiva de identidad de archivo después del segundo preflight de esquema y antes de abrir SQLite para escritura.
- 5320: segunda verificación de identidad después del `sqlite.Open` para no iniciar reconciliación ante sustituciones detectables. No da garantía atómica ante carreras de pathname a nivel de sistema operativo.
- 5321: regresión de autorizaciones administrativas basada en extracción directa de rutas `adminMux.HandleFunc` del router fuente, incluidos controles dinámicos y rechazo de rutas no declaradas.
- 5322: tres pasadas paquete `recover` PASS, dos pasadas focales de admin/httpapi PASS; `go vet` en tres paquetes PASS. SQLite integral y race general diferidas.
- 5323: actualización cronológica de auditoría y continuidad; paquete acumulativo, CRC y SHA256 verificados.

**Hitos generales cerrados:** ninguno. PX5.1 y PX5.4 avanzan parcialmente; PX5.3 (revocación extraordinaria) no implementado, por requerir autorización independiente y auditable sin degradar seguridad ordinaria. Global histórico estimado 82% / 18% pendiente, X.5 no recalculado sin matriz ponderada. **NO APLICAR TODAVÍA.**

## Pendientes concretos

1. PX5.3: revocación extraordinaria de tokens verificados con autorización fuera de la ruta ordinaria, auditada, idempotente y transaccional; matriz de paridad. Sin mecanismo de segunda autoridad verificado, no exponer una revocación insegura.
2. PX5.1: completar mapa de métodos por endpoint, límites de proxy y pruebas de despliegue, aprovechando inventario automático añadido en 5321.
3. PX5.4: nodo EVM externo y despliegue de recuperación; considerar apertura SQLite ligada a descriptor si se exige seguridad adversarial contra cambios de pathname.
4. PX6.1: finality/reorg EVM E2E externos.
5. PX5.2 Flutter Wallet; PX1 aceptación y snapshots; PX5.5 SQLite integral/race general locales diferidos; aproximadamente 46 E2E externos.

**Decisión:** NO APLICAR; continuar desde 5324, base 5225, incremental 5226–N.

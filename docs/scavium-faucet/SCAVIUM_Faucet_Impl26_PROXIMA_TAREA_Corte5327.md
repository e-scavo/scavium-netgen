# SCAVIUM Faucet — Implementación 26 — Corte 5327

**Última base aplicada:** 5225. **ZIP incremental acumulativo no aplicado:** `scavium-netgen-phaseX.impl26.iter5226-5327.zip`. **Próxima iteración:** 5328.

## Cambios del corte

- 5324: rechazo productivo de puerto RPC explícitamente vacío para DNS e IPv6.
- 5325: canonicalización productiva del puerto TCP RPC; sólo decimal 1..65535 sin ceros iniciales ni signos.
- 5326: pruebas focales de URLs aceptadas/rechazadas y preflight de opciones, antes de cualquier acceso a disco/red.
- 5327: `go test` paquete `recover` completo dos veces PASS; focal `admin`/`httpapi` dos pasadas PASS; `go vet` tres paquetes PASS; auditoría y continuidad acumuladas.

**Hitos generales nuevos:** ninguno. PX5.3 revocación extraordinaria no implementada ni habilitada: requiere autorización independiente verificable, evidencia, auditoría durable, idempotencia y protección transaccional. No improvisar esa vía con el bearer admin ordinario. PX5.1 matriz de rutas/métodos/proxies; PX5.4 nodo RPC externo y despliegue; PX6.1 finality/reorg externa; PX5.2 Wallet Flutter; PX1 aceptación; PX5.5 SQLite integral/race local diferidos; aproximadamente 46 E2E históricos.

**Avance estimado:** global 82%, pendiente 18%; X.5 sin recálculo verificable. **NO APLICAR:** continuar acumulando.

## Pendientes
PX5.3: especificar autoridad independiente y mecanismo extraordinario auditable de revocación; no habilitar sin evidencia segura. PX5.1: finalizar matriz de endpoints, métodos y proxies. PX5.4: probar contra EVM externo y despliegue del recovery. PX6.1: E2E finality/reorg. PX5.2 Flutter Wallet; PX1 aceptación/snapshots; PX5.5 integrales locales; E2E externos históricos. Comenzar 5328; base 5225.

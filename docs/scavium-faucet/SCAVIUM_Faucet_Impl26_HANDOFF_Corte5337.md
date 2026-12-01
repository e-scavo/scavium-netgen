# SCAVIUM Faucet — Implementación 26 — Corte 5337

**Última base aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5337.zip`. **Próxima iteración:** 5338.

## Ejecución nueva

- 5333: autorización administrativa rechaza URL absoluta, autoridad y fragmentos; regresiones PASS.
- 5334: proxy inmediato con dirección/puerto inválidos no puede suministrar identidad forwarding; suite `iputil` PASS.
- 5335: prueba en router HTTP real para admin/viewer; PASS.
- 5336: tres pasadas focales conjuntas PASS y `go vet` admin/iputil/httpapi/recover PASS.
- 5337: empaquetado acumulativo, manifiesto interno y auditoría cronológica.

**Hitos parciales:** canonicalización de autoridad URL administrativa y validación del peer del proxy. **Hitos generales cerrados adicionalmente:** ninguno. No se modifica fallback ni revocación verificada ordinaria.

**Pendientes:** PX5.3 autorización independiente y revocación extraordinaria con evidencia, auditoría durable, idempotencia y protección transaccional; PX5.1 matriz roles/endpoints/proxies y despliegue; PX5.4 EVM externo y recuperación multiproceso desplegada; PX6.1 finality/reorg EVM E2E; PX5.2 Flutter Wallet; PX1 aceptación/snapshots; PX5.5 SQLite integral/race del usuario; ~46 E2E históricos.

**Progreso global histórico estimado:** 82%; 18% pendiente. X.5 no recalculable sin ponderación. **NO APLICAR**: acumular implementación desde 5338.

## Transferencia y reglas
Base aplicada 5225. No eliminar ninguna entrada del acumulado 5226–N. Anexar nuevos cortes al FINAL de la auditoría sin reordenar prefacio ni cierre histórico. Mantener el plan de pruebas focales, sin SQLite integral ni race general. La herramienta recover es optativa. El servidor RPC usado en pruebas anteriores fue controlado; no validar falsamente EVM externo.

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

## Protocolo
Continuar con ciclos internos reales de cambio, focales, corrección y consolidación; cerrar hitos funcionales transversales. ZIP acumulativo 5226–N respecto a última base aplicada 5225; conservar CRC, SHA256, auditoría y tres documentos. No activar fallback ni revocación extraordinaria mediante credencial admin ordinaria. Reportar iteraciones y pruebas ejecutadas con precisión; no inventar incrementos de porcentaje.

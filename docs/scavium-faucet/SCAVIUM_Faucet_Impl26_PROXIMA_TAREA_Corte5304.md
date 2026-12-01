# SCAVIUM Faucet — Implementación 26 — Corte 5304

**Última base aplicada por el usuario:** 5225. **Último incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5304.zip`. **Próxima iteración:** 5305.

## Cambios realizados en 5300–5304

- 5300, productivo: restrictor del rol administrador limitado a GET/HEAD/POST/PUT/PATCH/DELETE; los demás métodos fallan cerrados. Regresión de predicado y middleware.
- 5301, productivo: rechazo de `;` en paths administrativos por ambigüedad de parámetros de segmento, tanto en la ruta cruda/canónica como en el predicado de permisos; prueba adversarial.
- 5302, pruebas: validación sobre el router HTTP real para método y rutas permitidos/prohibidos.
- 5303, validación: selección combinada de pruebas focales `admin`+`httpapi` en 3 pasadas PASS; `go vet` de ambos paquetes PASS; Go 1.23.2, offline.
- 5304, consolidación: auditoría histórica anexada al final y ZIP acumulativo con continuidad y SHA256.

**Sin ejecución de SQLite integral, race general, EVM externo ni Flutter.** No se modificaron el arranque normal, ni el fallback, ni contratos de tokens verificados, ni el comando de recuperación.

**Estado:** cierre parcial de PX5.1; ningún hito funcional general cerrado. Global estimado 82% completado / 18% pendiente, sin evidencia para reponderar. X.5 no recalculable. **NO APLICAR** hasta cierre funcional más amplio.

## Pendientes para hito general

1. PX5.1: auditar matriz completa de métodos y rutas registradas para admin/operator/viewer, proxies directos y confiables, encabezados duplicados, rutas canónicas y garantías de autorización HTTP; realizar pruebas focales antes del cierre.
2. PX5.3: diseñar una autorización extraordinaria **independiente** de la autoridad ordinaria de administrador/propietario para revocación verificada, transaccional, auditable, idempotente y fail-closed. No conceder revocación ordinaria hasta que esté implementada y probada.
3. PX5.4: validar comando de recuperación con nodo EVM real, base de ensayo y operación multiproceso desplegada. El comando existente no debe operarse en producción sin ensayos y respaldo.
4. PX6.1: aceptación E2E de finality y reorg ante EVM externo; no confundirlo con servidor HTTP JSON-RPC simulado.
5. PX5.2: validar Flutter Wallet con código, herramientas y ambiente disponibles; PX1: aceptación y snapshots; PX5.5: SQLite integral/race general deferidos al usuario; 46 E2E externos históricos por ejecutar.

**Decisión:** NO APLICAR; seguir acumulando desde 5305, rango 5226–N sobre base 5225.

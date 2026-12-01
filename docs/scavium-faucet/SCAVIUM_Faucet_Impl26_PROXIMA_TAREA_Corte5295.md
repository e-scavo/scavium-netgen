# SCAVIUM Faucet — Implementación 26 — Corte 5295

**Último corte aplicado por el usuario:** 5225. **ZIP acumulativo no aplicado:** `scavium-netgen-phaseX.impl26.iter5226-5295.zip`. **Siguiente iteración:** 5296.

## Estado acumulado acreditado

El rango 5226–5289 se conserva sin volver a iniciar la numeración ni perder modificaciones históricas. En 5268–5278 se añadió y validó el operador optativo `cmd/scavium-faucet/recover` con journal poblado y JSON-RPC local; 5279–5284 lo protegió contra selección accidental de bases ajenas y enlaces simbólicos; 5285–5289 corrigió el rol administrador aislado y unificó validación de claves durables.

## Iteraciones 5290–5295

- 5290: owner de fencing del operador validado estrictamente como identificador ASCII estable de 1–128 bytes.
- 5291: URI RPC con transporte HTTP(S)/WS(S), host y sin credenciales embebidas ni fragmento.
- 5292: pruebas del parser con entradas válidas, inválidas y variantes del owner.
- 5293: destino de resultado no nulo obligatorio antes de cualquier efecto lateral.
- 5294: error explícito para salida de resumen fallida después de una reconciliación completada; regresión JSON-RPC/SQLite.
- 5295: validaciones focales, actualización del historial, continuidad y empaquetado con SHA256.

**Pruebas efectuadas:** `go test ./cmd/scavium-faucet/recover -count=2` PASS; selección focal HTTP PX5.1 -count=2 PASS; selección focal SQLite -count=2 PASS; `go vet` `recover` y `httpapi` PASS. No se ejecutó SQLite integral/race general ni EVM externo.

## Pendientes para cierre de hitos generales

- **PX5.1:** matriz integral de roles, permisos y proxies, incluidos escenarios adversariales y autenticación.
- **PX5.3:** revocación extraordinaria con autorización independiente y certificación de paridad administrativa.
- **PX5.4:** validación de recuperación operativa desplegada con nodo EVM externo y fallos concurrentes; operador de recuperación todavía no validado en producción.
- **PX6.1:** finality y reorganizaciones EVM E2E sobre infraestructura externa.
- **PX5.2:** integración y validación Flutter Wallet.
- **PX1:** aceptación final y snapshots.
- **PX5.5:** pruebas integrales SQLite y race general, diferidas para ejecución local por el usuario.
- **E2E externos:** escenarios históricos restantes (~46), sin atribuirles éxito.

**Porcentaje histórico estimado:** global 82% terminado, 18% pendiente; X.5 sin ponderación para actualizar con rigor. Ningún hito general cerrado adicional.

**Decisión: NO APLICAR.** Mantener incremental acumulativo desde 5226 sobre última base aplicada 5225, continuar desde 5296. No activar fallback ni cambiar configuración de producción.

## Próximos cierres concretos, ordenados

1. PX5.3: fijar contrato de autorización extraordinaria independiente para revocación verificada, auditable y fail-closed; implementar en SQLite y HTTP con rollback y pruebas de denegación. No aceptar una simple clave administrativa como autorización suficiente sin especificación de seguridad.
2. PX5.1: terminar matriz de permisos/proxies entre roles admin, operator y viewer, credenciales repetidas y rutas canónicas.
3. PX5.4: validar operador recuperador con datos reales en testnet externa, respaldo y procedimientos de despliegue.
4. PX6.1: ejecutar reorganizaciones y finality externas; mantener diferidas las suites SQLite integral y race general para validación local del usuario.
5. PX5.2 y PX1: integrar Flutter Wallet y completar aceptación/snapshots cuando esté disponible su código fuente y el entorno de prueba.

No declarar un hito cerrado con meras regresiones de código aisladas. Seguir desde 5296, sin renumerar.

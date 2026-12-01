# SCAVIUM Faucet — Implementación 26 — Corte 5342

**Última base aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5342.zip`. **Próxima iteración:** 5343.

## Trabajo efectivo desde el corte 5337

- 5338: nuevo paquete verificatorio independiente Ed25519 para futura revocación extraordinaria, sin habilitar endpoint; pruebas positivas y negativas.
- 5339: enlace criptográfico de cadena e intervalos temporales máximos (15 minutos), validación UTF-8 y correcciones de desarrollo.
- 5340: comprobación de estado durable de token, versión, chainID y autoridad actual; pruebas de modificaciones adversariales.
- 5341: tres pasadas focales del verificador, dos de regresiones seleccionadas admin/HTTP, go vet PASS.
- 5342: documentación, manifiesto SHA256, ZIP histórico acumulativo.

**Advertencia crítica:** no está implementado el flujo de revocación extraordinaria; sólo se implementó su verificador autónomo. Falta almacenar y consumir durablemente el nonce en la misma transacción de modificación y auditoría, configurar la clave pública independiente y establecer el proceso de aprobación. NO agregar rutas o habilitar el cambio hasta cerrar todo el contrato.

**Pendientes:** PX5.3 revocación extraordinaria transaccional, idempotencia y auditoría/paridad; PX5.1 matriz/proxies; PX5.4 EVM externo y recuperación desplegada; PX6.1 finality/reorg externa; PX5.2 Flutter Wallet; PX1 aceptación/snapshots; PX5.5 SQLite integral y race general locales; ~46 E2E históricos. **Estimación histórica:** 82% global, 18% pendiente, X.5 sin ponderación para actualizar. **Hitos generales cerrados adicionalmente:** ninguno. **NO APLICAR**: continuar desde 5343.

## Prioridad de implementación
Desde 5343 continuar PX5.3 diseñando integración fail-closed con clave pública independiente configurada, aprobación idempotente, consumo durable y atómico de nonce, versión/identidad actual del token, registro de auditoría y rollback. Sólo exponer una operación administrativa especial cuando el contrato transaccional esté cerrado y validado. En paralelo continuar PX5.1 matriz/proxies, PX5.4 EVM externo, PX6.1 reorg/finality, PX5.2 Flutter Wallet y PX1 aceptación. No bloquear en pruebas integrales diferidas.

# SCAVIUM Faucet — Implementación 26 — Corte 5350

**Última base aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5350.zip`. **Próxima iteración:** 5351.

## Trabajo efectivo desde el corte 5342

5343: nueva operación SQLite atómica de revocación extraordinaria firmada, deliberadamente NO conectada al HTTP; requiere clave Ed25519 independiente y chainID de configuración confiable.
5344: migración 064 para ledger de nonces consumidos y regresiones de transición/cascada.
5345: rollback ante fallos de firma, estado, auditoría o ledger durable.
5346: comprobación de propietario/contrato del registro aprobado frente al token; persistencia tras reapertura.
5347: migraciones 065/066 de inmutabilidad de recibos y prueba de concurrencia sobre dos conexiones.
5348: corrección para emitir un único audit extraordinario reutilizando el CAS/cascada estándar; sin alterar la ruta de revocación ordinaria.
5349: validación del tiempo real antes de commit, pruebas focales repetidas y go vet PASS.
5350: documentación, manifiesto SHA256, ZIP histórico acumulativo.

**Límite:** no habilitar endpoint ni revocación extraordinaria en producción hasta conectar clave independiente de configuración, identidad EVM confiable, separación de roles/aprobación, pruebas HTTP e implementación segura del contrato de auditoría. La primitiva SQLite sí realiza mutación cuando se la invoca directamente; hoy no está cableada al HTTP. No modificar fallback sin autorización.

**Pendientes:** PX5.3 integración de clave/config/HTTP y certificación E2E; PX5.1 matriz/proxies; PX5.4 EVM externo y recuperación desplegada; PX6.1 finality/reorg; PX5.2 Flutter; PX1 aceptación; PX5.5 suites integrales y race locales; ~46 escenarios externos. **Global estimado histórico:** 82% / 18%. **X.5:** sin ponderación confiable. **Hitos generales nuevos:** ninguno. **NO APLICAR**.

## Protocolo
Continuar desde corte 5350 y base aplicada 5225. Implementar múltiples ciclos reales, pruebas focales/corrección y entregar ZIP acumulativo 5226–N con CRC, SHA256, auditoría histórica y tres documentos de continuidad. Completar PX5.3 integrando claves independientes, permisos/HTTP, rechazo cerrado, validación de chainID confiable y contratos de idempotencia. No habilitar ni desplegar revocación extraordinaria antes de cerrar las autorizaciones y su validación integral; no cambiar fallback. SQLite integral/race general son responsabilidad local del usuario.

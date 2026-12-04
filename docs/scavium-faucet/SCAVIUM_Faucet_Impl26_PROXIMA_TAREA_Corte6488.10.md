# SCAVIUM Faucet - PROXIMA TAREA Corte6488.10

1. Aplicar 6488.10 sobre 6488.9 en repositorio de desarrollo; `go build -o bin/staging-acceptance ./cmd/scavium-faucet/maintenance/staging-acceptance` o target Makefile. No volver a desplegar servidor; su 6488.9 funciona y fue validado en lectura.
2. Crear wallet descartable local `0600` con `--generate-test-wallet` y verificar direccion publica sin divulgar clave.
3. Antes del primer claim en HTTPS publico, confirmar proveedor CAPTCHA real y dominio autorizado, site key/secret correctos, limites/budget y permisos. CAPTCHA actual `disabled`, por lo tanto no enviar reclamos de prueba con la CLI hasta corregir configuracion.
4. Validar de manera opt-in flujo de navegador wallet+CAPTCHA y un reclamo controlado, idempotencia, worker/watchers y recibo EVM finalizado, registrando ID unico y hash publico. Detener ante fallo ambiguo, no reintentar sin inspeccionar el reclamo.
5. Luego PX1 con copia SQLite legacy consistente; PX5.1 firewall/roles/XFF; PX5.3 custodios independientes; PX5.4 recuperacion EVM supervisada; PX6.1 reorg/finality real. Suites integrales y hardening marginal diferidos.

Seguir politica `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. Global 82% / 18% historico; sin porcentajes PX5 arbitrarios; hitos generales cerrados: ninguno. Proxima funcional 6489 despues de validaciones reales o subiteracion 6488.11 ante bug bloqueante.

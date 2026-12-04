# SCAVIUM Faucet - PROMPT MAESTRO Corte6488.10

Base aplicada confirmada en desarrollo: 6488.9 (ZIP actualizado aportado). VPS testing: 6488.9 desplegado con smoke PASS; dos aceptaciones read-only PASS y admin sin credenciales HTTP 401/401. Correctivo generado: 6488.10, solo CLI de mantenimiento y documentacion. No es un corte funcional 6489.

Prioridad normativa: cerrar hitos funcionales generales y sus integraciones reales; atender fallos criticos; posponer hardening marginal, sin relajar fences, ACK, recibos canónicos, proxy/XFF, wallet ni CAPTCHA. Seguir `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y tres documentos de continuidad.

Corte6488.10 corrige el despacho de `--generate-test-wallet` desde el primer argumento real del proceso, agrega prueba de regresion y comprueba la herramienta ejecutable. No requiere redeploy del Faucet de VPS: compilar solo `bin/staging-acceptance` en desarrollo. Clave de wallet descartable solo en el equipo operador, permisos 0600, no incluir en ZIP.

CAPTCHA sigue `disabled`, worker y watcher activos, `DRY_RUN=false`: no ejecutar reclamo firmado real hasta configurar proveedor legitimo, limites de prueba y token de un solo uso. Completar aceptacion con navegador, CAPTCHA, EVM, finality y reconciliacion; PX1 DB legado, PX5.3 custodios reales, suites generales diferidas.

Protocolo incremental: sobre 6488.9 aplicar 6488.10; audit append-only, SHA256, DIFF y reconstruccion independiente. Global 82%/18% historico, PX5 sin ponderacion, cero hitos generales cerrados. No ejecutar SQLite integral, `go test ./...`, race general ni E2E prolongados sin acuerdo.

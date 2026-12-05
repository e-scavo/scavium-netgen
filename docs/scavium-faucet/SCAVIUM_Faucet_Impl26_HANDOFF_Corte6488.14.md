# SCAVIUM Faucet - HANDOFF Corte6488.14

**Base aplicada en desarrollo: 6488.13. Ultimo generado: 6488.14 NO aplicado confirmado. VPS testing: 6488.12 detenido.** Siguiente subiteracion 6488.15 si aparecen bloqueantes. No aplicar ningun diferencial 6429-N nuevamente sobre 6488.13: solo 6488.14.

**Causa tecnica verificable**: cleanup del fence tenia deadline 5s, igual al busy_timeout SQLite; ademas retry generico se agota tras 25 BUSY (~0.5s). Una prueba con escritor SQLite reteniendo escritura 5.4 s fallo con la primera correccion, luego paso con retry de cleanup delimitado por max 15s y expiry de token -100ms. No se presume que esto explique todo el fallo real remoto. Se aplico a limpieza de operador renovable y one-shot, sin cambiar autoridad, lease activo, RPC, pagos, ACK, migraciones SQL ni codigo de sender. Tests stale y token vencido siguen fallando cerrado. `go vet`, compilaciones y regresiones focales PASS; suites largas diferidas.

**Incidente principal por validar:** tras el primer claim de prueba con Turnstile (widget valido), `/api/v1/claim` HTTP500 `claim_unavailable` en 10.002s. No hay filas en requests/abuse_signals de la wallet; aun no sabemos si timeout CAPTCHA o SQLite. 6488.13 proporciona diagnostico estructurado que debe desplegarse con 6488.14. Los logs del worker muestran una caida posterior por deadline de release. El usuario detuvo servicio; no reactivar manualmente fuera del procedimiento de despliegue. No repetir el claim antes de verificar el estado durable y estabilidad del worker.

**Hitos:** PX1 SQLite real upgrade/restore; PX5.1 proxy/firewall/XFF/roles de despliegue; PX5.2 claim con CAPTCHA aceptado, Flutter y browser/wallet; PX5.3 custodios/hardware; PX5.4 recovery/worker EVM real y estabilidad; PX5.5 suites integrales diferidas; PX6.1 finality/reorg real; transversal contencion multiproceso sostenida. Cero hitos generales cerrados. Global historico 82% / 18%, sin recalc. Priorizar testing real y luego otros hitos autonomos sin hardening marginal.

**Decision: APLICAR correctivo 6488.14 en desarrollo, compilar y desplegar SOLO testing con backup, sin reclamar fondos hasta validar worker; mantener soporte de rollback.**

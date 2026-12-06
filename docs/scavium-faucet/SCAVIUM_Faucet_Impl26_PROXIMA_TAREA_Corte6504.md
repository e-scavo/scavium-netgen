# PRÓXIMA TAREA — Implementación 26 después de 6504

**Base aplicada DEV: 6500.** Delta 6501–6504 preparado, no aplicado. Último TESTNET validado 6488.24. Próxima iteración principal **6505**.

1. Aplicar 6501–6504 en DEV sobre ZIP completo 6500. Ejecutar `bash scripts/check-impl26-functional-6501-6504.sh` y `make clean && make build`; suites integrales y race diferidas.
2. Para cerrar PX5.2, considerar aceptación del navegador físico **después** de DEV y plan Phase30 con backup/rollback: configuración/status con errores, Wallet firma tardía y pausa, token CAPTCHA fresco en retry ambiguo, historial y claim con hash del pago real, paridad de elegibilidad. **No nuevo pago.** Aceptación red exterior (`--external`) y VPS (`--vps`) deben observarse en contextos distintos.
3. Avanzar con los hitos externos independientes que pueden cerrarse en paralelo: PX1 copia legada, PX5.1 firewall/roles, PX5.3 custodios/hardware, PX5.4 failover supervisado, PX6.1 segundo RPC realmente independiente y QBFT finalidad. Si un prerequisito está bloqueado, implementar otros pendientes funcionales, no endurecimientos marginales.
4. Mantener el último código TESTNET hasta despliegue supervisado; no tocar worker, journal, nonces, cuarentenas ni fondos sin evidencia y autorización. Continuar la auditoría append-only, la matriz y los tres archivos de continuidad; enviar siguiente ZIP acumulativo desde la última base **confirmada aplicada**.
5. Global histórico 82% cumplido y 18% pendiente, X.5 sin porcentaje ponderado defendible; **0 cierres generales nuevos** en 6501–6504. No inventar cifras.

**Decisión:** APLICAR DEV 6501–6504 tras este corte, VALIDAR focal + build, NO desplegar automáticamente en TESTNET. Cuando operador confirme, siguiente base 6504 y avanzar desde 6505.

# SCAVIUM Faucet — Impl26, corte interno 1537

Base aplicada por el usuario: repositorio completo 1471. Los incrementales 1472–1537 son **acumulativos no aplicados**. Conservar el ZIP diferencial sobre 1471; no exigir aplicar hitos intermedios.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Buscar `scavium-go123-dependencies-impl26-v2.zip` en las fuentes compartidas y verificar acceso a los bytes. Contiene 166 modulos y metadatos. Restaurar cache/proxy local; ejecutar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. Si no esta accesible, pedir adjuntarlo. No cambiar go.mod/go.sum ni versiones sin necesidad, ni incorporar dependencias en ZIP de implementacion.

## Ultimos hitos

1534: cancelacion antes de cooldown deshabilitado; 1535: cancelacion durante lookup de cooldown con ErrNotFound; 1536: CAPTCHA exitoso tardio tras cancelacion; 1537: decision de riesgo positiva tardia tras cancelacion. Pruebas reproducibles nuevas en `persistent_preflight_cancel_iter1534_1537_test.go`.

## Evidencia

PASS: tests nuevos; PASS: suites faucet/httpapi/iputil/abuse; PASS: race focalizado de nuevos tests. PENDIENTE: `scripts/verify-impl26-iter1396-full-acceptance.sh` sobre 1537, pruebas EVM/wallet navegador, aceptacion funcional y 46 contratos certificados. 20/46 testigos offline mapeados, 0 certificados. Estimacion historica 82% / 18% pendiente, sin nueva reevaluacion.

## Continuidad

Proxima prioridad: idempotencia y recuperacion post-COMMIT con inyeccion de fallos, sin modificar semantica de transacciones confirmadas; pruebas de integracion y certificacion X.1–X.7. No aplicar ZIP hasta que el usuario lo indique. Mantener auditoria historica y las reglas anteriores del prompt maestro.

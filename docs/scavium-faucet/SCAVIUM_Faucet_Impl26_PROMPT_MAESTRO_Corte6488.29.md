# SCAVIUM Faucet — Impl26 PhaseX — Corte acumulativo 6488.25–6488.29 (2026-12-06)

**ÚLTIMO ESTADO OPERATIVO CONFIRMADO POR EL USUARIO:** 6488.24 aplicado en DEV y desplegado en VPS TESTNET por Phase30. **6488.25 NO confirmado aplicado.** Este artefacto conserva todos los cambios de 6488.25 y agrega cuatro iteraciones reales 6488.26, .27, .28 y .29; se aplica directamente sobre 6488.24, sin requerir aplicar 6488.25 previamente. Ninguna versión >=6488.25 fue desplegada en VPS en este trabajo.

**Evidencia real existente, inalterada:** reclamo `claim_e982cdf56e6c1377e70b66174e33d115`, transacción `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223, recibo 1; GET individual y verificador SQLite+RPC+API pública en TESTNET PASS en 6488.24, 30946 confirmaciones entonces, 2 cuarentenas y 0 unresolved signed. Reinicio real systemd PX5.4 PASS como subhito. No reutilizar esta evidencia para afirmar que el historial público corregido en .27 o el failover real están aceptados en VPS: quedan pendientes.

**Prioridad inviolable:** cierre de hitos funcionales y transversales antes de hardening no bloqueante. Proteger fondos: jamás iniciar claim/transfer real, reinicio systemd o escritura SQLite automáticamente; preservar firma, nonces, fenced transitions, journal, cuarentenas, DDL, watcher de producción y configuración. Ejecutar múltiples ciclos internos de código+revisión+prueba focal+corrección+auditoría; suites integrales y race diferidas por acuerdo. Auditoría histórica append-only, tres documentos de continuidad, manifiesto SHA256, ZIP incremental acumulativo. Progreso histórico 82% completado / 18% pendiente; X.5 no recalculado sin denominador de aceptación.

## Implementaciones 6488.25–6488.29

- **6488.25:** acceptance dual-RPC estricta opt-in y anclas de bloque; código de producción sin cambios en ese corte. No confundir dual URL con doble proveedor físico ni con finalidad QBFT.
- **6488.26 (frontend):** corregido sondeo con respuesta terminal inmediata y respuestas antiguas cuando se reemplaza un reclamo; no superponer GET ni POST. Pruebas JavaScript reales por VM y regresiones del wallet/resume PASS.
- **6488.27 (Go de producción):** historial GET por dirección ahora adjunta hash de pago único/canónico para `sent/confirmed` con una sola SELECT y falla explícitamente ante evidencia inconsistente; preservada interfaz interna del worker. Pruebas reales SQLite + HTTP focal PASS x2.
- **6488.28:** verificador solo lectura exige opcionalmente presencia, paginación y contenido correcto de ese pago histórico en API pública. Wrapper del pago real con valores independientes conocidos. Aceptación REAL de esta nueva función pendiente hasta desplegar nuevo ejecutable.
- **6488.29:** rehearsal offline del Watcher con dos nodos HTTP locales: primario 503, secundario anclado, recibo canónico, sin `eth_sendRawTransaction`, y rechazo del secundario divergente. NO es failover vivo.

## Decisión de aplicación

**Aplicar el ZIP acumulativo .25–.29 en DEV sobre 6488.24**, sin aplicar separadamente .25. Ejecutar runner `bash scripts/check-impl26-px52-px54-6488.29.sh` y `make clean && make build`. El código productivo frontend+Go cambió, por lo tanto NO vale instalar solo los scripts en VPS ni afirmar que el VPS ejecuta .29. Si ambas verificaciones pasan, usar plan y `--execute` del migrador Phase30 con backup bajo intervención del operador y entorno existente, evitando emitir nuevos fondos. Comprobar posterior `active/NRestarts=0`, estados 11/10/2 y 2 cuarentenas, y el verificador de solo lectura `scripts/accept-impl26-px52-public-history-6488.28.sh` con RPC privado confiable. Seguir corrigiendo en subiteraciones si aparece falla; no saltar al próximo bloque con pruebas rojas.

## Hitos que NO pueden declararse completamente cerrados

PX5.2: pago individual confirmado en VPS PASS; historial + enlaces y comportamiento de UI solo probados localmente en .26-.29, aceptación de historial real y matriz Wallet/API/browser completa pendientes. PX5.4: reinicio real PASS y watcher failover simulado PASS; failover integrado real, preservación de barreras en condiciones de indisponibilidad y operator matrix pendientes. PX6.1: canonicalidad primaria PASS y verificador 2-RPC preparado; segundo RPC físicamente independiente no aportado, finalidad QBFT y reorg real pendientes. Transversales: revisar y consolidar contratos con evidencias sin falsear cierres generales.

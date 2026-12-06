# SCAVIUM Faucet — Impl26 PhaseX — Corte acumulativo 6488.25–6488.29 (2026-12-06)

**ÚLTIMO ESTADO OPERATIVO CONFIRMADO POR EL USUARIO:** 6488.24 aplicado en DEV y desplegado en VPS TESTNET por Phase30. **6488.25 NO confirmado aplicado.** Este artefacto conserva todos los cambios de 6488.25 y agrega cuatro iteraciones reales 6488.26, .27, .28 y .29; se aplica directamente sobre 6488.24, sin requerir aplicar 6488.25 previamente. Ninguna versión >=6488.25 fue desplegada en VPS en este trabajo.

**Evidencia real existente, inalterada:** reclamo `claim_e982cdf56e6c1377e70b66174e33d115`, transacción `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223, recibo 1; GET individual y verificador SQLite+RPC+API pública en TESTNET PASS en 6488.24, 30946 confirmaciones entonces, 2 cuarentenas y 0 unresolved signed. Reinicio real systemd PX5.4 PASS como subhito. No reutilizar esta evidencia para afirmar que el historial público corregido en .27 o el failover real están aceptados en VPS: quedan pendientes.

**Prioridad inviolable:** cierre de hitos funcionales y transversales antes de hardening no bloqueante. Proteger fondos: jamás iniciar claim/transfer real, reinicio systemd o escritura SQLite automáticamente; preservar firma, nonces, fenced transitions, journal, cuarentenas, DDL, watcher de producción y configuración. Ejecutar múltiples ciclos internos de código+revisión+prueba focal+corrección+auditoría; suites integrales y race diferidas por acuerdo. Auditoría histórica append-only, tres documentos de continuidad, manifiesto SHA256, ZIP incremental acumulativo. Progreso histórico 82% completado / 18% pendiente; X.5 no recalculado sin denominador de aceptación.

## Matriz de resultados del corte

| Iteración | Implementado / revisado | Focal ejecutada | Cerrado con evidencia |
| --- | --- | --- | --- |
| 6488.25 | verificador dual-RPC estricto read-only, anclas, wrapper sin fondos | Python 22 x2, Go fallback x2 PASS (historias .25) | herramienta preparada, NO aceptación segundo RPC real |
| 6488.26 | polling browser: terminal temprano, concurrencia, stale callbacks, protección nuevo reclamo | VM Node + regresiones JS PASS | regresión local de polling, NO aceptación browser real |
| 6488.27 | historial público hash con SELECT snapshot, fallar cerrados, adaptador opcional | SQLite + HTTPAPI Go -count=2 PASS | correctivo local, pendiente evidencia GET histórico en VPS |
| 6488.28 | bandera public-history, paginación/valor/hash/estado, wrapper del pago histórico | Python 24 casos x2 PASS, gate pre-red PASS | herramienta preparada, NO ejecución en VPS |
| 6488.29 | watcher read fallback con 2 nodos locales y cadena anclada, divergencia rechazada | chain Go -count=2 PASS | ensayo simulado, NO failover vivo |

## Riesgos y límites

Todos los ensayos .26-.29 ejecutados offline en entorno de desarrollo y sin nuevas transferencias. Se repararon un fixture UNIQUE y un fixture RPC receipt inválido antes de consolidar PASS. Se reejecutaron dos rondas Python y Go. No suite integral/race. Esta entrega contiene cambios de código productivo, por lo que su aplicación y aceptación no son idénticas a .25 (que solo era tooling/docs). Dos URLs no certifican proveedores independientes, confirmations no sustituyen finalidad QBFT. Hitos generales PX5.2, PX5.4, PX6.1 y transversales permanecen ABIERTOS. Porcentaje global 82%/18% histórico; X.5 sin denominador verificable.

## Identidad de base y decisión

Base del operador aplicada: 6488.24; .25 entregado pero NO confirmado aplicado. ZIP acumulativo de cambios **6488.25–6488.29**, aplicable DIRECTAMENTE sobre 6488.24, contiene íntegramente los 14 archivos de la entrega .25 (algunos avanzados en .28) y los nuevos .26-.29. Se recomienda APLICAR en DEV, QA y posteriormente migración controlada al VPS (no desplegada ahora). Auditar integridad/manifest sin reordenar ni truncar historia estática.

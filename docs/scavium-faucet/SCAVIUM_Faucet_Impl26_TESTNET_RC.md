# SCAVIUM TESTNET Release Candidate — objetivo obligatorio de terminación

**Decisión del operador: 16-12-2026. Incorporada en Implementación 26, corte 6573.**

Este documento fija el objetivo de los próximos cortes de Faucet PhaseX/Phase30 y la coordinación con Wallet Phase 10. Se mantiene como referencia estable; los cambios de criterio deben ser explícitos y aprobados por el operador. Los porcentajes y resultados se registran en el X.5 y handoff de cada corte, sin modificar retrospectivamente esta decisión.

## 1. Objetivo

Entregar en TESTNET un producto completo, funcional, suficientemente seguro, instalable y utilizable por terceros. Terminar los hitos funcionales transversales antes de retomar el endurecimiento adicional. No reconstruir indefinidamente el núcleo ya aceptado ni confundir una versión candidata de TESTNET con Mainnet lista para producción.

Bases acordadas: Faucet Impl26 6572.1 (DEV y TESTNET confirmados por operador), Wallet Phase10 impl26.1 (analyze limpio, 267 focales PASS, verificador y observación Windows), contrato congelado 6572 r2. El primer reclamo real SCPROV1 está conciliado, 43/43 PASS; no repetir operaciones económicas como regresión. El correctivo SQLite 6572.1 está desplegado y smoke PASS; una nueva contención real sigue pendiente de observación.

## 2. Criterio obligatorio P0–P3

| Clase | Criterio | Tratamiento |
|---|---|---|
| P0 crítico | Pérdida de fondos, corrupción, acceso no autorizado, doble pago, falla de integridad/solvencia o protección crítica | Corregir inmediatamente; bloquea RC |
| P1 bloqueante | Una funcionalidad esencial acordada no puede completarse o recuperarse de forma segura | Corregir dentro del mismo ciclo funcional; bloquea el gate correspondiente |
| P2 no bloqueante | Robustez adicional, observabilidad, ergonomía o caso límite sin impacto crítico demostrado | Registrar evidencia, impacto, mitigación y fase de retorno; diferir |
| P3 evolutivo | Nuevas capacidades, optimización, estética o ampliación de alcance | Diferir hasta completar RC |

No convertir automáticamente un incidente en P2 para alcanzar la fecha; tampoco elevar a P0/P1 sin impacto funcional o de seguridad demostrado. Si un pendiente externo bloquea una tarea, continuar con las independientes. Los pendientes diferidos permanecen abiertos; no desaparecen ni se certifican.

## 3. Orden de cierre

| Gate | Resultado requerido para TESTNET RC | Evidencia mínima |
|---|---|---|
| RC0 — Bases | Contrato estable, aceptación SCPROV1, disponibilidad y documentación coherente | Evidencia histórica aceptada y smoke; no repetir reclamo |
| RC1 — Managed owner | Crear/editar borradores, financiar/reponer, activar/desactivar token y campaña de forma independiente, reactivar con nueva autorización, scopes público/invitación/allowlist, recuperación y contabilidad | Pruebas focales reales localmente, regresión Wallet y aceptación controlada de flujos faltantes, sin repetir pagos aceptados |
| RC2 — Owner–Admin | Administración global separada, curaduría, moderación, hold/release, autoridad y permisos, coherencia catálogo/Wallet | Pruebas de API/SQLite/UI, roles y operación administrativa supervisada sobre fixture autorizado |
| RC3 — Plataformas | Windows, Linux, Android, Web funcionales según alcance acordado | Analyze/pruebas/build por plataforma y smoke real; documentar limitaciones; iOS diferido |
| RC4 — Entrega | Instalación/actualización reproducible, documentación de uso y soporte, configuración TESTNET, respaldo/rollback, versión candidata, pruebas integrales acordadas | Build y artefactos, verificación de integridad, smoke y pruebas generales en entorno operador |
| RC — Candidato externo | RC0–RC4 satisfechos, sin P0/P1 abiertos en el alcance TESTNET, limitaciones y pendientes externos explícitos | Acta de aceptación del operador; entrega a testers |

Un PASS sintético demuestra comportamiento en fixture, no certifica por sí solo la operación real en TESTNET. Un despliegue no convierte en PASS una aceptación pendiente. No exigir de nuevo evidencia ya aceptada sin regresión relevante. No crear un incremental de ambos repositorios por obligación si no existe dependencia efectiva.

## 4. Diferidos posteriores a RC (salvo evidencia de bloqueo crítico)

- Segunda VPS Faucet para failover distribuido PX5.4; R01/R02 ya existen y no son la segunda VPS.
- Custodia organizativa, hardware y controles adicionales de Mainnet (PX5.1/PX5.3), finalidad/independencia formal PX6.1 y aceptación de desastre distribuida. Mantener invariantes críticas de la versión TESTNET.
- Autoridad histórica retrospectiva SCPROV1 (no declarada PASS); causa raíz del 503 transitorio funding_read, no atribuida automáticamente a SQLite; 404 transitorios y correlación si reaparecen.
- Observación del correctivo 6572.1 ante nueva contención real; si reaparece caída o pérdida/duplicación, reclasificar P1/P0 y corregir. No forzar bloqueo en VPS real.
- Primera instalación sin DB legacy genuina (PX1), según clasificación histórica. No inventar evidencia ni migración.
- iOS, optimizaciones y mejoras estéticas menores, devoluciones/retiros autónomos y nuevas capacidades económicas fuera del contrato actual; no abrirlas como condición de RC.
- Evidencia exacta del audit histórico 6571.1 no incluida en base: conservar seal y discrepancia; no reescribir historial.

La suite integral y race general no se ejecutan indiscriminadamente en cada corte: se reservan al gate de consolidación antes de la entrega externa, con el inventario y los requisitos históricos. No son un endurecimiento prescindible.

## 5. Método y criterio de avance

1. Partir del último ZIP aplicado por el operador; respetar Impl26 y numeración histórica, entrega ZIP parcial acumulada, preimágenes, auditoría append-only, verificador y logs.
2. Implementar múltiples ciclos internos de código, prueba focal, corrección y revisión; agrupar cierres relacionados, sin detenerse por un caso P2/P3 o bloqueo externo independiente.
3. En cada entrega distinguir implementado, probado localmente, aplicado DEV, desplegado TESTNET y aceptado operativamente; actualizar X.5 sin elevar porcentajes arbitrariamente.
4. Cada pendiente nuevo debe tener identificador, gate, clase, evidencia, impacto, mitigación y condición de retorno. El handoff siguiente cita este documento y deja una lista corta y concreta de trabajo.
5. Mantener el contrato 6572 r2 congelado; cualquier incompatibilidad P0/P1 debe justificarse y coordinarse explícitamente con Wallet. No modificar infraestructura por conveniencia ni repetir operaciones económicas comprometidas.

Referencias iniciales: `SCAVIUM_Faucet_Impl26_X5_Corte6573.md`, `SCAVIUM_Faucet_Impl26_HANDOFF_Corte6573.md`, `SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6573.md`, `SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6573.md`, `SCAVIUM_Faucet_Impl26_ENTREGA_Corte6573.md`, `SCAVIUM_Faucet_Impl26_WALLET_ACEPTACION_Corte6572.1.md`, contrato 6572 r2 en `contrato-6572/`.

# Próxima tarea — Implementación 26 — desde iteración 3617

**Objetivo:** avanzar con un hito funcional pendiente de PhaseX/X.5, evitando una nueva entrega compuesta únicamente por cambios de timeouts.

1. Abrir la base completa `scavium-netgen-phaseX.impl26.iter3616.zip` y leer `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` para seleccionar el bloque pendiente de mayor impacto y con cierre viable.
2. Priorizar inspección de **PX1.3** (campañas, presupuestos, aprobación, concurrencia) y **PX6.1** (journal/ACK/reconciliación/finality/reorg) y decidir qué trabajo **productivo** falta realmente. No duplicar coberturas existentes.
3. Ejecutar varias iteraciones internas de implementación y revisión, incorporando regresiones específicas y pruebas focales si el entorno lo permite. Si se observa timeout, distinguir contención del servidor de deadlock o fallo real antes de aumentar plazos.
4. Registrar cambios, evidencias, riesgos y deudas en la auditoría estática; dejar constancia de todo lo no ejecutado.
5. Entregar ZIP incremental acumulativo **3617 o posterior sobre base 3616**, solo archivos intervenidos/nuevos, junto con porcentaje global y X.5 respaldados, hitos cerrados y pendientes.

**No bloqueantes:** el verificador estándar del usuario se observó corriendo en paralelo con shards, bajo carga elevada. No exigir esperar su finalización para avanzar en código. Las suites generales y race podrán certificarse por separado cuando corresponda.

**Referencia de progreso:** 82% global histórico / 18% pendiente; X.5 no medido; 0/46 E2E externos certificados. No recalibrar sin evidencia.

**Entorno Go 1.23.2 y dependencias offline del proyecto:** ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Revisar `go.mod` y toolchain; no suponer acceso a red.

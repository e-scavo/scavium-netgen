# PRÓXIMA TAREA — Impl26 PhaseX Corte6488.22

**1. Evidencia PX5.2/PX5.4, sin pagos:** al aplicar el delta acumulativo .22 en DEV, opcionalmente usar el nuevo script read-only de aceptación 6488.21+.22 contra la SQLite/RPC/API EXISTENTES de testing, con `--expected-quarantine` por cada reclamo histórico. Ver `SCAVIUM_Faucet_Impl26_ACCEPTANCE_RESTART_Corte6488.22.md`. Registrar JSON PASS/FAIL, fecha, `systemctl show` y no enviar otra transacción ni reiniciar servicios solo para tomar evidencia. El operador decide cuándo hacerlo; la ejecución local de mocks NO representa aceptación VPS.

**2. PX5.4 recuperación tras reinicio:** nueva prueba local 6488.22 PASS demuestra convivencia de confirmado + 2 cuarentenas en DB reabierta, poll del bucle `worker.Run` sin nuevos pagos y bloqueo de otra reserva ambigua. Para cerrar hito general, contrastar inventario de tests ya existentes de crash/SIGKILL, RPC ambiguo, journal firmado y failover con criterios reales; registrar matriz faltante y ejecutar aceptación de staging **sin nuevos pagos** si es posible. Implementar fallos funcionales demostrados, no microendurecimientos.

**3. PX6.1 reorg/finality:** regresiones focales de watcher, RPC publicado Besu, reorg en segundo control y resolución con pruebas estables pasan. Falta criterio final de pruebas independientes/failover/canonicalidad; no fabricar reorg real ni hacer pagos extra. Mantener retención de journal, marcadores y fences.

**4. PX5.2 web/API:** cerrar matriz de lectura de status confirmed, cooldown/blocked, API/web/HTTPS y roles según roadmap, sin nuevos envíos salvo permiso explícito. Otros PX1 SQLite restore/migration, PX5.1 TLS/proxy/roles, PX5.3 signer rollover/hardware, PX5.5 suites diferidas y transversales según documentación previa; si hay bloqueos externos avanzar con los otros.

**Protocolo:** secuencia 6488.N, base aplicada real 6488.20, delta acumulado .21+.22 aún no aplicado. Tres documentos actuales y auditoría estática append-only en cada entrega, pruebas focales, ZIP CRC+SHA/reconstrucción. 82%/18% global histórico; porcentaje X.5 no recalculado. Avisar únicamente cierres comprobados y cuándo aplicar.

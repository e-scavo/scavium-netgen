# PROXIMA TAREA - SCAVIUM Faucet Impl26 despues de corte6515

1. Continuar numeracion principal **6516+** desde el **estado acumulado generado 6515**, pero conservar 6500 como ultima base realmente aplicada por el operador. Proximo ZIP diferencial incluye **6501-651N completo** sobre 6500 hasta confirmar nueva aplicacion.
2. Priorizar cierres generales sobre nuevas rondas marginales: completar preparacion real de aceptacion PX5.2, con doble origen externo/VPS, evidencia auditada y sin pago nuevo. Antes de desplegar, el operador debe aplicar el acumulativo en DEV, ejecutar `scripts/check-impl26-functional-6513-6515.sh` junto con runners anteriores necesarios, y `make clean && make build`.
3. Phase30 `--plan` con cinco expectativas de pago historico exactas. Si el proxy/admin o el historial responde con evidencia inconsistente, el script FAIL con rollback; conservar evidencia y no reenviar. Verificar que el token administrativo de produccion es accesible para root si `SMOKE_ADMIN_CHECKS=yes`; no copiarlo a logs.
4. Por separado aceptar PX1 sobre copia historica real usando `.backup`, PX5.1 desde red no privilegiada (firewall/XFF/roles), PX5.3 con custodios reales, PX5.4 con failover operativo controlado y PX6.1 con RPC de operadores independientes/QBFT. Continuar otras tareas implementables si dependencias externas bloqueadas.
5. Mantener audit append-only, tres documentos de continuidad, matriz, pruebas focales, manifiesto SHA256, ZIP verificado y porcentajes justificados. No suites integrales/race durante desarrollo salvo indicacion del operador.

**No aplicar obligatoriamente el corte solo por nuevas herramientas Phase30; continuar acumulando es aceptable.** No intervenir VPS ni fondos desde el entorno de desarrollo.

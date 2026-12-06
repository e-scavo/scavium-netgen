# PROMPT MAESTRO — SCAVIUM Faucet — Implementación 26 / PhaseX — Corte 6524

## Fuente de verdad del código y la operación

- **Base operativa aplicada**: DEV **6518**, TESTNET **6518**, confirmadas por el operador el 2026-12-06. Evidencia TESTNET 6518: Phase30 y backup verificado, binario y JS SHA paritarios, servicio activo (en observación histórica), seguridad externa, un reclamo real de 1 SCAV y restart systemd PASS.
- **Cambios locales NO aplicados**: incremental diferencial **6519–6524**, acumulativo **sobre el ZIP completo 6518**, que comprende íntegramente 6519–6520 y 6521–6524. Base del próximo desarrollo **6518 + delta acumulado 6519–6524**; próxima numeración principal **6525**. No reaplicar bases antiguas ni cambiar de rama sin verificación.
- ZIP actual debe contener una copia íntegra de los **18 archivos del corte 6519–6520** y además las modificaciones nuevas, documentación, pruebas y SHA. Se verifica mediante extracción limpia sobre 6518 y checksum.
- Mantener numeración cronológica, iteraciones internas de código+prueba+corrección, auditoría estática **append-only**, hash SHA256, HANDOFF y PROXIMA_TAREA. Priorizar cierre real de hitos; no crear endurecimientos marginales que desplacen la aceptación operativa.

## Implementaciones locales nuevas

- **6519 PX5.1**: `GET /api/v1/admin/whoami` autenticado, roles sin secreto, método read-only; contrato del router y allowlist.
- **6520 PX5.1**: `scripts/accept-impl26-px51-roles-readonly-6520.py`, solamente GET de loopback y credenciales del proceso `systemd` sin imprimirlas; PASS/PARTIAL/FAIL; requiere binario 6519+ en VPS.
- **6521 PX5.2**: consulta web de reclamo histórico por ID público, aunque no exista sesión original; **GET único**, sin POST/wallet/CAPTCHA/clave idempotente.
- **6522 PX5.2**: botón «Check this claim» en historial; validación y aislamiento de operaciones asíncronas para evitar sustituir estado de otro reclamo.
- **6523 PX6.1**: comprobador QBFT dual añade `eth_getTransactionReceipt` por ambos RPC, anclado al tx/bloque/status histórico, y compara observaciones.
- **6524 PX5.2/PX6.1**: regresiones reales de navegador simulado y servidores RPC sintéticos, HTML embebido y runner focal `scripts/check-impl26-functional-6521-6524.sh`.

## Pruebas y restricciones

- Runner focal nuevo x2 PASS: JS 5 scripts por pasada, Python unittest 8 casos por pasada, Go embed 1 paquete; `node --check`/`bash -n`/`py_compile` PASS.
- Runner focal 6519–6520 x2 PASS. `go build -o ... ./cmd/scavium-faucet` PASS; no suite Go general, race ni redistribución de binarios al ZIP.
- Runner histórico 6516–6518 intentado parcialmente: JS inicial PASS, etapa de migración excedió límite local; **NO declarar PASS integral**.
- No ejecutar nuevos reclamos pagados, POST administrativos reales para probar autorización, migraciones de DB productiva ni actividad RPC sensible. No hacer deploy automático ni modificar nginx/systemd sin autorización, plan y backup.
- Nunca equiparar dos URLs RPC distintas con operadores independientes o finality QBFT; el script solo corrobora observaciones canónicas.

## Criterios de hitos pendientes

| Hito | Falta para cierre verificable |
| --- | --- |
| PX1 | Rehearsal/restore sobre **copia consistente de SQLite histórica legada real**; jamás DB productiva |
| PX5.1 | Decisión operativa roles separados vs admin-only; ejercicio de identidades reales si corresponde; no inferir aceptación por mocks |
| PX5.2 | DEV/TESTNET con web actualizado y aceptación **navegador real** manual/histórico/Wallet/CAPTCHA/resultado; consultar claim histórico sin generar otro pago |
| PX5.3 | Evidencia real de dos custodios separados/hardware |
| PX5.4 | Failover supervisado sin rebroadcast; restart systemd real ya PASS |
| PX5.5 | Integrales y race expresamente diferidas |
| PX6.1 | Segundo RPC de operador realmente independiente, recibo dual, criterio/observación QBFT-finalidad documentados |

**Estado histórico:** global **82% completado / 18% pendiente**, sin cierre de hito general nuevo en 6519–6524. Porcentaje X.5 pendiente de una ponderación auditada. Priorizar obtener evidencia operativa para cerrar PX5.1/PX5.2/PX6.1 antes de iterar en correcciones marginales.

**Aplicación recomendada:** no aplicar cada número. Se puede acumular desde 6525; para iniciar aceptación que cierre PX5.2, aplicar delta **6519–6524 completo** una sola vez en DEV sobre 6518, ejecutar los runners focales, build local, preparar fase TESTNET Phase30 con backup/rollback y aprobación específica.

# PRÓXIMA TAREA — Impl26 PhaseX Corte6488.23

**1. PX5.4 — cierre operacional sin fondos adicionales:** tras aplicar .23
solo en desarrollo, el operador puede ejecutar la aceptación READ ONLY .23
sobre la DB/RPC/API existentes de testing (ver
`SCAVIUM_Faucet_Impl26_MATRIZ_CIERRE_Corte6488.23.md`). Registrar JSON,
`systemctl show`, UTC, claim/tx confirmados y 2 cuarentenas originales.
Planificar restart de systemd únicamente en ventana controlada **y si el estado
operativo permite un reinicio seguro**, comparando el mismo pago antes/después.
No automatizar restart por ejecutar pruebas y no usar ninguna nueva wallet.
Si está bloqueado por acceso/operación, avanzar en cierre PX5.2 y PX6.1.

**2. PX6.1 — dos RPC y finalidad:** si existe segundo RPC real de confianza,
configurar por entorno `FAUCET_ACCEPTANCE_SECONDARY_RPC_URL` y ejecutar
verificador con hash/bloque/profundidad. Si no existe, el criterio queda
pendiente (no afirmar independencia por usar URLs diferentes). Conservar
regresiones reorg/finality y journal. No producir reorg ni transacciones
artificiales en VPS.

**3. PX5.2 — matriz Web/API:** verificar lectura pública del claim confirmado,
API de status/eligibility de direcciones bloqueadas, API de admin/roles y
TLS/proxy en modo lectura. Mantener el E2E real nominal como PASS; falta
formalizar controles y cerrar la matriz.

**4. Otros hitos generales:** PX1 restore/migración, PX5.1 proxy/roles,
PX5.3 rollover/hardware y PX5.5 integrales/race diferidos. Registrar
criterio de cada uno y priorizar el cierre realizable. No seguir agregando
endurecimientos marginales a PX5.4 sin fallos concretos.

**Protocolo**: base aplicada .22, incremental .23 acumulativo, múltiples ciclos
reales, tests focales, auditoría estática append-only, SHA/diff/reconstrucción,
tres documentos de continuidad, 82%/18% histórico, X.5 no recalculado.
Decisión .23: aplicar en DEV para obtener pruebas de aceptación; **NO redeploy
VPS**, no reenvíos ni cuarentenas nuevas.

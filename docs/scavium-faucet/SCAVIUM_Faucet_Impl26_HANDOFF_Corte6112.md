# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 6112

**ULTIMA BASE APLICADA CONFIRMADA: 5994. ULTIMO CORTE GENERADO: 5995-6112; sin confirmacion de aplicacion de 6097. PROXIMA ITERACION: 6113.** El ZIP es DIFERENCIAL ACUMULATIVO desde 5994, integra 5995-6097 y los cambios nuevos 6098-6112. No reiniciar numeracion ni hacer entregas solamente desde 6097 sin confirmacion del usuario.

## Implementacion efectiva 6098-6112

Se auditaron las barreras SQLite de la ruta economica de pagos firmados y de evidencia inmutable de aprobacion. Reconstruccion RED verificable: ocho casos detectaron `INSERT OR REPLACE`, `UPDATE OR REPLACE` o UPDATE de identidad que eludian triggers existentes con `recursive_triggers=OFF`, incluyendo colision de `tx_hash` entre claims, colision de `idempotency_key`, cambio de fila firmada y sustitucion de snapshots. Esto puede alterar recuperacion o procedencia de un pago; no atribuirlo a RPC real o explotacion externa.

**Seis migraciones aditivas 096-101**, sin reescritura historica ni cambios Go productivos:

- 096: BEFORE INSERT para intentos firmados versionados con colision por claim_id o tx_hash; mantiene mantenimiento version 0.
- 097: BEFORE INSERT impide REPLACE de `claim_approval_policy_snapshots_3300`.
- 098: BEFORE INSERT impide reemplazar requests versionados journaled por `id` o `idempotency_key`.
- 099: BEFORE UPDATE impide desplazar journal versionado mediante `UPDATE OR REPLACE` desde intento legacy.
- 100: BEFORE UPDATE impide desplazar claim versionado journaled desde otra fila de requests mediante UNIQUE key.
- 101: BEFORE UPDATE conserva `id` y `idempotency_key` de claims versionados con journal, sin bloquear status/transiciones normales.

Tres tests nuevos: `signed_and_approval_replace_iter6098_test.go`, `signed_replace_conflicts_iter6101_test.go`, `signed_fence_upgrade_iter6106_test.go`. Los tests nuevos cubren ademas REPLACE de otros tx_hash, identidad y compatibilidad legacy. El upgrade sintetico pre-096 con tres procesos conserva **todas las columnas** de requests/journal/snapshot y marca una vez cada migracion, PASS x2.

## Validaciones y limites

Evidencia RED reconstruida sin migraciones 096-101: ocho casos fallan efectivamente antes de la correccion; evidencia GREEN con ellas: PASS x2. Regresion SQLite focal ampliada: 86 fuentes de produccion y 53 archivos de test seleccionados, `-count=2`, PASS. Focal IP/abuso, RPC/receipt/finality simulado PASS; go vet sqlite PASS; go build faucet PASS. No se corrio `go test ./...`, SQLite integral concluyente, `go test -race` general ni E2E prolongados (DIFERIDOS POR ACUERDO). No se verificaron SQLite real del usuario, RPC EVM real, Flutter ni infraestructura/hardware productivos.

No se crea evidencia retrospectiva para aprobaciones anteriores a 034, transacciones legacy version 0 o recibos pre-075. Un administrador de esquema que quita triggers puede eludir estas restricciones; no se reivindica autenticidad criptografica.

## Hitos y decision

PX1 pendiente: backup/restore y migraciones 069-101 sobre copia de DB real; PX5.1 XFF/proxy/firewall/roles reales; PX5.2 Wallet Flutter/captcha/proof-IP/E2E; PX5.3 aprobadores Ed25519 independientes y rotacion; PX5.4 RPC EVM real y fallas de transporte; PX5.5 SQLite integral/race/E2E prolongados DIFERIDOS; PX6.1 finality y reorg real; transversal contencion multiproceso sostenida y linaje historico. Ningun hito general declarado 100% cerrado.

Global historico **82% implementado / 18% pendiente (+0pp)**. X.5, avance funcional granular y porcentajes por hito sin ponderaciones verificables. Recomendacion **APLICAR** acumulativo 5995-6112 directamente sobre base confirmada 5994, con backup SQLite antes del primer arranque por migraciones 074-101. Tras confirmacion, nueva base 6112; siguiente 6113-N. Si no se aplica, seguir acumulando 5995-N desde 5994.

# SCAVIUM Faucet PhaseX — Impl26, handoff 2280

- Base aplicada e inmutable: iter2242. ZIP de entrega: iter2243-2280, diferencial acumulativo, NO APLICAR aun.
- 2278: `Ack` comprueba todas las columnas del `INSERT transactions` con valor y tipo fisico SQLite antes de commit; rollback ante alteraciones.
- 2279: regresiones adversariales de remitente, monto, token, estado, bloque, gas y timestamps con rollback y retry.
- 2280: regresiones de NUL oculto, tipo BLOB de contadores, direccion y tipo de token; `-race` PASS en seleccion Ack2272-2278.
- Comando: `GOMODCACHE=/mnt/data/deps2242/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck227[2345678]'`.
- Pendientes: SIGKILL en ventanas de journal/Ack con concurrencia y doble payout, finality/reorg, paridad SQLite/in-memory, rendimiento O(N) de snapshots, aceptacion X.1-X.7. Prioridad siguiente: 2281, metadatos no nulos y carreras de Ack multiproceso; ejecutar suite integral cuando el bloque funcional se cierre.
- No alterar go.mod ni usar RPC real blockchain/Wallet antes del cierre. Preservar auditoria append-only y entregar solo archivos modificados/nuevos.
- Avance conservador historico: 82% / 18%; no certifica cierre.

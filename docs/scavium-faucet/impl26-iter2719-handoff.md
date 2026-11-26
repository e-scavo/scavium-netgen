# Corte 2719 — handoff


## Corte 2719 — integración SIGKILL → reconciliación → confirmación durable

- Base aplicada por el usuario: 2611. Este corte es diferencial acumulativo, no aplicar todavía.
- Iteración 2718: prueba Linux con proceso emisor SIGKILL real, liberación de barrera únicamente con recibo simulado exitoso y canónico, adquisición de fencing, observación y ResolveConfirmedSignedAttemptFenced. Se verifica commit atómico de estado confirmed, journal resuelto y una sola fila de reconciliation_confirmations; la repetición es rechazada.
- Iteración 2719: conexión SQLite independiente después del commit confirma durabilidad y rechazo de una nueva recuperación; no se invoca SendTransaction ni se rebroadcast.
- Verificación ejecutada: go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2712|2713|2718)' -count=4 -timeout 120s PASS; go vet SQLite PASS.
- Límite: evidencia de cadena simulada, sin E2E blockchain real, sin certificar 46 contratos. El estado confirmado no es necesariamente el ACK externo; verificar contrato ACK en integración antes de llamarlo cerrado.
- Pendientes prioritarios: SIGKILL precommit/postcommit del reconciliador con prueba de idempotencia; contrato ACK externo, finality/reorg, reservas versión 0, PX1.1/PX1.2/PX1.3/PX6.1 y E2E.
- Estimación histórica no recalibrada: 82% implementado, 18% pendiente, 0/46 E2E certificados.

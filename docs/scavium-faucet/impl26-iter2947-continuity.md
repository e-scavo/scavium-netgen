# SCAVIUM Faucet — continuidad impl26 corte 2947

- Base aplicada por usuario: 2822. Diferencial acumulativo no aplicado: 2823–2947.
- 2946: integración opt-in de auditoría canónica del worker en app y configuración; usa mismo RPC/Store, valida soporte de encabezados y recibos, lote acotado. Variables `SCAVIUM_FAUCET_CANONICAL_AUDIT_ENABLED` (false) y `SCAVIUM_FAUCET_CANONICAL_AUDIT_BATCH_SIZE` (20; 1..1000). No habilitar sin validación operativa.
- 2947: prueba de configuración. PASS: go test app/config/worker una vez, go test -count=3 focalizado SQLite canonical/config, go vet app/worker/config. Suite SQLite completa -count=3 excedió timeout, sin certificación integral.
- Seguridad: auditoría no reabre ni retransmite pagos. Cursor y alertas se confirman atómicamente (2943); CAS rechaza commits concurrentes, pero no hay exclusión distribuida de la fase RPC.
- Próxima tarea: exclusión multiproceso de auditoría con fencing y expiración segura; exposición operativa de alertas; pruebas de reinicio/concurrencia y posterior RPC real. Pendientes PX1.3/PX6.1, E2E 0/46. Avance histórico 82% implementado /18% pendiente.
- No pedir aplicar aún.

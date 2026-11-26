# SCAVIUM Faucet Impl26 — corte 2876

- Base aplicada: 2822. Delta acumulativo: 2823–2876; **no aplicar todavía**.
- Hito 2875: rechazo transaccional de motivos históricos de `sending` con caracteres de control, tanto en `ReleaseUnsentClaim` como en `Fail`, sin mutación parcial.
- Hito 2876: regresión positiva para Unicode legítimo en ambas salidas. Pruebas focalizadas PASS 3 repeticiones y `go vet` SQLite PASS con Go 1.23.2 offline.
- Sin ejecución de suite SQLite integral ni E2E externos. Grupos SQLite 32/32 PASS por lotes históricos, sin nueva certificación completa.
- Pendientes principales: cierre integral de reservas v0, finality/reorg transversal, PX1.1/PX1.2/PX1.3/PX6.1, blockchain RPC y ACK externo; E2E 0/46.
- Avance histórico sin recalibrar: 82% implementado, 18% pendiente. Próxima prioridad: cerrar contratos transversales funcionales, no prolongar validaciones aisladas.

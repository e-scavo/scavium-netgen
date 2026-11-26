# SCAVIUM Faucet — Implementacion 26 — continuidad iter2941

Base aplicada por usuario: 2822. Incremental acumulativo diferencial: 2823–2941. No aplicar aun.

## Implementado en 2940–2941
- API SQLite `PersistCanonicalAudit2940` con persistencia transaccional de discrepancias canonicas, idempotencia por reclamo, contador y timestamps; evita confundir errores RPC con reorg y valida identidad de confirmacion.
- `ListCanonicalAlerts2940` para lectura paginada sin mutar pagos.
- Pruebas 2940 y 2941: PASS 3 repeticiones focalizadas; `go vet` SQLite PASS.

## Pendiente prioritario
- Conectar auditoria y persistencia al ciclo operativo con politica de limites, cursor y errores; no retransmitir ante discrepancia.
- Gestion segura de alertas, reorg/finality, integracion RPC→journal→ACK y certificacion externa.
- PX1.3 instantaneas historicas, PX6.1 aceptacion integral, 0/46 E2E certificados.
- Estimacion historica sin cambios: 82% implementado, 18% pendiente.

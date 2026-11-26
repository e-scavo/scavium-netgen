# Implementación 26 — iteraciones 2779–2781


## Corte 2781 — iteraciones 2779–2781 (2026-11-26)
Base aplicada por el usuario: 2611. ZIP acumulativo diferencial: 2611 → 2781; no aplicar todavía.
- 2779: app/liveStartupRecovery475 verifica ChainID RPC para journals firmados pendientes aunque no exista broadcast_inflight; un RPC de otra red bloquea la reconciliación y preserva el journal.
- 2780: nuevo método SQLite VerifyUnresolvedSignedJournalNetwork2780 inspecciona todos los journals sin resolver y rechaza chain_id ajeno o mal tipado antes de consultar RPC.
- 2781: regresión de tipos SQLite: chain_id BLOB es rechazado; un integer válido se admite.
- Pruebas reales: go test ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/store/sqlite -run 'TestStartup(2779|2780|2777|2778|2771|2772)|TestBroadcast(2781|2767|2769)' -count=3 -timeout 180s: PASS. go vet ambos paquetes: PASS.
- Límites: no se ejecutó la suite general ni una blockchain real. No está certificado el reinicio completo del worker ni el ACK externo.
- Pendientes: ciclo real de worker y RPC con SIGKILL y pérdida de respuesta; idempotencia integral, finality/reorg, reservas v0, PX1.1/PX1.2/PX1.3/PX6.1, 46 E2E. Estimación histórica 82% implementado, 18% pendiente; E2E 0/46.

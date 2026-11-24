# SCAVIUM Faucet — Implementación 26 — corte WIP 2248

Base aplicada: 2242. Diferencial acumulativo: 2243–2248. NO APLICAR todavía.

## Hitos reales

2243: expiración monotónica inicial; 2244: postcondición de escritura de leases; 2245: validación inmediata de autoridad tras RPC; 2246: postcondición exacta de observación; 2247: fence transaccional antes del commit; 2248: revalidación del journal tras INSERT.

## Evidencia de esta tanda

Go 1.23.2 y dependencias offline: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation224[678]'` PASS; `go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation224[678]'` PASS. Primera compilación FAIL por redeclaración, corregida. No se ejecutaron pruebas globales ni blockchain/Wallet.

## Próxima tarea 2249+

Integrar recuperación X.7 multiproceso con pérdida de lease durante RPC/commit, crash/SIGKILL y sucesor legítimo, journal/Ack durable, no doble payout. Luego finality/reorg, paridad de stores y trazabilidad X.1–X.7. No declarar certificación E2E sin pruebas reales autorizadas. Conservar auditoría append-only, base 2242 y diferencial acumulativo sin depender de aplicar WIP intermedios.

Estimación histórica 82% implementado / 18% pendiente (no reestimada por esta tanda).

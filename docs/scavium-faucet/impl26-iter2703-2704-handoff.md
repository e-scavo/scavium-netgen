# Corte 2704


## Corte 2704 — iteraciones 2703–2704 (25/11/2026)

- Iter2703: nuevo inspector de evidencia on-chain de solo lectura `InspectBroadcastChainEvidence2703`. Cruza el journal firmado verificado con receipt, header canonico y profundidad de confirmaciones. No libera el marcador ni autoriza rebroadcast. La ausencia de receipt no es evidencia de no difusion.
- Iter2704: prueba de journal firmado corrupto; la inspeccion rechaza evidencia inconsistente y conserva la barrera durable.
- Verificaciones locales: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2695|2697|2698|2701|2702|2703|2704)' -count=4 -timeout 120s` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. Sin suites generales ni RPC real.
- Pendiente critico: integrar inspeccion en flujo operativo de recuperacion con pruebas de SIGKILL y una liberacion generacional segura que no asuma ausencia de receipt como rechazo. Faltan ACK end-to-end, reservas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E.
- Base aplicada 2611; no aplicar aun. Estimacion historica 82% implementado, 18% pendiente; E2E 0/46.

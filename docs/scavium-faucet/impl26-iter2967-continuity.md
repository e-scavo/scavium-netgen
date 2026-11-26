# SCAVIUM Faucet — Implementación 26 — continuidad corte 2967

- Base efectivamente aplicada por usuario: 2822. ZIP diferencial acumulativo sin aplicar: 2823–2967.
- Hito 2966: corregido éxito silencioso de UPSERT de alerta cuando existe una identidad de transacción histórica distinta; rechazo transaccional y test adversarial.
- Hito 2967: corregida salud del lease en el segundo exacto de expiración, consistente con adquisición/fencing; test de recuperación.
- Verificación local: `go test -count=3 -run 'TestCanonical2966|TestCanonical2967|TestCanonicalAlert2940|TestCanonicalAlert2941|TestCanonical2964|TestCanonical2965' ./cmd/scavium-faucet/internal/store/sqlite` PASS. `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS, Go 1.23.2 offline.
- No hubo RPC externo real, ni certificación RPC→journal→ACK, PX1.3, PX6.1 o E2E 46 contratos.
- Estimación histórica global: 82% implementado, 18% pendiente. No recalculada.
- Próxima prioridad: ejecución integral verificable del circuito RPC→journal→ACK y pruebas de reorg/finality sobre nodo blockchain controlado; posteriormente PX1.3/PX6.1 y 46 E2E.
- No pedir aplicar todavía; continuar iteraciones y acumulativo desde base 2822.

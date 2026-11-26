# SCAVIUM Faucet impl26 — 2700–2702


## Corte 2702 — iteraciones 2700–2702 (25/11/2026)

- Iter2700: InspectBroadcastRecovery lee marcador y journal en una misma transaccion SQLite (snapshot consistente).
- Iter2701: verifica criptograficamente signed_tx, hash, nonce, chain ID y firmante; expone JournalVerified sin autorizar limpieza ni retransmision.
- Iter2702: regresiones de corrupcion de bytes y drift de nonce; conserva marcador durable.
- Pruebas focalizadas TestBroadcast(2695|2697|2698|2699|2701|2702), cinco repeticiones: PASS; go vet SQLite: PASS.
- Pendiente critico: liberacion segura de marcador abandonado con evidencia on-chain y sin rebroadcast; pruebas SIGKILL y RPC->journal->ACK integrales.
- Base aplicada 2611; no solicitar aplicar el delta hasta cierre amplio; 82%/18% estimacion historica, E2E 0/46.
- Entorno Go 1.23.2; cache offline /mnt/data/cache2612, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.

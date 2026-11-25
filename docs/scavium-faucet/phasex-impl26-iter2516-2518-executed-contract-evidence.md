# Iter2516–2518 — aceptación offline ejecutada de contratos PhaseX

- Fuente normativa: `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md` (46 contratos).
- Fuente de mapeos y ejecución: `scripts/verify-impl26-iter1461-contract-evidence.py`.
- Comando realmente ejecutado (Go 1.23.2 offline): `GOMODCACHE=/mnt/data/work2405/modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local python3 scripts/verify-impl26-iter1461-contract-evidence.py --output /mnt/data/phase2516-evidence.json`.
- Resultado: `PASS 42 individually mapped offline PhaseX witnesses; 0 fully certified`.
- Evidencia: `docs/scavium-faucet/evidence/iter2516/phase2516-evidence.json` y siete transcripciones JSONL (admin, chain, config, faucet, frontend, httpapi, sqlite). Cada transcripción está asociada a SHA256 en el JSON.
- Iter2517: prueba adversarial del cruce 2514 PASS; inventario 42/46 PASS; verificador documental 1956 PX1.1 y PX1.2 estructura PASS; PX1.3 revisión histórica pendiente; PX6.1 aceptación integral pendiente.
- Iter2518: consolidación documental y empaquetado acumulativo; no se modificó código de producción.

**Distinción esencial:** 42 testigos offline realmente ejecutados NO equivalen a 42 contratos certificados de extremo a extremo. Certificación formal 0/46. Cuatro criterios no cubiertos completamente: PX1.1, PX1.2, PX1.3, PX6.1. No se ejecutó blockchain real, Wallet ni movimientos de fondos. Suites global y SQLite completa no ejecutadas.

**Pendientes:** PX1.3 baseline histórico verificable; PX6.1 acceptance completa; evidencia semántica PX1.1/PX1.2; crash dentro de SQLite Commit; cierre RPC/journal/ACK multiproceso; finality/reorg; suites integrales y pruebas reales autorizadas. Estimación histórica 82% implementado, 18% pendiente, sin recalibrar.

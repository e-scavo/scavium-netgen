# SCAVIUM Faucet — continuidad 3025–3026

## Corte 3026 — iteraciones 3025–3026 (acumulativo 3021–3026, base aplicada 3020)

- **3025 / PX6.1:** fingerprint de aceptación 1580 endurecido para rechazar symlinks de fuente (incluidos rotos y directorios) y entradas no regulares; lectura con `O_NOFOLLOW` y `fstat` para no seguir un enlace reemplazado antes de abrir. Pruebas negativas de tres variantes y regresiones PASS.
- **3026 / PX1.3:** el comparador histórico 2903 rechaza symlinks en árbol fuente y entradas ZIP de tipo enlace/no regular; exige `go.mod` y `go.sum` además de `cmd/`, para evitar promover fixtures incompletos a evidencia histórica. Pruebas adversariales 2904 PASS.
- **Pruebas ejecutadas:** `python3 scripts/verify-impl26-iter2904-px13-historical-diff-test.py`, `python3 scripts/verify-impl26-iter1580-acceptance-snapshot-test.py`, `python3 scripts/verify-impl26-iter1581-full-acceptance-gate-test.py`, `python3 scripts/verify-impl26-iter3022-acceptance-attestation-test.py`: PASS. Sin suite Go integral ni EVM real.
- **Limitación crítica:** PX1.3 no certificado porque faltan los dos snapshots completos originales que delimitan el cambio documental de PhaseX.1. PX6.1 tampoco certificado hasta ejecución integral normal/race. 0/46 E2E certificados. 82%/18% son estimaciones históricas sin recalibrar.
- **Pendiente:** verificar snapshots históricos auténticos, cerrar semántica PX1.1/PX1.2, aceptación integral PX6.1, crash SQLite Commit, RPC/journal/ACK multiproceso, finality/reorg y certificación E2E. No aplicar aún.

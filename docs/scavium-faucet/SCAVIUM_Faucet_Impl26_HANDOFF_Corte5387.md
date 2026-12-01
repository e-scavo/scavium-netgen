# SCAVIUM Faucet — Impl26 — HANDOFF corte 5387

**Base realmente aplicada: 5225.** ZIP acumulativo PENDIENTE **5226–5387**, NO APLICAR. Próxima iteración **5388**.

5382: CLI `receipt` read-only con SQLite `mode=ro` y `query_only`, coteja ledger/auditoría/estado y expectativas externas. 5383: E2E SQLite con token verificado, firma, aprobación real, nonce y cascada; rechazos por discrepancias, manipulación y enlaces simbólicos. 5384: verificación opcional de firma histórica Ed25519 y separación explícita `receipt_consistent` / `signature_verified`. 5385: parser JSON sin duplicados y límites estrictos. 5386: pruebas focales `receipt`, `approve`, `revocationauthority` 3x, HTTP 2x, `go vet` 4 paquetes PASS. 5387: auditoría histórica, runbook, continuidad y ZIP.

Sigue PX5.3 aceptación desplegada, custodia/rotación real de claves y matriz de permisos; PX5.1 roles/proxies; PX5.4 EVM externo/despliegue; PX6.1 reorg/finality EVM; PX5.2 Flutter; PX1 aceptación; PX5.5 SQLite integral/race local diferidas; ~46 E2E. Sin cambios fallback. Revocación ordinaria verificada prohibida. Estimación global 82%/18%; X.5 indeterminado.

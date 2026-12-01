# SCAVIUM Faucet — Impl26 — HANDOFF corte 5362

Base aplicada 5225; ZIP acumulativo 5226–5362 NO APLICADO; próxima iteración 5363.

5358–5362: rechazo productivo de claves JSON duplicadas en autorizaciones HTTP extraordinarias, incluyendo escapes y estructuras anidadas; pruebas unitarias/integradas con SQLite real y replay exitosamente preservado; runbook de activación, custodia, compromiso y rotación. Pruebas focales 2 pasadas PASS, `go vet` PASS. No SQLite integral ni race general.

PX5.3: endpoint + Ed25519 + transacción durable disponibles con aprobación independiente; falta validación de despliegue, políticas operativas de firma/custodia y rotación, matriz HTTP/proxies. PX5.1 matriz/proxies; PX5.4 recuperación externa/despliegue; PX6.1 finality/reorg externo; PX5.2 Flutter Wallet; PX1 aceptación/snapshots; PX5.5 pruebas locales; ~46 E2E externos. Fallback sin cambios. Mantener prohibición de revocación ordinaria de tokens verificados. Global estimado 82% /18%; X.5 sin dato verificable. NO APLICAR.

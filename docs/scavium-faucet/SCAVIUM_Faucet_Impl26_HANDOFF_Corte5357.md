# SCAVIUM Faucet — Implementación 26 — HANDOFF corte 5357

Base aplicada 5225. Acumulativo NO APLICADO: scavium-netgen-phaseX.impl26.iter5226-5357.zip. Siguiente 5358.

## Avances reales 5351–5357
Configuración independiente de clave pública Ed25519, nueva API POST /api/v1/admin/verified-revocation exclusivamente para admin + firma independiente, conexión transaccional a SQLite, formato snake_case estricto, rechazo de replay incluso tras reapertura. Regresiones focales HTTP + SQLite y tres pasadas PASS; go vet PASS. El fallback administrativo no cambia. Revocación ordinaria verificada sigue prohibida.

## Precaución
La clave privada de aprobación NUNCA se aloja en el Faucet. `SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY` solo debe configurarse tras aprobar política fuera de banda. Sin configuración, endpoint responde 503. No usar en producción antes de despliegue controlado, pruebas y proceso de custodia/rotación de claves. No declarar PX5.3 completamente cerrado.

## Pendientes
PX5.3 política operativa, custodia/rotación, validación de permisos y aceptación desplegada; PX5.1 matriz permisos/proxy; PX5.4 EVM externo/despliegue; PX6.1 finality/reorg EVM; PX5.2 Flutter Wallet; PX1 aceptación/snapshots; PX5.5 SQLite integral y race general diferidos para usuario; E2E externos históricos ~46. Estimación general 82%/18%; X.5 sin dato verificable. NO APLICAR.

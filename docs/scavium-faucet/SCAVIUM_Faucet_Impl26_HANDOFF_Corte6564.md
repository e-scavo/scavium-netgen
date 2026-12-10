# Handoff — Faucet Implementación 26 corte 6564

Base aplicada: ZIP completo 6563.1 del operador. Este corte incorpora únicamente dos dependencias funcionales solicitadas desde Wallet Phase 10 impl19.

1. `deposit_policy` en GET owner firmado `/api/v1/wallet/campaigns/{id}/funding`, con destinatario activo ERC-20/SCV, cadena, contrato, confirmaciones, TTL y SHA256 revision. Opt-in `policy_revision` y `policy_expires_at` en POST; `409 funding_policy_stale`. Recibos/direct-transfer/doble acreditación siguen custodiados por 6562.
2. Lectura pública `GET /api/v1/campaigns/compatibility` (alias `/api/v1/faucet/campaigns/compatibility`) para par *explícito* token/campaign; privacidad para pares privados/desconocidos, sin owner/budget. No cambia POST claim, que revalida.

No se agregan migraciones ni dependencias; no se mueven fondos. Código y fixtures Go probados focalmente.
TESTNET conserva binario 6563 SHA256 `125c8fb71e74de8e75eb92fab08874e789ba354f22360ca8b2d905130187d073` hasta autorizar despliegue posterior de 6564.

Contrato detallado: `SCAVIUM_Faucet_Impl26_WALLET_IMPL19_API_Corte6564.md`.
QA: `bash scripts/check-impl26-functional-6564.sh` y
`python3 scripts/impl26/verify_impl26_delivery_6564.py --check-cut-6564`.

La compatibilidad pública es orientativa, no un bloqueo/reserva; el POST sigue siendo autoridad transaccional.
Activación, transferencia de 2 SCTEST1, transferencia SCV, registro de depósitos y reclamos necesitan permisos separados.

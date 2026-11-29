# SCAVIUM Faucet - Implementacion 26 - Corte 4171

Base aplicada 3974. Incremental acumulativo 3975-4171. NO APLICAR AUN.

## Iteraciones verificadas 4170-4171
- 4170: CreateOwnerCampaignWithAuditKey canoniza los horarios del fingerprint a UTC/RFC3339Nano. Dos offsets que representan el mismo instante son una solicitud idempotente equivalente; un instante distinto sigue siendo conflicto.
- Regresion SQLite TestOwnerCampaign4170CreateKeyEquivalentTimezones PASS x2, junto con 4159 y 4162.
- 4171: Admin, App y HTTP completos PASS; go vet Admin, App, HTTP y SQLite PASS. ZIP acumulativo e integridad comprobada.
- Produccion modificada: cmd/scavium-faucet/internal/store/sqlite/authority_activation.go.
- Nueva prueba: cmd/scavium-faucet/internal/store/sqlite/owner_campaign_key_timezone_iter4170_test.go.

## Pendientes concretos
- PX1.1/PX1.2: aceptaciones documentales; PX1.3: snapshots originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa.
- PX5.3: paridad SQLite/fallback y roles.
- PX5.4: rollback y recuperacion post-commit en mutaciones restantes.
- PX5.5: integracion Wallet real, extension de idempotencia a otras mutaciones, retencion segura/archivado, validacion integral de concurrencia y fallos post-commit.
- PX6.1: RPC/EVM real, finality y reorg.
- Validacion final: 46 E2E externos; SQLite integral y race general diferidos por acuerdo.

Politica de retencion: NO eliminar automaticamente registros confirmados sin tombstones durables que impidan reutilizar request_key.

Porcentaje global historico 82%, restante 18% (no recalculado). X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente.

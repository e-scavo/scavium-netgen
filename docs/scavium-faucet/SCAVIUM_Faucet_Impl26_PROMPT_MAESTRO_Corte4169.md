# SCAVIUM Faucet - Implementacion 26 - Corte 4169

Base aplicada 3974. Incremental acumulativo 3975-4169. NO APLICAR AUN.

## Iteraciones verificadas 4167-4169
- 4167: validacion de request_key en PUT HTTP antes de consumir challenge Wallet; rechaza blancos y >128 caracteres. Regresion HTTP firmada ampliada PASS x2.
- 4168: fallback InMemory CreateOwnerCampaign rechaza request_key sin ledger durable (ErrAtomicAuditRequired). Regresion focal nueva. Evita degradacion silenciosa.
- 4169: Admin/App/HTTP completos PASS x2; go vet Admin/App/HTTP/SQLite PASS; ZIP acumulativo e integridad verificada.
- Produccion modificada: admin/admin.go y httpapi/handler.go. Pruebas modificadas/agregadas: owner_campaign_key_signed_iter4164_test.go y owner_campaign_key_fallback_iter4168_test.go.

## Politica conservadora de retencion actual
- Los resultados de owner_campaign_request_results no se purgan automaticamente: eliminarlos permitiria reutilizar claves y perder la recuperacion de respuestas post-commit.
- Politica de retencion acotada/archivado con tombstones persistentes sigue pendiente. No ejecutar DELETE sin una estrategia de no reutilizacion.

## Pendientes reales
- PX1.1/PX1.2: aceptaciones documentales; PX1.3: snapshots originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa.
- PX5.3: paridad SQLite/fallback y roles.
- PX5.4: rollback y recuperacion post-commit en mutaciones restantes.
- PX5.5: politica retencion segura, Wallet real, extension a otras mutaciones, validacion integral de concurrencia y fallos post-commit. Create/update/disable keyed cuentan con evidencia focal, no certificacion integral.
- PX6.1: RPC/EVM real, finality y reorg.
- Validacion final: 46 E2E externos; SQLite integral y race general diferidos por acuerdo.

Proxima tarea: ledger de retencion seguro y ampliacion de idempotencia a mutaciones restantes; integracion cliente Wallet externo.

Porcentaje global historico 82%, restante 18% (no recalculado). X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente.

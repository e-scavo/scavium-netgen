# SCAVIUM Faucet - Implementacion 26 - Corte 4163

Base aplicada 3974. Incremental acumulativo 3975-4163. NO APLICAR AUN.

## Iteraciones verificadas 4161-4163
- 4161: reparada ruta SQLiteReadAdminService.CreateOwnerCampaign, que rechazaba siempre request_key antes de alcanzar su adaptador keyed; contexto nil/cancelado verificado antes de escribir.
- 4161: preflight HTTP deja de exigir expected_updated_at en creaciones con request_key. Regresion 4147 actualizada. Admin/App/HTTP PASS.
- 4162: recuperacion de create keyed antes de revalidar el calendario vigente; solicitudes nuevas siguen verificando calendario, payload distinto conserva conflicto. Regresion 4162 PASS x3 junto a 4159 y 4155.
- 4163: Admin/App/HTTP completos PASS x2; go vet Admin/App/HTTP/SQLite PASS. SQLite integral y race general diferidos por acuerdo.

## Pendientes reales
- PX1.1/PX1.2: aceptaciones documentales; PX1.3: snapshots originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa.
- PX5.3: paridad SQLite/fallback y roles.
- PX5.4: rollback y recuperacion post-commit en mutaciones restantes.
- PX5.5: HTTP firmado create/disable keyed, multiproceso primera escritura de create, politica retencion, Wallet real, otras mutaciones. Idempotencia create/update/disable tiene evidencia focal, no certificacion integral.
- PX6.1: RPC/EVM real, finality y reorg.
- Validacion final: 46 E2E externos; SQLite integral y race general diferidos.

Proxima tarea: HTTP firmado create/disable keyed y concurrencia primera escritura multiproceso; politica de retencion y extension a mutaciones adicionales.

Porcentaje global historico 82%, restante 18% (no recalculado). X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente.

# SCAVIUM Faucet - Implementacion 26 - Corte 4136

Base aplicada 3974. ZIP incremental acumulativo 3975-4136. NO APLICAR AUN. SQLite integral y race general diferidos para validacion local.

## Iteraciones verificadas 4134-4136
- 4134: produccion SQLite: comparar `expected_updated_at` CAS como instante RFC3339 (zona y precision equivalentes), conservando el valor exacto almacenado para predicado SQL. Regresion de version equivalente y obsoleta, auditoria unica. Pruebas focales 4111/4119/4124/4134 PASS x2.
- 4135: produccion admin: preflight rechaza `expected_updated_at` invalido antes de consumir desafio Wallet; regresion valida UTC, offset, versiones invalidas y ruta heredada. Admin/App/HTTP completos PASS, go vet Admin/App/HTTP/SQLite PASS.
- 4136: auditoria y empaquetado incremental acumulativo. Integridad ZIP verificada.

## Hitos generales pendientes
- PX1.1/PX1.2: aceptacion documental formal; PX1.3: snapshots historicos originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa.
- PX5.3: paridad SQLite/fallback restante y roles.
- PX5.4: rollback/recuperacion de restantes mutaciones y fallos post-commit.
- PX5.5: CAS transversal y adopcion por cliente Wallet, request keys persistentes, recuperacion de respuestas perdidas, concurrencia restante.
- PX6.1: RPC/EVM real, finality y reorganizaciones.
- Validacion final: 46 E2E externos, SQLite integral y race general diferidos.

Avance historico estimado 82%, pendiente 18%, no recalculado. X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente.

## Proxima tarea 4137
Implementar idempotencia persistente por clave de solicitud en actualizaciones de campanas, incluyendo migracion, conflicto de payload, reintento post-commit, concurrencia y adopcion por cliente Wallet. Mantener el incremental acumulativo desde 3974 sin pedir aplicacion hasta cierre general mas amplio.

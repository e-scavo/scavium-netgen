# PhaseX impl26 — Iteraciones 1826–1827: campañas administrativas

## Hallazgo

Las cuatro rutas SQLite `CreateCampaign`, `CreateCampaignWithAudit`, `UpdateCampaign` y `UpdateCampaignWithAudit` conservaban una guarda de expiración SQL `julianday(end_at) > julianday('now')`. SQLite redondea las fracciones y no garantiza precisión de nanosegundos. La validación Go preexistente ya preserva precisión y compara instantes con offset correctamente, pero la guarda SQL podía contradecirla.

## Cambios

- 1826: retirar exclusivamente la guarda temporal redondeada de las cuatro consultas, conservando sin cambios las restricciones SQL de autoridad verificada, token deshabilitado y tipo ERC20. Revalidar el intervalo de campañas habilitadas antes de `COMMIT` en las tres rutas transaccionales preexistentes.
- 1827: envolver `CreateCampaign` en una transacción y revalidar antes de `COMMIT`, cerrando la ventana entre validación inicial y escritura. La operación se revierte si el intervalo expiró durante la transacción.
- Prueba adversarial `TestCampaignAdmin1826OneNanosecondWindowAcrossWritePaths`: creación/actualización auditada y no auditada con intervalo de un nanosegundo y offset horario, además de rechazo de intervalo invertido.

## Evidencia local

- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'Test.*(Campaign|Authority|182[23456])' -count=1 -timeout=120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/store/sqlite -run 'TestCampaignAdmin1826|Test.*(1822|1824|1825)' -count=1 -timeout=120s`: PASS.
- Pruebas reales EVM, aceptación integral y carrera integral: pendientes.

## Alcance y limitaciones

No modifica las reglas de autorización on-chain ni prueba por sí solo el contrato X.7 completo. No certifica multiproceso, journal firmado, finality/reorg ni doble payout. El diferencial acumulativo permanece **NO APLICAR**.

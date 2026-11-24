# SCAVIUM Faucet - Impl26 - handoff incremental 2356-2358

## Corte y contrato

- Base aplicada inmutable: implementacion 26, incremental 2242.
- ZIP diferencial acumulativo: iteraciones 2243-2358. No aplicar aun; conservar como corte de trabajo.
- Solo archivos nuevos/modificados, sin renumerar implementacion 26 ni alterar go.mod/TTL.

## Cambios validados

1. Iter2356: InMemoryAdminService.ListClaims ordena deterministamente por CreatedAt DESC e ID DESC, en paridad con SQLite; limite predeterminado 50 y offset seguro.
2. Iter2357: ListClaims y GetClaim rechazan contextos nulos o cancelados.
3. Iter2358: ListCampaigns rechaza contextos nulos o cancelados.
4. Pruebas: claim_campaign_parity_iter2356_test.go; paquete admin completo PASS y regresiones focalizadas -race PASS con dependencias Go offline.

## Pendientes y proxima tarea

- Iniciar iter2359 con paridad real SQLite/in-memory para otras superficies de lectura y mutacion, incluyendo orden temporal adversarial y cancelacion.
- Recuperacion/emision integradas, finality/reorg, rendimiento de snapshots a escala y aceptacion X.1-X.7.
- Porcentaje de seguimiento heredado: 82% / 18% pendiente; no es certificacion.
- No ejecutar blockchain/Wallet reales hasta cierre integrado. No aplicar ZIP aun.

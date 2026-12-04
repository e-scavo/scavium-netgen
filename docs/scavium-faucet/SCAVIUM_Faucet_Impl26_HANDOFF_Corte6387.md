# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6387

**ULTIMA BASE APLICADA CONFIRMADA 6143.** Nuevo estado generado 6144-6387, NO CONFIRMADO APLICADO. Siguiente iteracion 6388; mantener ZIP incremental diferencial acumulativo desde 6143 mientras usuario no confirme otra aplicacion. No modificar iteraciones historicas, audit append-only ni SQL 001-101.

## Trabajo efectivo desde 6376

- PX5.2: opcion explicita `wallet_switchEthereumChain` en Web EIP-1193; se comprueba red tras conmutar y se bloquean firmas pendientes si cambia la red. Modo manual y multibilletera EIP-6963 siguen disponibles. Test RED inicial de metodo ausente, GREEN; E2E sintentico DOM/HTTP del nuevo flujo PASS; test HTTP+SQLite firmado del 6372 PASS x2.
- PX5.4/PX6.1: CLI `rpc-rehearsal --failover-drill` con anclaje genesis/hash de bloque preaprobados; solo lectura, simula primario caido y valida secundario; cuando primario esta sano tambien verifica standby. Fallos RED por implementacion ausente y aprobacion falsa del standby -> GREEN x2. Arranque real de go-ethereum HTTP con primario 503 y secundario disponible PASS x2.
- Regresiones Node x6, Go RPC CLI x2, chain/frontend/httpapi seleccionadas x2, vet y compilaciones faucet+CLI PASS. No se hicieron suites integrales ni pruebas EVM/navegador/hardware reales. Ver VALIDACIONES_Corte6387.log.

## Hitos y limites

PX1 SQLite real/rollback; PX5.1 TLS/firewall/nginx/roles reales; PX5.2 Flutter Web/Android/captcha/proof-IP/E2E reales; PX5.3 custodios independientes y promocion; PX5.4 RPC EVM real y failover continuo de sender/watcher; PX5.5 integrales/race diferidos; PX6.1 finality y reorg real; transversal contencion/linaje. **82% global historico/18% pendiente (+0 pp), X.5 sin ponderacion, ninguno general cerrado.**

**NO APLICAR TODAVIA** mientras sea viable continuar cierres funcionales sin intervencion del usuario. Mantener el incremental acumulativo desde 6143, manifiesto, DIFF, tres documentos y pruebas focales. El ensayo pinneado NO reenvia pagos ambiguos y NO es failover automatico en ejecucion.

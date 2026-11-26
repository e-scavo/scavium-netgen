# SCAVIUM Faucet — continuidad iter2889

- Base aplicada 2822; delta acumulativo **2823–2889**, aún no aplicar.
- 2887–2889: integración firmada v0 bajo seis reinicios físicos SQLite y fences independientes: not found, RPC error, reorg, finality insuficiente, canónico y replay. La versión v0, el journal y la confirmación única se verifican en cada etapa.
- El fixture inicial violaba la inmutabilidad v0/v1 al intentar cambiar versión después de firmar; corregido creando v0 antes de `PrepareSignedTransaction`.
- Pruebas focalizadas `TestLegacy2887|TestLegacy2797|TestRecovery2395` PASS x2; suite integral y RPC externo pendientes.
- Estimación histórica global 82% implementado / 18% pendiente, E2E 0/46. Prioridad: escenarios transversales finality/reorg, PX1.1/1.2/1.3, PX6.1, ACK externo y aceptación real.

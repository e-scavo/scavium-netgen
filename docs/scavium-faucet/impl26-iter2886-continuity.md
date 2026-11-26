# SCAVIUM Faucet — continuidad iter2886

- Base aplicada: 2822. Delta acumulativo sin aplicar: 2823–2886. No solicitar aplicación aún.
- 2884: se protege `signed_payout_reservation_version` dentro de las postcondiciones transaccionales de `ReleaseUnsentClaim` y `Fail`.
- 2885: caminos positivos para v0/v1 en release/retry/terminal.
- 2886: ciclo completo SQLite local con cierre y reapertura: release v0 -> queued -> nueva reserva; terminal v0 -> failed -> no nueva reserva. Persistencia de versión v0.
- Regresiones focalizadas `TestLegacyUnsigned288[456]|TestReleaseIdentity288|TestFailIdentity288|TestLegacy2801|TestLegacy2797` PASS x3; `go vet` PASS con Go 1.23.2 y dependencias offline. Suite integral y RPC externo no ejecutados.
- Estimación histórica 82% implementado, 18% pendiente, E2E 0/46. Próxima prioridad: finality/reorg transversal y aceptación PX, no microvalidaciones repetitivas.

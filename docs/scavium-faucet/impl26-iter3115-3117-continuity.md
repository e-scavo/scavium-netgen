# SCAVIUM Faucet Impl26 - continuidad 3115-3117


## Impl26 iteraciones 3115-3117 — identidad durable y procedencia en reservas malformadas

- 3115: el worker protege una identidad durable cuando el adaptador devuelve dos snapshots con el mismo ID pero distintas CampaignID/InvitationCode, aun cuando coincidan los datos economicos. Pruebas unitarias para ambas diferencias y ambos ordenes PASS.
- 3116: prueba funcional de cleanup con adaptador malformado: la identidad contradictoria no se libera, una reserva independiente valida si se libera, y no ocurre Send ni ACK. Suite worker completa con `go test -race -count=3` PASS. `go vet` del paquete PASS en 3115.
- 3117: auditoria y empaquetado acumulativo. Base aplicada 3020; incremental 3021-3117 no aplicado. SQLite integral normal/race diferida al entorno del usuario cuando se autorice aplicar.
- Pendientes: PX6.1 aceptacion integral, PX1.3 snapshots historicos autenticos, PX1.1/PX1.2 evidencia semantica, EVM finality/reorg real, 46 E2E formales. Global historico 82%/18%; X.5 no cuantificado. No declarar certificacion integral. NO APLICAR TODAVIA.

# SCAVIUM Faucet Impl26 - corte 2689


## Corte 2689 - iteraciones 2687, 2688 y 2689

Base aplicada por el usuario: 2611. Corte acumulativo: 2689. Entrega exclusivamente diferencial desde 2611.

- 2687: AuthorizeSignedBroadcast exige que signed_tx se decodifique como transaccion Ethereum y que su hash coincida con el hash del journal.
- 2688: la autorizacion exige request.status=sending e identidad canonica; no autoriza estados terminales.
- 2689: regresion con bytes firmados validos de otra transaccion y hash de texto anterior; rechazo confirmado.
- Verificaciones: TestSignedBroadcast(2685|2687), 5 repeticiones PASS; go vet SQLite PASS. Suites generales diferidas.
- Limite: comprobacion atomica solo antes de RPC, NO mantiene lease durante SendTransaction ni cierra la carrera RPC/reconciliacion.
- Pendientes: protocolo durable durante RPC, recuperacion integral RPC-journal-ACK, version 0, finality/reorg, PX1.1/1.2/1.3/6.1, 46 E2E sin certificar.
- Avance historico no recalibrado: 82% implementado / 18% pendiente. No aplicar aun.
- Entorno Go 1.23.2 y dependencias offline del proyecto: scavium-go123-dependencies-impl26-v2.zip, 166 modulos, GOTOOLCHAIN=local, GOPROXY=off.

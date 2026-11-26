# SCAVIUM Faucet — hito 2723


## Corte 2723 — atomicidad de BeginSignedBroadcast

Base aplicada: 2611; acumulativo previo: 2722. Se corrigio una ventana TOCTOU entre AuthorizeSignedBroadcast y la insercion de broadcast_inflight. La verificacion criptografica del journal (bytes, hash, nonce, chain ID, firmante, identidad y estado sending) ahora se ejecuta bajo la misma transaccion SQLite escritora que persiste la barrera. Se extrajo authorizeSignedBroadcastTx2723 para compartir el protocolo entre la API publica y BeginSignedBroadcast. Regresion TestBroadcast2723BeginRejectsCorruptSignedJournalWithoutMarker: un nonce alterado no crea marcador; al restaurarlo se permite Begin/End. Pruebas focalizadas x3 PASS; go vet sqlite PASS, Go 1.23.2 offline. Suites globales y blockchain real diferidas.

Pendientes: ACK externo integral, certificacion de no-rebroadcast extremo a extremo, version historica 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E. Avance historico 82%/18%, E2E 0/46. No aplicar todavia.

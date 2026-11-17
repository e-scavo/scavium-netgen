# SCAVIUM Faucet PhaseX — implementación 26, incremental 884

## Detección de colisiones históricas de nonce

La preparación y las tres rutas de lectura de recuperación ahora verifican que no existan **dos registros históricos** que compartan `(chain_id, nonce, lower(sender_address))`, aunque ambos estén resueltos. Una colisión indica evidencia durable contradictoria y debe bloquearse antes de preparar o interpretar pagos. La comprobación se ejecuta dentro del snapshot/transacción de cada ruta, después de validar tipos e identidad histórica.

Se agrega `TestSignedNonce884RejectsDuplicateResolvedHistory`: crea dos claims resueltos con el mismo nonce/emisor/cadena, comprueba rechazo en startup, listado, consulta individual y preparación, y verifica ausencia de nueva escritura. No se efectúa RPC ni se resuelve automáticamente la evidencia.

**Limitaciones:** las transacciones de lectura son atómicas solo por llamada; no garantizan atomicidad con RPC ni validan finalidad on-chain. La suite Go 1.24+, race y E2E quedan pendientes de ejecución/aceptación. Se conservan las estimaciones históricas X.5 97% y PhaseX 82%.

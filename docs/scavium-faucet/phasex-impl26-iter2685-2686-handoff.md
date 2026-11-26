# SCAVIUM Faucet - iteraciones 2685-2686


## Corte 2686 - autorizacion pre-RPC durable (iteraciones 2685-2686)

- Base aplicada por el usuario: **2611**. Ultimo corte generado: **2686**; no aplicado.
- Produccion: `chain/sender.go` incorpora el contrato opcional `SignedBroadcastAuthorizer`, invocado despues de persistir el journal y antes de `SendTransaction`; en caso de rechazo, el emisor queda bloqueado, sin liberar el nonce firmado.
- Produccion: `sqlite/signed_broadcast_authorization_iter2685.go` valida dentro de una transaccion SQLite de escritura que el journal exacto permanece sin resolver y que no hay fence activo.
- Pruebas: `signed_broadcast_authorization_iter2685_test.go` comprueba permiso valido, fence adquirido por otra conexion, liberacion del fence y rechazo tras ACK.
- Verificado: SQLite pruebas focalizadas 3 repeticiones PASS; chain 2 repeticiones PASS; `go vet` ambos paquetes PASS. No se ejecutaron suites generales.
- **Limitacion critica**: esta verificacion NO mantiene un lease durante la llamada RPC y no cierra la ventana entre COMMIT de autorizacion y `SendTransaction`; el fencing atomico y la reconciliacion simultanea siguen pendientes. No certificar como exactamente-once ni como cierre E2E.
- Proxima implementacion: disenar y probar lease de broadcast persistente con token/generacion y transiciones de recuperacion; bloquear reconciliacion concurrente durante llamada RPC o definir transicion durable de estado que obligue a reconciliar antes de resolver; incluir caidas SIGKILL y prueba contra RPC controlado.
- Pendientes historicos: RPC->journal->ACK integral, version 0, finality/reorg, PX1.1/1.2/1.3/6.1, 46 contratos E2E (0 certificados).
- Estimacion historica sin recalibrar: 82% implementado, 18% pendiente. No indicar aplicar todavia.

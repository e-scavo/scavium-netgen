# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5844

**ULTIMA BASE APLICADA: 5822. ULTIMO GENERADO: 5844, NO aplicado. ZIP acumulativo: `scavium-netgen-phaseX.impl26.iter5823-5844.zip`. Proxima iteracion: 5845.** Mantener diferencia completa respecto de los bytes originales del ZIP aplicado 5822 y preservar los avances de 5830, 5836 y este corte.

## Ciclos tecnicos 5837-5843

1. **5837-5838 - vinculacion estricta al Store del contexto Wallet:** se identifico que `ownerCampaignTx5801` aceptaba una `*sql.Tx` proveniente de otro `Store`. Al invocar un writer de otra base SQLite desde la callback, la escritura se redirigia silenciosamente a la base del challenge. Ahora la transaccion viaja como `{store, tx}` y se devuelve error si el `Store` no coincide. Test `TestIter5837...` verifica create/update/disable entre dos bases distintas, sin consumo de proof ni mutaciones; tras corregir el Store, el challenge se consume exactamente una vez. Un fallo inicial de fixture de test (variable `err` residual en disable) se corrigio y la prueba paso.
2. **5840 - rechazo de transacciones Wallet anidadas:** `RunOwnerCampaignWalletMutation` evita iniciar una segunda transaccion con un contexto que ya contiene la transaccion Wallet exterior. El riesgo era confirmar una transaccion en otra base y despues revertir la exterior. Test real con dos bases verifica la denegacion, rollback de ambas operaciones y challenges disponibles para ejecucion posterior independiente.
3. **5841 - conexiones separadas al mismo archivo:** prueba adicional con dos Stores abiertos en el mismo path; no presta el `sql.Tx` de una instancia a otra. Tras rechazo, opera correctamente con la instancia de origen y el segundo handle observa el commit.
4. **5842 - recuperacion durable keyed:** prueba de create, update CAS y disable keyed con challenges ECDSA nuevos tras respuesta perdida. Replay no duplica auditoria/recibo; colision de payload con misma clave falla sin quemar proof. Los cambios al contexto no rompen el protocolo.
5. **5843 - regresion, vet y build:** focal seleccionado `-count=5` PASS, `go vet -tests=false` seis paquetes PASS, `go build -p 2 ./cmd/scavium-faucet/...` PASS. Las compilaciones de paquetes completos de tests historicos no finalizaron antes del timeout, por eso no se atribuye PASS; suites integrales siguen diferidas.

**5844:** auditoria append-only, documentos de continuidad, API, logs y ZIP acumulativo; etapa de empaquetado no contabilizada como implementacion funcional.

## Restricciones y riesgos

Se preservan la revocacion verificada, fallback, proxy/XFF, go.mod/go.sum y migracion 069. Los tests focales usan Go 1.23.2 offline, frente al Go 1.24 del usuario. La garantia actual exige propagar el contexto recibido por la callback y que el Store del challenge sea el mismo que usa el writer; **no garantiza transacciones entre bases ni adapters que desechen intencionalmente ese contexto**. Cuando ambos wrappers opacos ocultan la identidad SQLite, aun no es posible demostrar acoplamiento; no atribuir atomicidad a esa configuracion.

Discrepancias historicas del manifiesto 5822: 28 rutas ausentes declaradas (27 logs, 069 restaurada desde 5830) y 10 hashes discordantes de tests. El usuario atribuye parte de los logs a .gitignore y considera gofmt una posible causa de diferencias binarias; NO sobrescribir ni inventar archivos anteriores. Diferenciar comparacion byte a byte de compatibilidad funcional.

## Pendientes por hito

PX1 snapshots/aceptacion; PX5.1 proxy/firewall/XFF/roles productivos; PX5.2 Flutter Wallet web/android, captcha/riesgo/proof-IP/E2E, decoradores opacos y aceptacion; PX5.3 custodia/rotacion y aprobadores Ed25519 independientes reales; PX5.4 y PX6.1 RPC EVM/finality/reorg externos; PX5.5 SQLite integral concluyente, race general, E2E prolongados diferidos al usuario; validar migracion 069 con base real.

**0 hitos generales adicionales cerrados. Global historico 82% implementado / 18% pendiente (+0 pp). X.5, proporcion funcional por hito y variaciones individuales: sin ponderacion historica reproducible. NO APLICAR TODAVIA:** avanzar con cierres independientes y prueba de adaptadores/infraestructura externa cuando esten disponibles.

# SCAVIUM Faucet — Implementación 26 / PhaseX — Auditoría del corte 6568

Fecha: 2026-12-11. Fuente de código: ZIP completo 6567 suministrado en el proyecto, SHA256 `5714a0af050199b13b78749a5060c5e449fe74c83e803a069144ce0730e76604`. El verificador 6567 pasó sobre una extracción independiente antes de intervenir. Este documento distingue evidencia del operador, defectos reproducibles y aceptación pendiente.

## 1. Evidencia operativa recibida

El operador confirmó el primer reclamo ERC-20 desde Wallet Desktop Phase 10 impl22 contra Faucet 6567 mediante `wallet_proof`, sin CAPTCHA. R01 y R02 coincidieron en 15/15 verificaciones por nodo. Esta aceptación on-chain es **PASS informado por el operador**, no una nueva operación realizada durante este corte.

| Campo | Evidencia |
| --- | --- |
| Campaña / token | `sctest1-pilot-1` / `sctest1` |
| Claim | `claim_fc202b4b0f0d453ec3bbbf9781a38add` |
| Request HTTP original | `fca77e1a309ca0d5148343c899d4f45e` |
| Cadena | `1987374788` |
| TX | `0x62e0b19a61329dbbbe33ef3145e8639240f08947f16f2ed295d097e73bc006d7` |
| Bloque | `9244591` |
| Hash publicado del bloque | `0xf3d588ddc4dd6b41f8f0e02a35bfdda1619b590c22356f873552d3734db518a3` |
| Nonce / receipt status | `2310` / `1` |
| Confirmaciones observadas | `335`, observación histórica; no parámetro dinámico del código |
| ERC-20 transferido | `1000000000000000000` unidades mínimas |
| Gas / precio efectivo | `51527` / `1000` wei |
| Gasto efectivo | `51527000` wei |

Se conserva la clave de idempotencia original en la base y en el journal de Wallet. Los diagnósticos y el plan de reparación no la imprimen. La clave no debe sustituirse al recuperar el resultado.

El contexto del chat anterior recuperó el HTTP 500 original de `2026-12-11T22:48:29.576512Z` (19:48:29, Argentina) y los tiempos de preparación/resolución `22:48:34.763914Z` / `22:48:43.569569Z`. Una respuesta previa citaba etapa `enqueue` y el rechazo `acknowledgement recipient differs from signed payload`; no se presenta esa recuperación resumida como un nuevo acceso directo al journal del VPS. No se dispone aquí del error interno original de Enqueue que permita distinguir una carrera de estado de un error concreto SQLite.

## 2. Causas identificadas

### ACK ERC-20 validado con semántica nativa

`chain/sender.go` construye la transacción ERC-20 con destino EVM igual al contrato, valor nativo cero y calldata `transfer(address,uint256)`. Su `domain.Transaction` representa el pago económico: destinatario del token e importe ERC-20.

En 6567, `store/sqlite/signed_attempts_iter77.go:validateAckSignedPayload2009` comparaba esos últimos campos directamente con `signedTx.To()` y `signedTx.Value()`. Una transferencia ERC-20 legítima podía transmitirse y luego fallar al persistir el ACK. El reproducer 6568 ejecutado sobre una copia intacta de 6567 falló exactamente con `acknowledgement recipient differs from signed payload`.

La corrección separa los dos contratos. Para ERC-20 se comprueban contrato, cero valor nativo, selector y longitud exactos, codificación canónica, beneficiario e importe contra la reserva durable. El ACK económico y su lectura posterior se contrastan con ese beneficiario/importe. La comprobación de hash, firma, sender, nonce y cadena permanece. Los ACK nativos y el contrato histórico de metadatos omitidos mantienen sus verificaciones.

### Salida del proceso después del ACK rechazado

La ruta está comprobada en código: `worker/worker.go` propaga `persist acknowledgement`; `app/app.go` comunica el fallo por `BackgroundErrors`; `main.go` cierra HTTP y la aplicación y termina con `os.Exit(1)`. La política de reinicio del supervisor puede arrancar de nuevo el servicio. No se elimina esta parada de seguridad: se corrige la validación del pago legítimo que la provocaba. La atribución temporal exacta al evento del VPS debe conservar su journal original.

### HTTP posterior a un commit durable

El servicio crea el claim y su admisión/reservas atómicamente, y luego ejecuta Enqueue y la lectura de respuesta. Una falla posterior no revierte ese commit. Además, el worker puede recuperar una fila `received` antes del Enqueue del handler; la operación estricta de cola rechaza entonces retroceder un estado ya avanzado. En 6567 ese error llegaba al caso genérico HTTP 500, que no describía que el claim ya existía.

6568 conserva Enqueue estricto. Cuando una lectura autoritativa confirma el mismo reclamo y su avance, devuelve el resultado existente. Si el resultado sigue sin poder recuperarse, emite HTTP 503 `claim_unavailable` con `details.claim_id`, `outcome=claim_committed` y `recovery_required=true`, y registra una clase interna acotada y etapa. Un resultado durable desconocido no se cuenta como rechazo ni autoriza otro claim. El código corrige las rutas reproducibles; no inventa un código SQLite del incidente original.

### Recuperación contable incompleta

`store/sqlite/signed_reconciliation_resolution_iter83.go:resolveConfirmedSignedAttemptTx` insertaba la transacción confirmada sin columnas de token; SQLite aplicaba los defaults nativos. También copiaba destino/valor del sobre EVM y omitía `settleOwnerGas6562`. Esto explica la combinación `requests=sctest1`, `transactions=native`, valor cero y reserva sin liquidar después de recuperar un journal.

La recuperación ahora reconstruye el pago económico desde la reserva, lo vincula con los bytes firmados y persiste todas las columnas de token. En claims financiados exige el receipt canónico completo, el evento Transfer exacto y el precio efectivo. La escritura terminal y el débito real de gas se confirman juntos.

## 3. Cobertura transversal y límites

| Camino | Tratamiento en 6568 |
| --- | --- |
| ACK normal y lectura de ACK durable | Validación económica específica de ERC-20 y conservación de controles nativos. |
| Watcher con evidencia de receipt | Conserva fencing/canonicalidad y usa el límite común de liquidación. |
| Confirmación/fallo mediante API terminal histórica | No puede confirmar contabilidad financiada sin evidencia efectiva de gas. |
| Reconciliación firmada directa | Metadata económica completa y liquidación atómica. |
| Reconciliación firmada con fence y observación | Mismo escritor final, observación ligada a receipt y controles de concurrencia existentes. |
| Lectura de la prueba de conciliación | Contrasta el pago económico ERC-20 con reserva, calldata y metadata; no compara beneficiario/importe con contrato/cero. |
| Recuperación tras reapertura/reinicio | Usa el mismo escritor corregido; no añade otro envío. |
| Claim ya confirmado por una versión anterior | Herramienta oficial explícita de plan/aplicación, con auditoría; no barrido automático al iniciar. |
| Consulta pública por claim ID | Conservada; devuelve el hash persistido del pago existente. |
| Consulta por clave original | Nuevo GET de solo lectura y comprobación de la intención original, sin CAPTCHA, firma nueva, consumo de challenge, Enqueue ni CreateClaim. |

El límite de liquidación valida identidad de reserva/claim/transacción/journal, precio y uso de gas, techo reservado y estado terminal. Un segundo débito idéntico es idempotente; uno contradictorio falla. Los negativos deben demostrar rollback íntegro ante evidencia faltante, discrepante o alteración por triggers.

## 4. Reparación histórica controlada

El comando `cmd/scavium-faucet/maintenance/accounting-reconcile` pertenece al proyecto y usa una API transaccional del store. Su modo predeterminado es lectura. No crea SQLite, no ejecuta migraciones, no inicia worker y no dispone de sender, firma ni retransmisión.

El plan vincula claim, hash exacto, cadena, journal firmado, reserva, transacción existente y evidencia de ambos RPC. Se usa el hash de bloque publicado por Besu/QBFT, nunca `Header.Hash()`. Se verifican receipt exitoso, contrato, evento ERC-20, receptor, importe, gas y profundidad; se repiten las observaciones para detectar cambios. Dos URLs distintas no prueban independencia administrativa: esa selección sigue a cargo del operador.

Aplicar requiere el SHA256 del plan revisado y una identidad de operador. El escritor adquiere una transacción SQLite, revalida el estado y la cadena y cambia sólo los campos contables derivados autorizados. La migración 114 agrega el journal de reparación append-only. Preserva bytes firmados, claves de idempotencia, identidad del claim, nonce, reservas originales y créditos. Un reintento con el mismo plan confirma la aplicación auditada sin duplicar movimientos. Los comandos exactos están en el handoff del corte.

El resultado **esperado después de la aplicación real**, no declarado alcanzado por esta entrega, es:

| Magnitud | Unidades mínimas / wei |
| --- | ---: |
| Crédito ERC-20 | 2000000000000000000 |
| ERC-20 distribuido | 1000000000000000000 |
| ERC-20 disponible | 1000000000000000000 |
| Crédito SCV | 600000000 |
| Reserva original | 300000000 |
| Gas gastado | 51527000 |
| Reserva liberada | 248473000 |
| Gas disponible | 548473000 |
| Confirmados / pendientes | 1 / 0 |

## 5. Validación y aceptación

Los resultados efectivos y los ciclos de corrección se registran en `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6568.log`; el log externo de cierre corresponde al ZIP aplicado sobre una base 6567 limpia. Se ejecutan pruebas focales, negativos de seguridad/atomicidad, guardia de canonicalidad, verificador incremental, comprobación histórica y compilación. No se ejecuta la suite integral diferida ni se extrapola un PASS local a aceptación TESTNET.

Quedan pendientes la aplicación/validación del operador, despliegue del binario y migración por el procedimiento operativo existente, ejecución revisada de la conciliación histórica, comprobación de saldos y recuperación del resultado desde Wallet. Se mantiene el PASS on-chain recibido. No se ha ejecutado ningún nuevo reclamo, retransmitido el existente ni consumido el segundo SCTEST1 durante este trabajo.

# SCAVIUM Faucet Impl26 — Auditoría de conciliación 6566

**Base:** 6565 aplicado. **Riesgo corregido:** Wallet no puede distinguir un POST cuya respuesta se perdió de un crédito durable, y un balance agregado no identifica el hash exacto. Sin un GET fiable, repetir POST o transferencia es inseguro.

## Decisiones verificadas

1. **Autorización:** `verifyWalletOwnerProof` común, challenge un solo uso; `ReconcileFundingDeposit6566` valida owner contra la campaña dentro de la transacción SQLite. Wrong owner/missing: 404 incluso si el hash existe globalmente.
2. **No falso negativo:** lectura `BEGIN` read-only; `PRAGMA table_info` exige una única PK global TEXT/NOT NULL en `tx_hash`; SELECT global `COLLATE NOCASE LIMIT 2`. No se informa ausencia ante error de esquema, duplicados por caso, fila inconsistente o fallo de consulta/commit.
3. **Sin fuga de terceros:** 409 genérico si hash hallado en otro contexto (campaña, token, propietario, asset o chain), 404 para campaña ajena, 503 para anomalía no resoluble. Ninguna respuesta de error revela otro owner, token, importe ni campaña.
4. **Modelo exacto:** importes uint256 decimales; chain ID string decimal; mismo owner/asset/chain/amount y hash normalizado. La consulta sólo reconoce el ledger, no la certeza on-chain actual.
5. **Sin transacción financiera:** no ejecuta RPC ni escritura del ledger; el único efecto persistente es consumir challenge por la API Wallet existente. POST original y sus locks/unique/recibo Besu permanecen intactos.
6. **Rotación de distribuidor:** un crédito histórico permanece atribuido a su campaña aunque el distribuidor actual cambie. Una transferencia histórica no acreditada, sin embargo, continúa sujeta a la política del POST vigente.
7. **Logging:** request ID saneado, clase acotada, duración; sin errores crudos, dirección, hash, challenge, firma, query, cuerpos, URL ni secretos. Código 503 no se convierte en not_credited.
8. **Test independiente:** test SQL y HTTP reales, caso 201 snapshot pendiente, permisos, errores de red no aplicables al GET, store cerrado y esquema degradado, global case duplicate, concurrencia, regresiones 6562/6564/6565. Nunca se mueve dinero real.

## Límites conocidos y no modificados

- `not_credited` es **temporal**, no reserva contra un escritor futuro; el POST es la autoridad atómica.
- Si `VerifyWalletProof` consume el challenge y el datastore falla luego, el cliente debe crear un challenge nuevo; no reusar el anterior.
- El nuevo endpoint requiere Store compatible con la capacidad 6566. Un adaptador alternativo que carezca de ella devuelve 503, no ausencia.
- La línea TESTNET 6565 sigue sin esta ruta hasta recibir autorización explícita para desplegar 6566.
- La respuesta `credited` demuestra **atribución durable de un registro**, no garantiza balance distribuible; consultar el snapshot de financiación para solvencia y gas.

# AUDITORÍA — Implementación 26 PhaseX Corte6488.24 (2026-12-05)

**Base efectiva:** ZIP completo aplicado del operador `scavium-netgen-phaseX.impl26.iter6429-6488.23.1.implementado.zip`. El operador logró PASS integral de su matriz focal 6488.23.1 al tercer intento; primeros dos intentos excedieron timeout (90/120s, uno bloqueado en fsync SQLite). No atribuirlos a bug productivo sin evidencia adicional.

## Nueva aceptación operativa externa incorporada (PX5.4)

La prueba REAL de reinicio systemd en testnet sí terminó PASS: estado previo `active`, 0 pendientes, 11 confirmados, 10 failed y 2 paused; copia `.backup` de SQLite `pre-restart-20261205T231824Z.db` con `integrity_check=ok`, nonce sender pending 0x905; restart completo con PID 613777 y NRestarts=0; revalidación post SQLite+RPC `status=PASS`, claim/tx confirmed, hash `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223, 6487 confirmaciones, cuarentenas 2, 0 unresolved signed, nonce pending 0x905. Sin errores recientes observados. Subhito de reinicio operativo PX5.4 se considera SUPERADO; no extrapolar a failover RPC independiente ni otros escenarios.

## Incidente PX5.2 y ciclos reales

1. Inspección de ZIP, PROMPT/HANDOFF/PROXIMA_TAREA/AUDITORIA .23.1, `faucet.claimResponse`, `Store.GetClaim`, `PersistentReadService.GetClaim`, handler GET y verificador público. Evidencia: verificador read-only con `--base-url` falla `public tx hash mismatch` pese a pago real confirmado en SQLite/RPC. Causa localizada: lectura base de `requests` omite `transactions`, mientras `claimResponse` depende de `claim.Transaction.Hash`.
2. Implementación productiva: `sqlite.Store.GetClaimWithPublicPayment` de SOLO LECTURA, `SELECT` único de requests/transaction con snapshot coherente. Cuenta todas las transacciones por request y exige exactamente una para estados sent/confirmed, `typeof(hash/status)='text'`, hash 0x32 bytes válido, no nulo, canonical lower-case, status congruente. Si datos contradictorios/múltiples/malformados, error cerrado: no se expone hash. Estados queued/sending/paused/failed no reciben hash. `Store.GetClaim` interno NO se modifica.
3. Integración de la capacidad opcional `publicPaymentClaimReader6488_24` en `PersistentReadService.GetClaim`; otros adaptadores, memoria y pruebas anteriores retienen contrato sin cambios. Handler HTTP usa la respuesta existente `tx_hash,omitempty` sin alterar API ni rutas. Regresiones nuevas SQLite para sent/confirmed/queued, falta/duplicación/malformed/zero/blob/wrong status, cancelación, not found y reapertura de DB; test HTTP real con SQLite y retorno 200/hash para sent y confirmed, hash ausente queued, error 500 para corrupción.
4. QA: el primer set de nuevas pruebas corrió PASS; segunda iteración extendió reapertura, verificó wiring real de app y repitió pruebas focales dos veces cada uno PASS. `go vet` app/httpapi/faucet/sqlite PASS, `go build ./cmd/scavium-faucet` PASS. Sin suites integrales/race, sin pagos, sin VMs ni pruebas RPC remotas. Script focal reproducible `scripts/check-impl26-px52-public-payment-6488.24.sh`.

## Seguridad, límites y cierre

No se cambian sender, nonce, gas, worker, watcher, fences, journal firmado, quarantine, políticas de rate/captcha/wallet, transiciones de estados, RPC productivo, migraciones SQLite ni go.mod/go.sum. Un estado confirmado sin evidencia única suficiente da 500, no un tx hash inventado. La prueba HTTP sintética NO sustituye aceptación en VPS: desplegar con respaldo Phase30 y revalidar el mismo pago SIN generar otro.

**PX5.2**: subhito API pública implementado, pendiente aceptación real con `--base-url`. **PX5.4**: subhito restart REAL superado, failover abierto. **PX6.1**: canonicalidad real y reorg simulado PASS, falta segundo RPC/finality reales. Global **82% histórico / 18% pendiente**, sin nuevo cálculo X.5. Política: cerrar hitos funcionales antes que endurecimientos marginales.

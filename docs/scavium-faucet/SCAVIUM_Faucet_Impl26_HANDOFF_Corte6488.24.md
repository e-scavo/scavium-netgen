# HANDOFF — Impl26 PhaseX Corte6488.24 (2026-12-05)

**Corte base aplicado del operador:** 6488.23.1 completo. **Delta preparado:** 6488.24 sobre .23.1; no asumido aplicado. No hay motivo para solicitar nuevo ZIP hasta aplicar/validar si solo se continúa este corte; luego pedir ZIP acumulativo del operador para implementación adicional.

## Funcionalidad ya probada en TESTNET

1 SCAV realmente emitido y confirmado: claim `claim_e982cdf56e6c1377e70b66174e33d115`; tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`; bloque 8980223; recibo status 1. SQLite `requests` y `transactions` `confirmed`. Dos cuarentenas administrativas previas `claim_2d8e9d6bf2ab8e82844cd85625349dff` y `claim_69294b98a7c5be57ddd06eae23e2011f` permanecen `paused`. No nuevos fondos, no replay, no modificación manual de SQLite.

Aceptación operativa PX5.4 tras reinicio REAL systemd (operador): antes: 0 pending, 11 confirmed, 10 failed, 2 paused; verifier read-only SQLite+RPC PASS; backup `/root/scavium-faucet-acceptance/pre-restart-20261205T231824Z.db` integrity ok; servicio se detuvo y arrancó limpiamente con PID 613777, NRestarts=0; post-verifier PASS con 6487 confirmaciones y hash/bloque/cuarentenas intactos, nonce emisor pending `0x905` antes y después; sin errores relevantes recientes. Subhito de reinicio operativo **PASS**, failover más amplio **NO cerrado**. El verificador imprime genéricamente 'no replay/restart exercised' porque no observa systemd; la evidencia externa del operador sí demuestra el restart.

La última versión desplegada de código productivo en VPS es 6488.20. No desplegar .24 antes de compilar/verificar en DEV y planificar el migrador Phase30 con respaldo.

## Correctivo PX5.2 6488.24

Verificador con API pública `--base-url https://faucet.testnet.scavium.network` falló `public tx hash mismatch`: endpoint GET no devolvía hash aunque SQLite + RPC PASS. Causa: `faucet.claimResponse` lee `claim.Transaction.Hash` pero el store básico `GetClaim` solo consultaba `requests` sin transacción. Corrección aislada: `sqlite.Store.GetClaimWithPublicPayment` utiliza UN SOLO SELECT con `LEFT JOIN` + COUNT consistente, rehúsa filas múltiples, hash no hexadecimal/no canónico y desajustes de status; `faucet.PersistentReadService.GetClaim` selecciona la capacidad opcional para la lectura HTTP, sin alterar `Store.GetClaim` usado por worker/recovery. El handler no cambia. Sin TX para estados que no son sent/confirmed. Errores de evidencia dan HTTP 500, nunca hash arbitrario. No cambia firmas, RPC, journal, DDL, watcher, fenced transitions, nonces, logic de envío o configuración.

QA focal nueva: runner .24 PASS dos veces por conjunto, pruebas SQLite/HTTP incluyendo reapertura y corrupción, compatibilidad memory/persist, go vet focal PASS, go build binario PASS. Suites integrales/race diferidas. Ninguna prueba con fondos reales ni VPS ejecutada en este corte.

**Próxima tarea:** operador aplica 6488.24 en DEV sobre .23.1, ejecuta runner focal y `make clean && make build`. Luego despliegue Phase30 con backup automático y sin nuevas transferencias; repetir verificador read-only SQLite/RPC/API CON `--base-url` y `--allow-http-rpc` solo cuando RPC privado sea de confianza; exigir mismo claim/tx/bloque y 2 quarantines, NRestarts=0. Si falla, detener el servicio y conservar evidence, no reenviar. Posteriormente cerrar matrices PX5.2, PX5.4 failover y PX6.1 RPC independiente/finality.

**Progreso global:** 82% histórico, 18% pendiente; hitos generales no cerrados por esta prueba aislada. Mantener auditoría estática append-only y ZIP incremental acumulativo. Protocolo completo en PROMPT_MAESTRO.

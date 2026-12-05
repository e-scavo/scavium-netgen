# HANDOFF — Impl26 PhaseX Corte6488.22 — 2026-12-05

## Fuente y estado

- Última **base realmente aplicada en DEV** confirmada: archivo `scavium-netgen-phaseX.impl26.iter6429-6488.20.implementado.zip`; 16 ejecutables compilaron. En VPS testing 6488.20 logró el primer flujo completo nominal SCAV real.
- **6488.21 no fue confirmado como aplicado**. El nuevo ZIP `scavium-netgen-phaseX.impl26.iter6488.22.zip` incluye .21+.22 como delta acumulativo SOBRE .20: aplicar este solo ZIP en DEV si el operador no aplicó .21. Si ya aplicó .21, superponer .22 también mantiene los cambios; consultar diff/manifiesto antes.
- Testnet: `https://faucet.testnet.scavium.network`, chain 1987374788; systemd `scavium-faucet.service`; SQLite `/var/lib/scavium-faucet/scavium-faucet.db`; env `/etc/scavium-faucet/scavium-faucet.env`; bin `/opt/scavium-faucet/bin/scavium-faucet`. Nunca pedir claves privadas ni URLs RPC confidenciales.
- Reclamo **confirmed**: `claim_e982cdf56e6c1377e70b66174e33d115`, tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, receptor `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB`, remitente `0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4`, 1 SCAV, bloque 8980223, hash de bloque publicado `0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f`.
- Dos cuarentenas **paused** persistentes: `claim_2d8e9d6bf2ab8e82844cd85625349dff` receptor `0xDd8889b868eDb8f11559f408AeCF923fbf78429A`; `claim_69294b98a7c5be57ddd06eae23e2011f` receptor `0x17B7f716Ad269fA2aeCBBe0ED3fB858f892A0639`. No reenviar, no borrar registros ni ampliar autorización previa.
- VPS comprobada activa NRestarts=0 el 2026-12-05 21:33 UTC; no asumir que continúe idéntica más tarde.

## Qué se entregó y probó

- `.21` incluido: `scripts/verify-scavium-faucet-confirmed-e2e.py`, tests y documentos; read-only RPC/SQLite/API.
- `.22`: nuevo `cmd/scavium-faucet/internal/app/live_restart_acceptance_6488_22_test.go` (migrated SQLite, 2 operator quarantines + 1 confirmed payout, tres ciclos de cierre/reapertura, arranques habilitados/deshabilitados, preflight y loop `worker.Run` sin broadcast (sender que haría panic), no requeue ni desbloqueo; una nueva reserva desconocida detiene las rutas sin corrupción). Fixtures sintéticos, RPC simulado, sin dinero real.
- Python `.21` fortalecido en `.22` para ligar opcionalmente las dos cuarentenas al **ID y dirección exactos**; valida decisión, cadena, hashes de evidencia; tres nuevas pruebas negativas. Script `scripts/check-impl26-px54-restart-6488.22.sh` reproduce Go focal `-count=2` y Python 14 tests.
- Ejecutado localmente: script completo PASS; `go vet` app/worker/chain/sqlite/maintenance PASS; `py_compile` PASS. No se ejecutó `go test ./...`, carrera general, SQLite integral o trabajo en VPS. No se declaró aceptación post-reinicio real.
- Código de producción Go, migraciones SQL, deps, signing y binarios NO modificados. No redeploy del Faucet por .22.

## Regla de continuación

Prioridad: documentar aceptación read-only real con cuarentenas exactas, después completar PX5.4 recuperación/failover/no replay post reinicio y PX6.1 finality/reorg sin generar pagos; luego restantes matrices de PX5.2 y otros hitos. Mantener el objetivo cierre de hitos vs hardening no bloqueante. Actualizar auditoría estática en **cada** corte. No recalcular porcentajes sin matriz y denominadores; global histórico 82%, restante 18%.

Consultar `SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6488.22.md` y `SCAVIUM_Faucet_Impl26_ACCEPTANCE_RESTART_Corte6488.22.md` para los pasos concretos.

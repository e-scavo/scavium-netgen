# HANDOFF — Impl26 PhaseX Corte6488.21 — 2026-12-05

## Estado operativo y cadena de procedencia

- **Base fuente realmente aplicada por operador:** `scavium-netgen-phaseX.impl26.iter6429-6488.20.implementado.zip`; compiló 16 binarios con `make clean && make build` PASS. Este delta **6488.21 aún NO aplicado**.
- Faucet: `https://faucet.testnet.scavium.network`; chain ID `1987374788`; VPS `faucet.testnet.scavium.network`; `scavium-faucet.service`; SQLite `/var/lib/scavium-faucet/scavium-faucet.db`; env `/etc/scavium-faucet/scavium-faucet.env`; bin `/opt/scavium-faucet/bin/scavium-faucet`.
- **Pago E2E real terminado:** claim `claim_e982cdf56e6c1377e70b66174e33d115`; recipient `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB`; sender `0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4`; 1 SCAV native (`1000000000000000000` wei); tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`; bloque `8980223`, bloque hash publicado `0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f`.
- Operador confirmó en SQLITE `requests.status=confirmed`, `transactions.status=confirmed`, `transactions.block_number=8980223`; `updated_at=2026-12-05T21:32:59.489556241Z`; watcher `INFO ... transaction confirmed` 21:33:00 UTC; systemd `active`, PID `612140`, `NRestarts=0` en ese muestreo. No afirmar estado actual futuro sin consultar.
- Las dos cuarentenas administrativas previas siguen presentes (`paused`; tabla `operator_sending_quarantine_6488_16` count=2): claims `claim_2d8e9d6bf2ab8e82844cd85625349dff` y `claim_69294b98a7c5be57ddd06eae23e2011f`. **No reenviar, no borrar, no relajar**.

## Qué se cerró y qué no

- **Cerrado con evidencia:** recorrido nominal de una transferencia real por web + CAPTCHA + HTTP202 + worker + RPC EVM + watcher + persistencia atómica `confirmed`; transacción única observada en esa ruta. Barrera original `sent -> confirmed` de SQLite superada en 6488.20.
- **No declarar cerrados todos los hitos:** PX5.2 todavía depende de cierre formal de matriz pública/web; PX5.4 depende de recuperación sin doble pago después de reinicios, convivencia con cuarentenas y otros casos; PX6.1 requiere finality/reorg; PX1/X.5/PX5.1/PX5.3/PX5.5 y transversales restantes según roadmap/auditoría, sin inventar %.
- Progreso global **82% histórico**, faltante 18%; no recalculado. X.5 sin porcentaje nuevo verificado.

## Qué entrega este delta 6488.21

- `scripts/verify-scavium-faucet-confirmed-e2e.py`: **sólo lectura** de SQLite y RPC para el pago ya confirmado, comprobación opcional del API público; emite JSON PASS/FAIL, no transmite txs ni muta estados.
- `scripts/test-verify-scavium-faucet-confirmed-e2e.py`: tests aislados de estados contradictorios, reorg visible, hash falso, monto, chain ID, profundidad, journal sin resolver y cuarentenas. Dos pasadas PASS, 11 tests por pasada, incluido servidor RPC local. No se han ejecutado llamadas RPC reales ni probado en VPS aún.
- Auditoría estática append-only **actualizada para 6488.20 real y 6488.21**: reparada omisión anterior.
- Este delta no modifica Go, SQL migrations, Makefile, workers ni el binario desplegado; **no hace falta reiniciar/redeploy solo por 6488.21**.

## Próxima intervención (no perder al cambiar de chat)

1. Conservar aceptación 6488.20 como evidencia; no generar más pagos para diagnosticar fallos resueltos.
2. Verificar evidencia de sólo lectura (SQLite+RPC+API), con transacción existente, usando la herramienta 6488.21 si está aplicada; consultar service uptime y reinicios y conservar registro, sin tocar DB.
3. Priorizar código y pruebas focales de **recuperación idempotente post-reinicio con claim ya confirmado y cuarentenas coexistiendo**, y evidencia de no-rebroadcast; completar brechas funcionales antes de endurecer casos periféricos.
4. Planificar PX6.1 finality/reorg con pruebas de simulación y testnet controlada, sin provocar pagos ni reorg reales improvisados.
5. Mantener handoff/maestro/próxima/static audit al día en cada nuevo ZIP. El operador hará suites integrales/race cuando corresponda.

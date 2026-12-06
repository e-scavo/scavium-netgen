# HANDOFF — SCAVIUM Faucet — Implementación 26 / PhaseX — Corte 6524

**Fecha**: 2026-12-06. **DEV aplicado**: 6518. **TESTNET aplicado**: 6518. **Diferencial local 6519–6524**: implementado, probado focalmente y **NO APLICADO**. **Próxima iteración**: 6525. **No perder**: 6519–6520 está incluido y debe conservarse al reaplicar sobre el ZIP completo 6518.

## Evidencia operativa de la base, sin nuevas operaciones remotas

- TESTNET: migración Phase30 del 6-dic-2026 con backup `/var/backups/scavium-faucet/scavium-faucet-backup-20261206T183242Z-phase30-pre.tar.gz` verificado por operador; hashes de binario/JS, HTTPS y smoke PASS. La última evidencia histórica indica `scavium-faucet.service` active, PID 625597, NRestarts=0; **no** se volvió a sondear el servicio desde este chat.
- Reclamo histórico pagado: `claim_e982cdf56e6c1377e70b66174e33d115`, TX `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223, hash `0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f`, chain 1987374788, status EVM 1, 1 SCAV. En la observación 6518: 41109 confirmaciones, head 9021331. SQLite: 11 confirmed / 10 failed / 2 paused / 2 cuarentenas / 0 unresolved signed. Ni pagos ni consultas remotas nuevas en 6519–6524.
- Seguridad PX5.1: HSTS, firewall, loopback, XFF y autenticación admin PASS según operador. operator y viewer NO configurados en TESTNET 6518. No cerrar separación de roles por pruebas locales.

## Cambios acumulados, todos locales

1. **6519**: GET `/api/v1/admin/whoami`, rol autenticado no secreto; `Cache-Control: no-store`; matrices allowlist y pruebas de autorización.
2. **6520**: script `accept-impl26-px51-roles-readonly-6520.py`, GET solo loopback contra proceso `systemd` real; PASS con 3 roles, PARTIAL si falta optional, FAIL si contradicción; no POST ni secreto impreso.
3. **6521**: página pública «Check Existing Claim» y búsqueda por ID del reclamo ya pagado; sin wallet, CAPTCHA, POST o idempotency key.
4. **6522**: histórico con acción «Check this claim» y defensa de respuestas tardías/ID malformado.
5. **6523**: observador QBFT `accept-impl26-px61-qbft-6500.py` añade recibo EVM `eth_getTransactionReceipt` en ambos RPC y exige concordancia del TX/bloque/status histórico.
6. **6524**: pruebas JavaScript, Python y Go HTTP embed; runner `check-impl26-functional-6521-6524.sh`.

## Validación efectivamente realizada

- `bash scripts/check-impl26-functional-6521-6524.sh`: **PASS dos pasadas**.
- `bash scripts/check-impl26-functional-6519-6520.sh`: **PASS dos pasadas**.
- `GOPROXY=off GOSUMDB=off go build -o ... ./cmd/scavium-faucet`: **PASS**; Go v1.23.2 en entorno de validación local, usando `go.mod` del ZIP.
- Runner histórico 6516–6518: pasó las primeras regresiones JS y excedió timeout local durante pruebas de migración; se interrumpió sin repetir. **No es una suite con PASS global en esta intervención.**
- No se ejecutó suite integral, race, navegador físico, operación VPS, SQLite productiva, migrador ni RPC público real.

## Hitos y próximos pasos concretos

- **PX1**: ensayo real de upgrade/restore sobre **SQLite legada consistente offline**; no hay ese DB histórico en el ZIP.
- **PX5.1**: decisión de alcance admin-only o credenciales independientes operador/visor; si se eligen roles separados, activar y aceptar identidad en TESTNET con binario 6519+ y verificador 6520. Ningún POST mutador en VPS como prueba.
- **PX5.2**: pendiente aceptación de navegador real Wallet/CAPTCHA/manual y lectura del pago histórico a través de nuevo botón; no es necesario solicitar otro pago para probar lectura. Requiere desplegar 6524; no hay aceptación TESTNET posterior a 6518.
- **PX5.3**: dos custodios/hardware independientes reales pendientes.
- **PX5.4**: failover controlado y prueba de no rebroadcast pendientes; reinicio real systemd ya PASS.
- **PX5.5**: integrales/race diferidas por acuerdo.
- **PX6.1**: segundo RPC de operador distinto y evidencia de finality QBFT; la prueba en dos servidores locales no basta. Ejecutar el script solo desde red autorizada y por operador responsable.

**Progreso global histórico**: 82% completo, 18% restante; X.5 sin nueva cifra ponderada. **Hitos generales nuevos cerrados: 0.** No inventar porcentaje basándose en número de archivos ni considerar PASS local como aceptación operacional.

**Decisión de aplicación**: incremental acumulativo diferencial 6519–6524 **sobre 6518**, sin necesidad de aplicar cada iteración. Se puede seguir acumulando desde 6525; si se desea cerrar PX5.2/PX5.1 operativamente, **aplicar en DEV de una vez**, ejecutar focales+build y, con aprobación, Phase30 TESTNET con backup y rollback. Ningún deploy implícito desde esta entrega.

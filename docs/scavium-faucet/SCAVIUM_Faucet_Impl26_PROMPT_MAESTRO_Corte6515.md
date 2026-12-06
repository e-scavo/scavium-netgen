# PROMPT MAESTRO - SCAVIUM Faucet Impl26, corte6515

## Continuidad obligatoria

- **Base aplicada DEV: 6500** (operador confirmo compilacion de 16 ejecutables y runner 6496-6500 PASS). **Generado no aplicado: acumulativo 6501-6515**. El delta se aplica directamente sobre 6500; no entregar un delta solo 6513-6515 hasta que el operador confirme aplicar 6512.
- Ultima version reportada en VPS TESTNET: **6488.24**. Pago real historico ya aceptado: claim `claim_e982cdf56e6c1377e70b66174e33d115`, hash `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque `8980223`, importe `1000000000000000000` wei, 2 cuarentenas, 0 intentos firmados pendientes. **No se desplego ningun codigo durante 6513-6515**.
- Continuar con numeracion principal **6516+**; subiteraciones .N solo correctivos del mismo corte.
- Realizar multiples iteraciones internas reales (codigo, revision, tests focales, correcciones) antes de un ZIP nuevo. Priorizar cierres funcionales verificables de hitos generales, no multiplicar endurecimientos marginales. Si un hito depende de infraestructura/operadores, continuar los independientes.
- No ejecutar suites integrales/race durante desarrollo (el operador las ejecuta localmente). No realizar pagos reales, no modificar SQLite productiva ni acceder a VPS sin fase operativa aprobada.
- Auditar append-only y entregar siempre `PROMPT_MAESTRO`, `HANDOFF`, `PROXIMA_TAREA`, matriz de cierre, registro de pruebas, manifest SHA256, integridad y ZIP diferencial **acumulativo** desde ultima base aplicada confirmada.
- Dar estado por hito y porcentaje global historico **82% / 18%**, sin inventar X.5 ni aumentos no respaldados por cierre auditado.

## Cambios nuevos 6513-6515

- **6513 PX5.2**: gate opcional pero estricto Phase30 de pago **ya confirmado**, con expectativas independientes del operador. Compara chain ID, reclamo, destinatario, importe, hash y visibilidad del historial via GET publicos de solo lectura (HTTPS). Si falla tras activacion, dispara rollback del binario. No valida SQLite/RPC/finalidad ni ejerce Wallet/CAPTCHA/nuevo pago.
- **6514 PX5.1**: con `SMOKE_ADMIN_CHECKS=yes` (valor predeterminado), la ausencia del token admin ya no permite un smoke omitido y un despliegue aceptado: falla y activa rollback. `SMOKE_ADMIN_CHECKS=no` solo por decision operativa explicita, con WARNING.
- **6515 PX5.1**: smoke administrativo anonimo verifica HTTP 401 de **dos** rutas, `/api/v1/admin/runtime` y `/api/v1/admin/wallet`; discrepancia/timeout/redirect rechaza aceptacion y revierte binario. Desde el VPS no demuestra por si solo independencia de red externa ni el firewall.
- Nuevas dependencias de gate: Python 3 en VPS (solo cuando el gate historico se habilita) y script `scripts/impl26/verify-phase30-public-payment-6513.py` presente en DEV.

## Decisiones

El control de pago historico **no se activa por defecto** para no vincular otro despliegue a un claim antiguo: exige que el operador pase simultaneamente cinco `SMOKE_EXPECTED_*`. No habilitarlo parcialmente. Para la aceptacion PX5.2 en TESTNET, utilizar las expectativas del HANDOFF, revisar `--plan`, luego aplicar en DEV, tests focales/build y despliegue Phase30 separado con backup/rollback. No declarar hito general cerrado por simulaciones.

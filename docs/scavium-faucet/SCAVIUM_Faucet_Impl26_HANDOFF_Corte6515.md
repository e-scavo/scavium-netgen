# HANDOFF - SCAVIUM Faucet Impl26 / PhaseX - corte6515

**Fecha**: 2026-12-06. **DEV aplicado por operador**: corte6500. **Delta preparado SIN aplicar**: 6501-6515 sobre 6500. **TESTNET**: ultimo codigo productivo confirmado 6488.24. No hubo operaciones sobre VPS, SQLite productiva o transferencia de fondos en este corte.

## Avances reales

1. **6513 - PX5.2, migracion Phase30 y modulo HTTP:** `scripts/impl26/verify-phase30-public-payment-6513.py` es un verificador exclusivamente GET HTTPS, sin redirecciones, con limite 1 MiB y busqueda de hasta 20 paginas de historial. Contrasta `chain_id` de `/api/v1/config`, estado+ID+destinatario+importe+hash en `/api/v1/claim/:id` y `/api/v1/address/:address/history`. El migrador permite cinco expectativas explicitas `SMOKE_EXPECTED_CLAIM_ID`, `SMOKE_EXPECTED_TX_HASH`, `SMOKE_EXPECTED_RECIPIENT`, `SMOKE_EXPECTED_AMOUNT_WEI`, `SMOKE_EXPECTED_CHAIN_ID`. Si cualquiera esta presente, todas son obligatorias con formato canonico; copia el verificador a staging y lo ejecuta tras smoke basico. Inconsistencia => EXIT no-cero, restauracion del binario via rollback existente. Sin expectativas: comportamiento anterior + mensaje de que falta aceptacion historica.
2. **6514 - PX5.1, autenticacion:** `SMOKE_ADMIN_CHECKS=yes` ya no acepta despliegue sin token admin disponible en `REMOTE_ENV_FILE`. El fallo entra en rollback. `SMOKE_ADMIN_CHECKS=no` conserva la salida voluntaria pero se registra WARNING; no es aceptacion de roles.
3. **6515 - PX5.1, frontera anonima:** smoke tanto de `/api/v1/admin/runtime` como de `/api/v1/admin/wallet` exige HTTP 401 exacto por HTTPS; los errores o exposicion => rollback. El control desde el propio VPS no sustituye la sonda de red externa independiente.

**QA focal reproducida:** suites de verificador, migrador remoto real con filesystem/servicio/curl simulados y sonda PX5.1: 38 pruebas PASS en cada una de dos rondas; se agrego una prueba de `--plan` para gating explicito tambien PASS. Regresion PX1: 8 pruebas PASS ×2. Runner historico 6505-6509 PASS ×2 (incluye Node/Wallet/CAPTCHA y 23 pruebas Python por ronda). `bash -n`, `py_compile` PASS. No Go productivo, DDL, watcher, journal, signer, nonce, build completo ni test integral/race ejecutados en 6513-6515. Ninguna aceptacion remota nueva.

## Aceptacion operativa pendiente (no ejecutar sin plan)

Al preparar despliegue de TESTNET tras aplicar 6501-6515 en DEV y compilar 16 binarios:

```bash
export SMOKE_EXPECTED_CLAIM_ID=claim_e982cdf56e6c1377e70b66174e33d115
export SMOKE_EXPECTED_TX_HASH=0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497
export SMOKE_EXPECTED_RECIPIENT=0xC59cb44013B6671fe4d11A4257053d944Caa5aBB
export SMOKE_EXPECTED_AMOUNT_WEI=1000000000000000000
export SMOKE_EXPECTED_CHAIN_ID=1987374788
# Conservar DEPLOY_HOST/USER, APP_PATH, LOCAL_BINARY, REMOTE_SUDO,
# SMOKE_BASE_URL, APPLY_ENV_CANDIDATE=no y APPLY_NGINX_CANDIDATE=no
# del despliegue controlado anterior; primero ejecutar --plan.
bash scripts/migrate-scavium-faucet-phase30.sh --plan
```

El `--execute` solo se realiza si el operador confirma la etapa, con backup Phase30 y rollback; despues siguen sonda PX5.1 desde **red externa** y verificador read-only SQLite+RPC+API/historia/eligibilidad del pago, sin nuevo reclamo. La comprobacion automatica HTTP del migrador **no** prueba wallets reales, CAPTCHA, roles completos, frontera firewall/XFF ni finalidad de consenso.

## Hitos y estado

PX1 copia SQLite historica real, PX5.1 firewall/roles/XFF externos, PX5.2 aceptacion navegador y TESTNET del acumulativo, PX5.3 custodios/hardware reales, PX5.4 failover vivo, PX5.5 integrales/race diferidas, PX6.1 segundo operador RPC/finalidad QBFT siguen pendientes. **Nuevos hitos generales cerrados: 0. Global: 82% historico / 18% pendiente. PX X.5 sin denominador ponderado auditado.**

**Decision**: puede continuar acumulando sin aplicar de inmediato; **antes de desplegar** aplicar acumulativo en DEV, runner focal, build completo, plan y verificaciones externas.

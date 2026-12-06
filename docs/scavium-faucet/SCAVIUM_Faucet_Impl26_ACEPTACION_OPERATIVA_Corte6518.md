# SCAVIUM Faucet Impl26 - Preparacion de aceptacion operacional PX5.1/PX5.2 (corte 6518)

**Objetivo:** usar el pago historico de 1 SCAV para cerrar evidencias publicas sin una transferencia adicional. Este documento NO autoriza ejecutar despliegues ni escribir SQLite. El operador decide el momento de la activacion despues de comprobar el plan y el backup.

## Referencias verificadas por el operador en TESTNET con 6488.24

- Reclamo `claim_e982cdf56e6c1377e70b66174e33d115`.
- Hash `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`.
- Recipient `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB`.
- Amount `1000000000000000000` wei (1 SCAV nativo); chain ID `1987374788`.
- Bloque de pago `8980223`, recibo status 1; dos cuarentenas conservadas y cero intentos firmados sin resolver. La aceptacion historica tuvo mas de 30 mil confirmaciones en el ultimo control reportado. Estos valores se usan como expectativas independientes, no se extraen del endpoint sometido a prueba.

## A. Aplicar y verificar en DEV (sin tocar VPS)

Sobre la base aplicada **6515.1**, aplicar el ZIP 6516-6518 y ejecutar desde `~/scavium/scavium-netgen`:

```bash
bash scripts/check-impl26-functional-6516-6518.sh
make clean && make build
```

Exigir ambos PASS antes de preparar activacion. Las suites integrales/race continuan diferidas segun acuerdo. Conservar el ZIP acumulativo del operador tras aplicar el corte si se requiere otra iteracion.

## B. Preparar solamente el plan Phase30

Ejecutar en DEV despues de la compilacion. Son parametros de plan basados en la instalacion reportada previamente por el operador: revisar antes de ejecutar.

```bash
export DEPLOY_HOST=faucet.testnet.scavium.network
export DEPLOY_USER=usuario
export APP_PATH=/opt/scavium-faucet
export LOCAL_BINARY=bin/scavium-faucet
export SERVICE_NAME=scavium-faucet
export REMOTE_SUDO=sudo
export SMOKE_BASE_URL=https://faucet.testnet.scavium.network
export CONFIG_CANDIDATES=yes
export APPLY_ENV_CANDIDATE=no
export APPLY_NGINX_CANDIDATE=no
export SMOKE_ADMIN_CHECKS=yes
export SMOKE_ANON_ADMIN_CHECK=yes
export SMOKE_WEB_ASSET_CHECK=yes
export SMOKE_EXPECTED_CLAIM_ID=claim_e982cdf56e6c1377e70b66174e33d115
export SMOKE_EXPECTED_TX_HASH=0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497
export SMOKE_EXPECTED_RECIPIENT=0xC59cb44013B6671fe4d11A4257053d944Caa5aBB
export SMOKE_EXPECTED_AMOUNT_WEI=1000000000000000000
export SMOKE_EXPECTED_CHAIN_ID=1987374788

bash scripts/migrate-scavium-faucet-phase30.sh --plan
```

El plan debe mostrar `Historical payment gate: yes`, `Public web JS gate: yes` y SHA del binario/JS. `--plan` no debe generar cambios remotos. Revisar rutas, credenciales administrativas disponibles, servicio, backup, `--execute` y rollback ANTES de autorizar. No cambiar env/nginx a menos que se haya auditado expresamente el candidato.

## C. Activacion supervisada (solo decision expresa del operador)

Cuando el operador apruebe el plan, el migrador puede ejecutarse mediante:

```bash
MIGRATION_CONFIRM=yes bash scripts/migrate-scavium-faucet-phase30.sh --execute
```

El comando de activacion debe ejecutarse solo desde la misma terminal DEV donde siguen definidas las variables revisadas. Realiza backup SQLite consistente, guarda binario anterior y puede restaurar el ejecutable si falla startup/smoke. **No realiza rollback automatico de SQLite.** El smoke nuevo verifica el JavaScript PUBLICO byte a byte; un proxy con codigo antiguo se considera fallo y exige rollback. No se envian reclamos ni pagos durante estos smokes.

## D. Evidencia posterior de solo lectura y limites

Desde una red realmente externa al VPS, no desde su interfaz loopback, repetir:

```bash
python3 scripts/accept-impl26-px51-public-boundary-6489.py \
  --base-url https://faucet.testnet.scavium.network \
  --expected-chain-id 1987374788

python3 scripts/impl26/verify-phase30-public-payment-6513.py \
  --base-url https://faucet.testnet.scavium.network \
  --claim-id claim_e982cdf56e6c1377e70b66174e33d115 \
  --expected-recipient 0xC59cb44013B6671fe4d11A4257053d944Caa5aBB \
  --expected-tx-hash 0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497 \
  --expected-amount-wei 1000000000000000000 \
  --expected-chain-id 1987374788
```

Repetir ademas el verificador historico read-only SQLite/RPC/API en VPS con el mismo claim/hash/bloque y las dos cuarentenas; comprobar `NRestarts=0`. El verificador no demuestra independencia RPC ni finality QBFT. Un resultado PASS externo del admin anonimo no certifica por si solo todos los filtros firewall/XFF/roles. La aceptacion de Wallet y CAPTCHA **en un navegador real** debe mantenerse como pendiente si no se realiza un flujo aprobado por el operador; para no generar nuevos pagos, NO pulsar un nuevo envio solo para completar la checklist.

Si algun control falla: detener la aceptacion y conservar logs, backup, hash de ejecutable, `systemctl status` y evidencia de redes. No iniciar nuevos reclamos ni reenvios para compensar el error.

**Cierre general:** PX5.1/PX5.2 siguen abiertos hasta completar y registrar criterios externos que faltan. No aumentar el 82% historico solo por aprobar un smoke local.

# PRÓXIMA TAREA — Impl26 PhaseX 6488.24

## Aplicar en desarrollo y aceptar el correctivo de API pública PX5.2

1. Aplicar `scavium-netgen-phaseX.impl26.iter6488.24.zip` SOLO sobre el ZIP del operador con **6488.23.1 aplicada**.
2. Ejecutar `bash scripts/check-impl26-px52-public-payment-6488.24.sh` y `make clean && make build` en DEV. No pedir suite general ni race ahora.
3. Desplegar el binario `bin/scavium-faucet` con `scripts/migrate-scavium-faucet-phase30.sh --execute` usando las variables operativas históricas (`MIGRATION_CONFIRM=yes`, `DEPLOY_HOST=faucet.testnet.scavium.network`, `LOCAL_BINARY=bin/scavium-faucet`, `APPLY_ENV_CANDIDATE=no`, `APPLY_NGINX_CANDIDATE=no`). El migrador debe respaldar SQLite antes de activación. Preflight: 0 claims pendientes, dos quarantines, paid claim confirmado. No generar reclamos ni transferencias.
4. Después del deploy, ejecutar el verificador `scripts/verify-scavium-faucet-confirmed-e2e.py` (copia `/tmp` disponible en VPS) con `FAUCET_ACCEPTANCE_RPC_URL` del env y **`--base-url https://faucet.testnet.scavium.network`**; `--allow-http-rpc` únicamente si RPC local/privado de confianza; confirmar cadena 1987374788, claim `claim_e982cdf56e6c1377e70b66174e33d115`, tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223, importe 1e18, 12 confirmaciones, dos cuarentenas exactas. Verificar `public.public_api=confirmed`, `sqlite` confirmado, RPC y servicio sin reinicios.
5. Si PASS, registrar aceptación de API del pago real en auditoría y avanzar hacia cierre matriz PX5.2, luego PX5.4 failover operativo y PX6.1 RPC independiente + finalidad. Si falla: no reenviar ni modificar SQLite; conservar salida y logs, detener servicio ante errores repetidos, corregir focalmente sobre 6488.24.x.

## Estados protegidos

Pago de tercera wallet REAL en `confirmed` y dos cuarentenas `paused`; no requeue ni quarantine del pago exitoso. PX5.4 reinicio real PASS demostrado 2026-12-05, nonce 0x905 sin cambios; no repetir pago. Global 82% histórico, sin inventar cifras X.5. Protocolo incremental y documentos de continuidad obligatorios en cada ZIP.

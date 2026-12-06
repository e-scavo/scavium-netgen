# Aceptación PX1 y PX5.4 — Corte 6533

## PX1: identidad inmutable en ensayo de migración sobre una COPIA

`scripts/accept-impl26-px1-legacy-upgrade-6491.py` integra desde 6531 un tercer control obligatorio, además de inventario y `sqlite-upgrade-rehearsal --verify-bundle`: `scripts/impl26/verify_px1_row_identity_6530.py`.

Compara **snapshot original, clon migrado y copia restaurada** de un bundle ya producido. Inspecciona fila por fila, con SHA256 interno, valores tipados y sin emitir direcciones/firmas/datos sensibles. Campos inmutables: en `requests` ID/dirección/importe/creación; en `transactions` ID/claim/hash/origen/destino/importe/creación; en `signed_transaction_attempts` claim/hash/BLOB firmado/nonce/remitente/chain/fecha; en `abuse_signals` ID/tipo/dirección/claim/creación. Excluye `status` y `updated_at` cuando una migración pueda legítimamente modificarlos. Rechaza divergencias aunque el número de filas sea idéntico. **No prueba todos los campos funcionales ni la semántica de migraciones.**

Ejemplo DEV usando binario Go ya compilado y **copia consistente real legada** obtenida fuera de producción mediante SQLite `.backup` (no `cp` de una DB abierta en WAL):

```bash
python3 scripts/accept-impl26-px1-legacy-upgrade-6491.py \
  --database /ruta/protegida/COPIA-legada.sqlite \
  --binary bin/sqlite-upgrade-rehearsal \
  --output-dir /ruta/protegida/prueba-PX1-NUEVA \
  --expect-before-migrations 68 --execute
```

El prefijo `68` es **sólo ejemplo**: comprobar primero la cantidad y secuencia reales del origen. No usar `/var/lib/scavium-faucet/scavium-faucet.db` ni archivos `-wal/-shm` copiados manualmente. El directorio de salida **no debe existir** antes. La copia legada nunca se migra; la CLI modifica exclusivamente copias dentro del directorio nuevo. Un PASS no autoriza cutover real.

Para validar de nuevo un bundle existente sin escribir:

```bash
python3 scripts/impl26/verify_px1_row_identity_6530.py \
  --bundle /ruta/protegida/prueba-PX1-NUEVA --expect-before-migrations 68
```

La verificación Python por sí sola **no sustituye** el verificador Go de migraciones e integridad.

## PX5.4: comparación pre/post de copias consistentes

`scripts/impl26/compare_px54_failover_copies_6532.py` compara filas completas (incluyendo status y bytes de firma) en `requests`, `transactions`, `signed_transaction_attempts` y, si existen, `broadcast_inflight` y `reconciliation_fence`. No envía operaciones RPC ni cambios a SQLite, no imprime registros. Usar únicamente con dos **copias SQLite offline independientes tomadas en una ventana quiescente**, nunca contra la DB activa:

```bash
python3 scripts/impl26/compare_px54_failover_copies_6532.py \
  --before /ruta/protegida/failover-before.sqlite \
  --after /ruta/protegida/failover-after.sqlite \
  --expected-claim-id claim_e982cdf56e6c1377e70b66174e33d115
```

`PASS` = igualdad del estado durable rastreado, **no** garantía de no rebroadcast: completar además failover supervisado, recibo remoto y logs de sender/reconciliación; `REVIEW_REQUIRED` indica cambios para analizar, **no** rollback automático. No ejecutar failover real por el mero hecho de recibir este script; coordinar operación y backups.

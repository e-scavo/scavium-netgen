# Aceptación E2E PX5.2/PX5.4 sin volver a pagar — Corte6488.21

La herramienta inspecciona el **reclamo real YA confirmado**. No requiere private key, seed ni token admin; nunca realiza una transacción blockchain ni hace `UPDATE` SQLite. Usarla opcionalmente como evidencia reproducible para un handoff nuevo.

En una VPS donde esté presente el script (por ejemplo, copiarlo de DEV con `scp` a `/tmp/verify-scavium-faucet-confirmed-e2e.py`), desde `root@faucet`:

```bash
# Leer solamente el URL RPC. No imprimirlo en terminal o logs públicos si contiene secretos.
RPC="$(sed -n 's/^SCAVIUM_FAUCET_RPC_URL=//p' /etc/scavium-faucet/scavium-faucet.env | tail -n 1)"
RPC="${RPC#\"}"; RPC="${RPC%\"}"
export FAUCET_ACCEPTANCE_RPC_URL="$RPC"
unset RPC

python3 /tmp/verify-scavium-faucet-confirmed-e2e.py \
  --database /var/lib/scavium-faucet/scavium-faucet.db \
  --claim-id claim_e982cdf56e6c1377e70b66174e33d115 \
  --expected-tx-hash 0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497 \
  --expected-recipient 0xC59cb44013B6671fe4d11A4257053d944Caa5aBB \
  --expected-sender 0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4 \
  --expected-amount-wei 1000000000000000000 \
  --expected-block 8980223 --expected-chain-id 1987374788 \
  --expect-quarantines 2 --min-confirmations 12 \
  --base-url https://faucet.testnet.scavium.network

unset FAUCET_ACCEPTANCE_RPC_URL
```

**Si el RPC confiable configurado es HTTP privado**, añadir explícitamente `--allow-http-rpc` (no altera el requisito HTTPS del API público). Si el RPC contiene credenciales, no publicarlo. El script usa respuestas de lectura: `eth_chainId`, `eth_getTransactionByHash`, `eth_getTransactionReceipt`, dos lecturas de `eth_getBlockByNumber`, y `eth_blockNumber`; además hace `GET /api/v1/config` y `GET /api/v1/claim/{id}` con TLS. El informe JSON no imprime el RPC ni secretos. La comparación de `block.hash` respeta el hash canónico publicado por Besu, no recalcula un hash RLP genérico.

El resultado PASS requiere: estado de claim y transacción `confirmed` en DB y API, exactamente una transacción, hash/importe/emisor/receptor idénticos, ninguna signed attempt pendiente para ese claim, dos cuarentenas previas aún `paused`, chain ID correcta, receipt `status=1`, recibo y bloque canónicos coincidentes y profundidad mínima. Si algo no coincide: **FAIL**, no se reenvía nada ni se cambia SQLite.

**Límites**: no prueba finality mediante RPCs independientes, condiciones de reorg reales, persistencia tras reinicios, no duplicación futura ni estabilidad a largo plazo. Registrar la hora, `systemctl show` y resultado para el hito. No redeplegar el Faucet por agregar esta herramienta.

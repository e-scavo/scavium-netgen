# PX6.1 — Evidencia reproducible de dos RPC — Corte 6528

El comprobador `scripts/accept-impl26-px61-qbft-6500.py` sigue siendo **exclusivamente de lectura** (métodos JSON-RPC `eth_*` y `qbft_getValidatorsByBlockNumber` a través de POST HTTP). No cambia contrato, cadena, Faucet ni DB. No ejecutarlo en TESTNET hasta identificar dos operadores distintos y coordinar quién puede leer cada RPC.

Configurar en el entorno controlado del operador `FAUCET_ACCEPTANCE_RPC_URL` y `FAUCET_ACCEPTANCE_SECONDARY_RPC_URL` por medio que no exponga credenciales en shell history. Por defecto exige HTTPS; `--allow-http-rpc` únicamente en red privada autorizada. No pegar URLs con tokens en tickets, chats ni logs.

Ejemplo de uso con etiquetas **no secretas** de operadores y archivo de evidencia nuevo:

```bash
umask 077
python3 scripts/accept-impl26-px61-qbft-6500.py \
  --primary-operator scavium-team \
  --secondary-operator independent-provider \
  --evidence-file /tmp/scavium-px61-rpc-observation.json
```

El archivo privado JSON incluye identidad histórica del bloque y recibo, validadores en ancla/head, confirmaciones, nombre declarado de operadores, límites y estado. **No contiene URLs RPC.** El archivo no se sobrescribe si existe. La etiqueta de cada operador representa una **declaración humana**, no evidencia verificable de operadores independientes: adjuntar por separado custodia, despliegue o contrato operacional del segundo RPC, y política de finality QBFT con procedencia comprobable. No equiparar confirmaciones, validadores coincidentes o dos hostnames con prueba de finalidad.

**Pendiente para PX6.1:** dos fuentes realmente operadas en dominios administrativos separados, verificación dual en red real, evidencia documentada de independencia y verificación de finality QBFT según política aprobada. Sin esto sólo hay tests sintéticos PASS.

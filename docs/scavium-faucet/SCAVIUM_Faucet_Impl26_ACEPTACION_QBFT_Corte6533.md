# PX6.1 — Transacción nativa histórica dual RPC — Corte 6533

El verificador **sin escrituras EVM** `scripts/accept-impl26-px61-qbft-6500.py` mantiene todos los chequeos previos (chain ID, ancla 8980223, recibo exitoso en ambos RPC, bloque común y validadores). Desde 6533 también consulta `eth_getTransactionByHash` y exige **en ambos RPC** la misma transacción canónica: hash de pago histórico, bloque, remitente de formato válido e idéntico, destinatario `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB` y valor nativo `1000000000000000000` wei (1 SCAV). No consulta APIs de firmas ni invoca RPC de escritura. Si el proveedor no ofrece esa lectura o discrepase el valor, la observación falla de forma explícita.

Mantiene `--primary-operator`, `--secondary-operator` y `--evidence-file` para registrar observación local privada sin URLs con posibles secretos. Las etiquetas son declaraciones del operador, **no demuestran independencia**. Dos hostnames tampoco son prueba. No declarar finalidad QBFT por confirmaciones, receipt status=1 o conjunto de validadores coincidente; se requiere política de finality documentada y evidencia externa.

**Aún no ejecutado en TESTNET desde este corte:** falta identificar segundo RPC de una administración independiente, autorizar la consulta y guardar evidencia de operadores/finality; ningún nuevo pago ni cambio de Faucet productivo necesario.

# SCAVIUM Faucet — Aceptación PX6.1 / PX1 — Corte 6545

## PX6.1: usar los DOS RPC YA CONFIGURADOS en TESTNET

El operador confirmó el **6 de diciembre de 2026** que hay dos RPC operativos y configurados. Estos son endpoints RPC, **no** dos servidores Faucet. La segunda VPS Faucet solo afecta al failover distribuido PX5.4 y estará disponible posteriormente. Por tanto **PX6.1 no queda bloqueado por disponibilidad del segundo endpoint RPC**. La observación real y la independencia de custodia permanecen por demostrar, por separado.

**6542–6543 y 6545:** el puente `scripts/impl26/accept_px61_configured_rpc_6542.py` toma las URLs directamente del `EnvironmentFile` productivo (`SCAVIUM_FAUCET_RPC_URL` y primer elemento elegido de `SCAVIUM_FAUCET_RPC_SECONDARY_URLS`). Las mantiene privadas, no lee archivos del repositorio con secretos ni imprime URLs. Requiere root, entorno 0600 y directorio controlado. `--plan` solo inspecciona el fichero, sin llamadas de red. `--execute` usa las consultas JSON-RPC `eth_*` y `qbft_*` de la allowlist del verificador histórico, no tiene `eth_sendRawTransaction`, no modifica SQLite, no cambia variables ni reinicia servicios. Los RPC usan HTTP POST como transporte para métodos de **lectura**.

### 1. En DEV: validar sin sudo y sin RPC real

```bash
bash scripts/check-impl26-functional-6542-6545.sh
```

### 2. Copiar solamente el puente y el verificador a un directorio protegido en TESTNET

```bash
scp scripts/impl26/accept_px61_configured_rpc_6542.py \
    scripts/accept-impl26-px61-qbft-6500.py \
    usuario@faucet.testnet.scavium.network:/tmp/
ssh -tt usuario@faucet.testnet.scavium.network '
  sudo install -d -o root -g root -m 0700 /root/scavium-px61-tools
  sudo install -o root -g root -m 0700 \
    /tmp/accept_px61_configured_rpc_6542.py \
    /root/scavium-px61-tools/accept_px61_configured_rpc_6542.py
  sudo install -o root -g root -m 0700 \
    /tmp/accept-impl26-px61-qbft-6500.py \
    /root/scavium-px61-tools/accept-impl26-px61-qbft-6500.py
  sudo python3 /root/scavium-px61-tools/accept_px61_configured_rpc_6542.py --plan
'
```

Esperar `status=PASS`, `mode=PLAN_ONLY`, `two_distinct_urls=true` y `secondary_count >=1`. No reporta URL, usuario, host ni secreto. Si devuelve `FAIL`, **no ejecutar**. `private_http_requires_explicit_opt_in=true` significa que alguna URL configurada utiliza HTTP privado y requerirá la opción explícita abajo. Nunca habilitar HTTP para hosts públicos.

### 3. SOLO tras revisar `--plan`: observación de los dos RPC existentes

El directorio `/root/scavium-faucet-acceptance` debe ser root-owned, modo 0700, y el fichero JSON todavía NO debe existir. Esta operación consulta RPC reales pero no envía pagos. Utilizar `--allow-http-rpc` **únicamente** cuando el plan haya indicado HTTP privado y se haya comprobado que esas rutas son de confianza (127/8, RFC1918, red privada Tailscale, loopback/ULA IPv6). Si ambos son HTTPS, omitir la opción.

```bash
ssh -tt usuario@faucet.testnet.scavium.network '
  set -e
  sudo install -d -o root -g root -m 0700 /root/scavium-faucet-acceptance
  proof="/root/scavium-faucet-acceptance/px61-rpc-$(date -u +%Y%m%dT%H%M%SZ).json"
  sudo python3 /root/scavium-px61-tools/accept_px61_configured_rpc_6542.py \
    --execute --confirm OBSERVE_PX61_6542 \
    --allow-http-rpc \
    --min-confirmations 12 \
    --evidence-file "$proof"
'
```

Si ambos endpoints son HTTPS, retirar `--allow-http-rpc`. **No es una recomendación de ejecutar automáticamente**: primero se verifica el plan. Si `--execute` falla, no repetir automáticamente; verificar acceso/estado de los dos RPC y conservar evidencia de error. El resultado `PASS` solo confirma concordancia de genesis, chain ID, ancla del pago, recibo exitoso, transferencia nativa 1 SCAV, bloque común y validadores QBFT, más relectura canónica final. `finality_evidence` sigue siendo `NOT_ESTABLISHED_BY_RPC_OBSERVATION` y `operator_provenance.independence` no queda probado solo por dos URLs. Se requiere constancia externa de operadores realmente distintos y criterio formal de finalidad antes de declarar **PX6.1 general** cerrado.

**No transferir URLs, tokens, secretos, configuración env ni el JSON privado a chat.** La salida JSON estandarizada no contiene credenciales. Para informar resultados, compartir únicamente `status`, `chain_id`, `canonical_recheck`, `historical_receipt`, `historical_native_transfer`, `operator_provenance.independence`, `finality_evidence` y `limitations`.

## PX1: elegibilidad real de una copia legada, sin migrar todavía

`inspect_px1_legacy_source_6544.py` opera solamente en una SQLite **OFFLINE, privada (0600), sin sidecars WAL/SHM**, fuera de la carpeta de la DB productiva. Debe ser una copia histórica consistente, no una copia hecha con `cp` de una DB en funcionamiento. Compara los marcadores `schema_migrations` con el prefijo de archivos `.sql` del repositorio, verifica las tablas base del Faucet, `quick_check`, SHA256 antes/después, y devuelve solo cantidades y hash (sin registros ni direcciones). Ejemplo **sin ruta real**:

```bash
python3 scripts/impl26/inspect_px1_legacy_source_6544.py \
  --database /ruta/protegida/copia-historica.sqlite
```

`CANDIDATE_REQUIRES_PROVENANCE` / exit 0 = candidato técnico que requiere origen y fecha documental; no es ensayo ni cierre. `CURRENT_SCHEMA_NOT_LEGACY` / exit 2 = la copia no es anterior al esquema actual. `FAIL` / exit 1 = no usar. Solo para candidatos genuinos se ejecuta después `accept-impl26-px1-legacy-upgrade-6491.py` con el baseline de migración que informe el inspector y un bundle nuevo.

## Límites restantes

- PX5.1: los tres roles autenticados en TESTNET; falta constancia de custodia segregada de credenciales en bóveda.
- PX5.2: consulta histórica PASS; MetaMask exige dar de alta la red SCAVIUM Testnet, sin nuevo pago.
- PX5.4: reinicio systemd real PASS; 2 cuarentenas históricas investigadas y conservadas por decisión humana, no reabrir ese análisis. Failover distribuido espera **SEGUNDA VPS FAUCET**, no segundo RPC.
- PX5.3 y PX5.5: custodia/hardware y suite integral/race diferidas según lo acordado.
- No ejecutar nuevos pagos, POST administrativos, failover, operaciones SQLite vivas ni reinicio por esta aceptación.

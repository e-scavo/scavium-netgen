# SCAVIUM Faucet — PX6.1: captura y prueba QBFT supervisada unificada (6557)

**Estado conocido:** dual RPC real HTTPS/443 ya aceptado, dos VPS RPC r01/r02 con Chain ID 1987374788 y 11 validadores en bloque histórico 8980223. El bloque y pago histórico ya fueron revisados. No repetir pago, consultas de recibos ni operaciones de servicio. El Faucet TESTNET sigue con binario 6524. La nueva herramienta reúne en una sola ejecución autorizada **solo una captura de cabecera histórica** con `6549` y la posterior prueba **offline ECDSA** de `6550`. No prueba independencia administrativa de los operadores RPC, procedencia de validadores a lo largo de toda la cadena ni finalidad formal sin hipótesis.

### Preparación en DEV (sin tocar TESTNET)

```bash
cd ~/scavium/scavium-netgen
GOPROXY=off GOSUMDB=off go build -o /tmp/scavium-px61-qbftproof-6550 ./scripts/impl26/qbftproof
sha256sum /tmp/scavium-px61-qbftproof-6550
```

Los módulos necesarios son **cinco**: wrapper `accept_px61_qbftproof_6557.py`, capturador `capture_px61_qbft_header_6549.py`, puente `accept_px61_configured_rpc_6542.py`, lector `accept-impl26-px61-qbft-6500.py`, binario `scavium-px61-qbftproof-6550`. Solo después de validar el ZIP nuevo en DEV y planificar el acceso supervisado, llevarlos al host Faucet TESTNET bajo la carpeta privada root-only (`0700`), modo `0700`. Verificar `sha256sum` del binario transferido contra DEV, no copiar `env` ni SQLite. La carpeta de evidencias root-only debe existir de antemano y permanecer en VPS.

```bash
# En VPS, como root, con las cinco herramientas ya instaladas juntas:
python3 /root/scavium-px61-tools/accept_px61_qbftproof_6557.py --plan
```

`--plan` lee la configuración RPC protegida existente (root), verifica selección de los dos RPC, **no accede a la red**, no crea evidencia y no se vincula a la aceptación general.

Solo tras la aprobación operativa explícita de la **nueva lectura histórica de cabeceras**:

```bash
# En VPS, shell root (sudo -i); crear evidencia nueva, nunca reutilizar:
umask 077
PROOF="/root/scavium-faucet-acceptance/px61-qbft-proof-$(date -u +%Y%m%dT%H%M%SZ)-$$.json"
python3 /root/scavium-px61-tools/accept_px61_qbftproof_6557.py \
  --execute --confirm ACCEPT_QBFT_CRYPTO_6557 \
  --verifier-bin /root/scavium-px61-tools/scavium-px61-qbftproof-6550 \
  --evidence-file "$PROOF"
echo "Resultado final: $?"
```

El proceso exige ejecutar como root, ficheros de herramientas con propiedad root en directorio privado, evidencia nueva sin sobrescritura, hash anclado, Chain ID, validadores y quórum. Su stdout **omite por diseño** URLs RPC, identidades de validadores, datos privados y ruta del fichero; devuelve únicamente estado agregado. Si captura/crypto FAIL, la evidencia queda privada en VPS para diagnóstico autorizado, sin reintentar pagos, sin relajar umbrales y sin escribir configuraciones.

**Interpretación:** `PASS` auténtico demuestra firmas ECDSA de al menos el quórum QBFT, sobre el bloque anclado visto en ambos RPC y bajo la hipótesis de membresía verificada localmente. **NO** cierra PX6.1 por sí solo: siguen custodia administrativa de los RPC, validez histórica de la membresía, supuestos/finality de protocolo y decisión formal. No comunicar esos campos como certificados si solo hay resultado criptográfico.

# SCAVIUM Faucet — PX6.1: aceptación criptográfica condicionada, corte 6551 (2026-12-07)

## Estado operativo que NO debe repetirse

- DEV 6548 **aplicado y validado** por operador: 46 PASS (23 × 2), manifiesto 14/14 PASS, resultado 0. Este hecho **corrige** el HANDOFF 6548, redactado antes de su aplicación.
- TESTNET permanece en binario Faucet 6524 y RPC primario/secundario HTTPS/443 en dos VPS **RPC** (`r01` y `r02`). Roles admin/operator/viewer operativos; aceptación dual RPC real PASS con 11 validadores QBFT, altura común 9029356 y transacción histórica 1 SCAV en bloque 8980223. **No repetir pagos, reinicios, migración RPC o revisión de dos cuarentenas aceptadas**.
- PX6.1 continúa **PARCIAL**: la infraestructura RPC separada no acredita administradores/custodios separados. La conformidad del protocolo QBFT requiere un criterio formal de validadores, autenticidad de sellos y supuesto BFT aceptado por operador.

## Nueva cadena de prueba complementaria: 6549 + 6550 (SIN cambios de producción)

1. `capture_px61_qbft_header_6549.py` usa el puente protegido 6542 y el lector QBFT 6500, sobre configuración existente de Faucet. Hace una **nueva inspección limitada** al encabezado del bloque histórico 8980223, sin repetir recibo, pago, búsqueda de claims o pruebas de roles. Utiliza únicamente `eth_chainId`, `eth_getBlockByNumber`, `qbft_getValidatorsByBlockNumber`, y una relectura canónica del mismo bloque. Exige coincidencia del hash anclado `0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f` y almacena dos cabeceras públicas + validator sets **en JSON privado, sin URLs ni credenciales**. Requiere `--plan`, confirmación, directorio root-only 0700, fichero exclusivo 0600.
2. El binario offline Go `qbftproof` (código en `scripts/impl26/qbftproof`) reconstruye el hash de bloque QBFT sin ronda ni sellos y el digest de firmas sin sellos, decodifica RLP, recupera direcciones con ECDSA/secp256k1, exige validadores **distintos**, pertenencia a la lista QBFT embebida y concordante con ambos RPC, y umbral ceil(2N/3) (para 11, mínimo 8). **No realiza RPC.** Rechaza voto/RLP/cabecera malformados, hash anclado incorrecto, duplicados, firmas ajenas al conjunto, quórum insuficiente, modo de selección de validadores por contrato sin prueba de estado, y entrada no privada. Separa resultados autenticados de custodia organizativa.
3. Ambos módulos fueron probados **únicamente con datos sintéticos controlados en DEV**. El corte **NO contiene evidencia de ejecución real**, por lo que NO se declara demostrado el sello histórico ni cerrado PX6.1. Si la captura/verificación real no coincide con Besu o el fork instalado, revisar la implementación y la configuración antes de corregir: **no modificar reglas para forzar PASS**.

### Preparación en DEV, tras aplicar diferencial 6549–6551

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
 set -e
 bash scripts/check-impl26-functional-6549-6551.sh
 python3 scripts/impl26/verify_impl26_delivery_6551.py --check-cut-6551
) 2>&1 | tee /tmp/scavium-impl26-6549-6551-dev.log
echo "Resultado final: ${PIPESTATUS[0]}"
```

La suite es focal: Python 7 + Go 10 + Python integridad 3 por pasada, **20 casos ×2 = 40** pruebas; no ejecutar suite general/race, ni `make build`, ni reiniciar Faucet por este corte. Para compilar solo la utilidad:

```bash
cd ~/scavium/scavium-netgen
GOPROXY=off GOSUMDB=off go build -o /tmp/scavium-px61-qbftproof-6550 ./scripts/impl26/qbftproof
sha256sum /tmp/scavium-px61-qbftproof-6550
```

### Aceptación REAL en VPS Faucet: solo con autorización operativa

Antes de cualquier transferencia a TESTNET, aplicar y validar DEV. **No hay que actualizar el binario `scavium-faucet`**. Los tres scripts Python (6549, puente 6542, lector 6500) deben estar juntos en la VPS, en un directorio propiedad de root. La copia de ficheros es instalación de herramientas auxiliares, **no** un despliegue de servicio. Ejemplo sin copia de secretos:

```bash
cd ~/scavium/scavium-netgen
scp scripts/impl26/capture_px61_qbft_header_6549.py \
    scripts/impl26/accept_px61_configured_rpc_6542.py \
    scripts/accept-impl26-px61-qbft-6500.py \
    /tmp/scavium-px61-qbftproof-6550 \
    usuario@faucet.testnet.scavium.network:/tmp/
ssh -tt usuario@faucet.testnet.scavium.network '
 sudo install -d -o root -g root -m 0700 /root/scavium-px61-tools
 for f in capture_px61_qbft_header_6549.py accept_px61_configured_rpc_6542.py accept-impl26-px61-qbft-6500.py scavium-px61-qbftproof-6550; do
   sudo install -o root -g root -m 0700 "/tmp/$f" "/root/scavium-px61-tools/$f" || exit 1
 done
 sudo python3 /root/scavium-px61-tools/capture_px61_qbft_header_6549.py --plan
'
```

Si `--plan` devuelve PASS, comprobar hash del binario transferido con `sha256sum` contra DEV y **aprobar ventana de lectura**. Ejecutar por shell root (`sudo -i`) para que no falle el redireccionamiento/variable `PROOF`:

```bash
sudo -i
umask 077
PROOF="/root/scavium-faucet-acceptance/px61-qbft-proof-$(date -u +%Y%m%dT%H%M%SZ)-$$.json"
python3 /root/scavium-px61-tools/capture_px61_qbft_header_6549.py \
  --execute --confirm CAPTURE_QBFT_PROOF_6549 --evidence-file "$PROOF" || exit 1
/root/scavium-px61-tools/scavium-px61-qbftproof-6550 --evidence-file "$PROOF"
echo "Resultado final: $?"
```

**IMPORTANTE:** el JSON `PROOF` permanece exclusivamente en la VPS root-only; **NO** enviarlo por chat, adjuntarlo al repositorio, ni incorporar `env`, URL con tokens o SQLite a ZIP. Compartir únicamente salida resumida sin datos sensibles: status PASS/FAIL, cantidad de firmantes distintos, umbral y si la comprobación de hash anclado pasó. Si FAIL, conservar evidencia privada para revisión; no reenviar transacciones ni alterar quórum.

### Interpretación precisa de un posible PASS real

`signature_authentication=ECDSA_SECP256K1_VERIFIED_BOTH_RPC_SNAPSHOTS` indica autenticidad ECDSA del conjunto histórico **según el encabezado anclado**. `qbft_finality=COMMIT_CERTIFICATE_VERIFIED_CONDITIONAL_ON_HISTORICAL_MEMBERSHIP_AND_PROTOCOL`: **no certifica** validez retrospectiva de todas las transiciones de membresía, configuración completa del consenso/fork, independencia administrativa de RPC ni failover de dos instancias Faucet. Se requiere decisión formal/documental sobre esos criterios antes de cerrar PX6.1. La herramienta verifica un solo bloque histórico y no constituye una prueba completa de light-client multibloque.

Referencias de formato/protocolo: [Besu QBFT](https://github.com/besu-eth/besu-docs/blob/main/docs/private-networks/how-to/configure/consensus/qbft.md), [API de validadores QBFT](https://github.com/besu-eth/besu-docs/blob/main/docs/private-networks/reference/api/qbft.md). Verificación contra Besu **real** pendiente.

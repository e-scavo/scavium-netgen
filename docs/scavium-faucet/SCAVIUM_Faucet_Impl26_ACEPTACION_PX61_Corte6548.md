# SCAVIUM Faucet — Aceptación PX6.1 / continuidad operativa — Corte 6548 (2026-12-06)

## Hechos comprobados por operador (NO repetir como pendientes)

- Base DEV confirmada y validada: **6545**, runner `check-impl26-functional-6542-6545.sh` PASS x2 (40 pruebas por pasada; exit 0). ZIP completo aportado: `scavium-netgen-phaseX.impl26.iter6542-6545.implementado(1).zip`.
- TESTNET: binario **6524**, servicio `scavium-faucet` **active / running**, `NRestarts=0`, `/health` y `/ready` PASS; tres roles admin/operator/viewer autenticados en loopback sin mutaciones.
- RPC **r01 y r02**: DOS VPS distintas, así lo confirmó explícitamente el operador; **no** confundir con segunda VPS **Faucet** pendiente para PX5.4. No asumir independencia *administrativa* de custodia por el mero hecho de ser dos VPS.
- r01/r02 TLS 1.3 y certificado público válido por HTTPS **puerto 443**; en el puerto 18545 HTTPS no funciona. `eth_chainId` PASS 1987374788 en ambas URLs HTTPS (6-dic-2026).
- Configuración productiva de Faucet migrada mediante copia y backup a **dos URLs HTTPS por puerto 443** (sin cambiar nginx). Backup `/etc/scavium-faucet/scavium-faucet.env.pre-px61-20261206T230902Z-629786.bak`. Reinicio y HEALTH/READY PASS; roles continúan AUTHENTICATED. Plan sobre env productivo PASS tras el cambio.
- Observación **real** dual RPC (`accept_px61_configured_rpc_6542.py`) PASS, sin pagos ni cambios productivos. Dos cabezas bloque `9029356`, hash común `0xa2f8a6008b73836037c77b84dd87eb925dac6403cef2bbcf175b438f8d2b97e8`, génesis `0xa6ebd622713e5ecad9138f3ba62daa7e5d8349161e6af6265e7c741b7351064e`, 11 validadores coincidentes en ancla/head, relectura canónica PASS, 49134 confirmaciones del bloque histórico. Recibo exitoso en `8980223`, transacción `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, destino histórico y valor 1 SCAV coincidentes en ambos RPC.
- Evidencia privada conservada en VPS: `/root/scavium-faucet-acceptance/px61-dual-https-20261206T230514Z-629786.json`. **No adjuntar evidencia privada ni configuración env a ZIP, chat o repositorio**.
- Subcriterios **ACEPTADOS**: HTTPS válido, cadena correcta, dos VPS RPC, consistencia de validadores/bloques/recibo/transferencia histórica, relectura canónica, configuración activa y continuidad de roles. No repetir estas pruebas sin una razón nueva.
- **AÚN NO DEMOSTRADO**: independencia administrativa/custodia entre operadores; verificación criptográfica de firmas del quórum QBFT, aunque el protocolo QBFT otorga finalidad a un bloque validado bajo sus hipótesis. No declarar hito general PX6.1 cerrado por observar 49134 confirmaciones.

## Herramienta 6546: consolidación offline de evidencia privada existente

Nuevo script: `scripts/impl26/attest_px61_dual_evidence_6546.py`. Verifica un informe JSON ya capturado, cotejando cadena/ancla/transferencia/recibo/consistencia de cabezas/profundidad y conteos de validadores. No realiza RPC ni mutaciones. El parámetro opcional `--operator-confirms-two-vps` registra explícitamente la declaración del operador; **NO acredita custodios distintos**. Salida resumida no incluye URLs, tokens ni contenido privado.

**Tras validar y aplicar incremental 6546–6548 en DEV:** copiar el script a `/root/scavium-px61-tools/` (root-only 0700) y ejecutar en la VPS Faucet como root:

```bash
python3 /root/scavium-px61-tools/attest_px61_dual_evidence_6546.py \
  --evidence-file /root/scavium-faucet-acceptance/px61-dual-https-20261206T230514Z-629786.json \
  --operator-confirms-two-vps
```

Esperar `status=PASS`, `dual_rpc_observation=ACCEPTED_FROM_LOCAL_EVIDENCE`, `rpc_vps_separation=OPERATOR_DECLARED_TWO_VPS`. Es una constatación **offline**, no una repetición de la aceptación RPC. Mantener el JSON original privado e íntegro.

## Herramienta 6547: estructura del quórum QBFT en extraData (NO prueba criptográfica)

Nuevo script `scripts/impl26/inspect_px61_qbft_seals_6547.py` que usa el puente `accept_px61_configured_rpc_6542.py` y el verificador `accept-impl26-px61-qbft-6500.py`, copiados lado a lado en el directorio root-only. Inspecciona RLP de extraData de dos RPC con llamadas JSON-RPC `eth_chainId`, `eth_getBlockByNumber` y `qbft_getValidatorsByBlockNumber`, todas de solo lectura (POST HTTP es únicamente el transporte). Comprueba estructura, sellos únicos por *bytes*, quorum estructural mínimo ceil(2*N/3), coincidente con conteo de validadores, mismo hash entre RPC y relectura canónica. **No recupera signatarios ni verifica ECDSA**; dos firmas distintas pueden ser del mismo actor. No es prueba formal de finalidad.

Instalación segura desde DEV (una vez aplicado el incremental):

```bash
scp scripts/impl26/attest_px61_dual_evidence_6546.py \
    scripts/impl26/inspect_px61_qbft_seals_6547.py \
    usuario@faucet.testnet.scavium.network:/tmp/
ssh -tt usuario@faucet.testnet.scavium.network '
  sudo install -o root -g root -m 0700 /tmp/attest_px61_dual_evidence_6546.py /root/scavium-px61-tools/
  sudo install -o root -g root -m 0700 /tmp/inspect_px61_qbft_seals_6547.py /root/scavium-px61-tools/
  sudo python3 /root/scavium-px61-tools/inspect_px61_qbft_seals_6547.py --plan
'
```

Si el `--plan` devuelve PASS, ejecutar en una ventana de observación aprobada (no requiere reiniciar, no modifica SQLite, no hace transferencias):

```bash
umask 077
PROOF="/root/scavium-faucet-acceptance/px61-seals-$(date -u +%Y%m%dT%H%M%SZ)-$$.json"
python3 /root/scavium-px61-tools/inspect_px61_qbft_seals_6547.py \
  --execute --confirm INSPECT_QBFT_SEALS_6547 \
  --block 8980223 --evidence-file "$PROOF"
echo "Resultado final: $?"
```

Resultado PASS **solo** de presencia estructural de sellos de quórum, no de autenticidad criptográfica ni autonomía administrativa. Si da FAIL: NO relajar la validación para obtener PASS; revisar formato `extraData` de la versión Besu antes de otra acción. No enviar el JSON privado a chat.

**Referencia técnica a consultar por el operador:** documentación Hyperledger Besu QBFT, encabezado `extraData` (vanity de 32 bytes, validadores, voto, ronda, sellos de COMMIT) y propiedad de finalidad para bloques válidamente confirmados. Hay que documentar cómo se verifica autenticidad de sellos y la configuración efectiva del consenso para cerrar el criterio de finalidad fuerte; el nuevo script NO los verifica.

## Integridad de entrega 6548

`python3 scripts/impl26/verify_impl26_delivery_6548.py --check-cut-6548` inspecciona el manifiesto SHA256 del incremento **aplicado en DEV** y comprueba la presencia efectiva de scripts y continuidad; detecta archivos omitidos al descomprimir o generar ZIP completo. No opera sobre TESTNET ni secretos.

## Pendientes independientes

- PX1: falta SQLite legada auténtica, privada, previa al esquema actual; sólo una muestra genuina permite rehearsal 6491 en copia offline.
- PX5.1: confirmar fuera de chat custodia segregada de credenciales de los tres roles.
- PX5.2: MetaMask conectado satisfactoriamente a SCAVIUM Testnet y elegibilidad; no se solicita pago nuevo; historial aceptado.
- PX5.3: custodios/hardware independientes pendientes.
- PX5.4: reinicio systemd PASS; cuarentenas históricas investigadas y conservadas; failover distribuido requiere SEGUNDA VPS Faucet, no un RPC adicional.
- PX5.5: integrales/race diferidas según acuerdo.

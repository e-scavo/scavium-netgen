# SCAVIUM Faucet — PRÓXIMA TAREA, corte 6555

## 1) Aplicar en DEV 6552–6555 una vez sobre ZIP COMPLETO DEV 6551 confirmado PASS

Extraer incremental desde carpeta padre de `scavium-netgen`, preservando rutas de prefijo `scavium-netgen/`.

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
  set -e
  bash scripts/check-impl26-functional-6552-6555.sh
  python3 scripts/impl26/verify_impl26_delivery_6555.py --check-cut-6555
) 2>&1 | tee /tmp/scavium-impl26-6552-6555-dev.log
echo "Resultado final: ${PIPESTATUS[0]}"
```

Esperado: 6 + 12 + 11 + 4 = 33 pruebas por pasada, dos pasadas **66 PASS**, verificador SHA/status PASS, `historical_audit_prefix=PASS`, resultado final 0. No suite integral/race, no compilación de Faucet, no actualización TESTNET por este corte. Si falla, compartir el log **sin secretos** y ZIP completo DEV; corregir por subiteración `6555.1`, no avanzar con error.

## 2) Seguir cierres funcionales y empezar Wallet Flutter en paralelo

- PX6.1: **opcional tras acuerdo para ventana de solo lectura**, aplicar procedimiento documentado en `SCAVIUM_Faucet_Impl26_ACEPTACION_PX61_Corte6551.md` para ejecutar 6549+6550 contra cabecera histórica real, privado/root-only, y recoger únicamente PASS/FAIL y umbral/firma sin JSON privado. No repetir pago/recibo. Faltan membresía histórica/finality formal e independencia administrativa.
- PX1: no buscar una base legada inexistente de otra instalación. Para respaldos de primera instalación, usar SOLO una copia consistente **ya existente**, con permisos 0600 fuera de `/var/lib/scavium-faucet`, sin sidecars; `python3 scripts/impl26/verify_px1_first_install_snapshot_6554.py --offline-snapshot /ruta/privada/copia.db`. Esta verificación es opcional/planificada, no se pide divulgar bases al chat y no constituye restore real. El ensayo de restauración seguirá pendiente.
- PX5.4: recuperación local aceptada. Segunda VPS Faucet para failover distribuido es gate **Mainnet**, no bloquear Testnet por eso.
- Flutter: consultar `SCAVIUM_Faucet_Impl26_GUIA_FLUTTER_TESTNET_Corte6555.md`; para cambios reales de Dart traer proyecto Flutter SIN secretos. Un chequeo de contrato público puede hacerse primero **offline** con `python3 scripts/impl26/check_flutter_testnet_public_6553.py --plan`; solo si operador aprueba: `--execute --confirm READ_PUBLIC_TESTNET_FLUTTER_6553` (5 GET HTTPS, NO mutaciones). No confundir compatibilidad de API con wallet implementada.
- PX5.1 custodia credenciales, PX5.3 custodios/hardware, PX5.5 integrales/race cuando corresponda; conservar seguridad crítica.

## 3) Estado y próxima ejecución

TESTNET Faucet binario 6524; dos VPS RPC HTTPS/443 y tres roles operativos; MetaMask/historial WEB aceptados; 2 paused históricos no se tocan. Global histórico **82%/18%**, X.5 no recalculado. **0 hitos generales nuevos cerrados** por 6552–6555: se modificó clasificación de requisitos y se habilitaron verificadores, pero las aceptaciones reales siguen pendientes. Próxima iteración **6556**. Antes de emitir próximos ZIP repetir ciclo real, entregar append-only + manifiesto SHA y tres archivos de continuidad.

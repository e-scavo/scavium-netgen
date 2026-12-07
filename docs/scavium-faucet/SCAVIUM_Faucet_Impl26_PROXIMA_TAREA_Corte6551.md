# SCAVIUM Faucet — PRÓXIMA TAREA tras corte 6551

## 1) DEV: aplicar **una vez** el diferencial 6549–6551 sobre ZIP completo DEV **6548 ya aplicado y validado**

Desde directorio padre del repositorio `scavium-netgen`, extraer el ZIP incremental (contiene prefijo `scavium-netgen/`), sin sobrescribir otras bases antiguas. En DEV:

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

Esperado: 2 pasadas, por pasada 7 pruebas Python 6549 + 10 pruebas Go 6550 + 3 pruebas Python 6551 = **40 PASS total**, `status=PASS` de integridad, exit 0. **No suite integral/race ni make build del Faucet** por este diferencial. Si FAIL: entregar log y ZIP completo DEV para correctivo `6551.1` antes de 6552. Si PASS: confirmar aplicación y compartir ZIP completo nuevo **sin secretos**.

## 2) PX6.1: aceptar evidencia real de 6549/6550 sin repetir pagos

Revisar `SCAVIUM_Faucet_Impl26_ACEPTACION_PX61_Corte6551.md`. Si se aprueba nueva ventana de observación de solo lectura, construir binario de prueba Go solo en DEV, transferirlo con tres scripts Python y comprobar checksum, ejecutar `--plan` con config root-only, luego capturar cabecera anclada y verificar ECDSA **offline** dentro de la VPS sin sacar el JSON privado. **No** hay despliegue nuevo de `scavium-faucet`, reinicio, consulta de recibos ni transacciones. Si real FAIL por formato de Besu, no relajar criterios ni repetir aceptación productiva ya obtenida: revisar versión/formato y hashes. Si PASS, restan documentar política de historial de validadores/finalidad e independencia administrativa/custodia de los RPC; el status de scripts no cierra automáticamente el hito general.

## 3) Pendientes independientes

- PX1: buscar backup SQLite **verdaderamente legado** anterior al esquema actual, inspección 6544 y rehearsal 6491 offline sobre copia descartable. No construir falso legado desde DB actual.
- PX5.1: constancia organizativa privada de segregación de custodios/credenciales (tres roles ya autenticados).
- PX5.3: custodios/hardware separados, sin exposición de secretos.
- PX5.4: esperar segunda **VPS Faucet** para failover distribuido; las DOS VPS RPC no la reemplazan. Dos pausados históricos ya investigados, no repetir ni reintentar.
- PX5.5: integrales/race diferidas por acuerdo. PX5.2 historial y MetaMask ya aceptados, no generar pago nuevo.

Siguiente iteración principal **6552**; mantener 82% completado, 18% restante, X.5 sin denominador auditado y auditoría append-only. No asumir que 6549–6551 ya está aplicado hasta confirmación del operador.

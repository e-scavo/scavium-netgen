# PRÓXIMA TAREA — Impl26 PhaseX 6560.1

**Antes de desplegar:** aplicar el diferencial 6560.1 sobre la carpeta DEV con el corte 6560 YA aplicado y probado por el operador. No restaurar los 3 archivos de pruebas ni el timeout de 180s.

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
 set -e
 bash scripts/check-impl26-functional-6560-1.sh
 python3 scripts/impl26/verify_impl26_delivery_6560_1.py --check-cut-6560-1
) 2>&1 | tee /tmp/scavium-impl26-6560-1-dev.log
echo "Resultado final: ${PIPESTATUS[0]}"
```

Esperado: PASS en dos pasadas, cadena histórica 6560 verificada, validador 6560.1 13/13, audit anterior intacto, salida 0.

**Después de DEV PASS:** volver a la ruta de despliegue controlado de 6560: build nuevo en DEV, `scripts/migrate-scavium-faucet-phase30.sh --plan` y `--execute` solo tras preflight, backup/rollback y confirmación de ruta del binario. No ejecutar TESTNET automáticamente al aplicar este ZIP. El binario 6560 solo añade diagnóstico; durante operación normal obtener el evento sanitizado `wallet proof storage diagnostic 6560` si reaparece 503. No provocar repetidos desafíos, claims ni campañas para investigar.

Cualquier 503 posterior debe basarse en código SQLite real (busy, locked, timeout u otro) y etapa de store. Sin evidencias no introducir ajustes ciegos de timeout/reintentos. Global 82%/18% y Flutter paralelo.

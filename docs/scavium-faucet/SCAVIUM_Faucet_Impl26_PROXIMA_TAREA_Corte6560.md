# PRÓXIMA TAREA — Impl26 PhaseX — corte 6560

## Aplicar solo a DEV sobre el ZIP completo 6559

El operador ya confirmó 6559 DEV PASS y lo desplegó en TESTNET. El ZIP incremental 6560 **no ha sido aplicado por el operador**. Extraerlo una sola vez desde el directorio padre de `scavium-netgen`, sobrescribiendo exclusivamente archivos de este corte. Ejecutar:

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
 set -e
 bash scripts/check-impl26-functional-6560.sh
 python3 scripts/impl26/verify_impl26_delivery_6560.py --check-cut-6560
) 2>&1 | tee /tmp/scavium-impl26-6560-dev.log
printf 'Resultado final: %s\n' "${PIPESTATUS[0]}"
```

Si falla, no desplegar: investigar y corregir 6560.N. No suite integral/race por acuerdo. El incremental no despliega ni modifica TESTNET automáticamente.

## Si DEV PASS: ventana de TESTNET independiente

El correctivo 6560 **instrumenta pero no elimina por sí solo todos los 503**. Evaluar despliegue del binario con mecanismo ya probado `scripts/migrate-scavium-faucet-phase30.sh --plan` + `--execute`, respaldo SQLite consistente, SHA previo/nuevo, prueba de rollback, smoke health/ready/roles/SCTEST1 y cambios exclusivamente de binario. No cambiar env ni nginx, no crear claims, contratos, aprobaciones o campañas. Mantener el backup 6559.

Tras nueva aceptación, si se reproduce un fallo real desde la **Wallet Desktop actual** con challenge nuevo por operación, recoger solo `request_id`, código HTTP y la línea JSON de journal con `message="wallet proof storage diagnostic 6560"`. El evento no contiene secreto alguno. Con `operation` y `sqlite_primary/sqlite_extended` localizar causa; si se confirma contención de escritor, auditar transacción retenedora con instrumentación específica y preparar correctivo *evidenciado*. No ejecutar consultas repetidas únicamente para provocar un error, ni aumentar busy_timeout o reintentar consumo.

El curso de acción siguiente será **6561** después de confirmar resultados operativos; sin nuevo porcentaje hasta ponderación auditada (global histórico 82%/18%). No repetir aprobaciones/pagos de SCTEST1.

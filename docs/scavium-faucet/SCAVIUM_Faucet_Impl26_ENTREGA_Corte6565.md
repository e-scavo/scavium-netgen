# Entrega incremental 6565 — SCAVIUM Faucet Impl26

Base requerida: `scavium-netgen-phaseX.impl26.iter6564.1.implementado.zip`. Aplicar el ZIP incremental conservando sus rutas desde el directorio padre de `scavium-netgen`; contiene solamente archivos nuevos/intervenidos, historial original archivado y documentación de este corte.

## Alcance

Corrección de canonicalidad financiera Besu/QBFT para depósitos ERC-20 y SCV, reutilización del hash publicado, auditoría transversal, guardia arquitectónica, diagnósticos internos sanitizados, pruebas focalizadas y preservación de integridad histórica. El contrato API 6564 permanece compatible con Wallet impl21.2. No hay migraciones nuevas, despliegue remoto ni operaciones financieras ejecutadas por este incremental.

**Los 2 SCTEST1 ya se enviaron. No volver a transferirlos.** La operación pendiente es la acreditación normal de la TX original `0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122`, después de validar y desplegar la corrección y contar con autorización específica de acreditación.

## Estado de validación y requisito para desplegar

El SDK Go1.23.2 fue obtenido y comprobado durante la elaboración. Se ejecutaron con PASS los focos de canonicalidad compartida, funding, HTTP, mantenimiento y guardia arquitectónica. El registro `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6565.log` conserva los resultados efectivos y distingue la primera etapa sin SDK de las ejecuciones Go posteriores. El build Faucet ejecutado con `-buildvcs=false -trimpath` terminó con PASS. La aplicación limpia final se documenta por separado con su resultado real.

**Antes de desplegar**, ejecutar desde la raíz del repositorio:

```bash
set -o pipefail
(
  set -e
  GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6565.sh
  python3 scripts/impl26/verify_impl26_delivery_6565.py --check-cut-6565
) 2>&1 | tee /tmp/scavium-impl26-6565-dev.log
resultado=${PIPESTATUS[0]}
echo "Resultado final: $resultado"
```

El runner ejecuta focos específicos, guardia y build; usa dos pasadas por defecto. Un error Go necesita corrección antes del despliegue. Los tiempos se ajustan mediante `GO_TEST_TIMEOUT=240s` u otro valor válido, sin editar archivos sellados. No regenerar hashes locales para sortear un fallo de integridad.

## Continuidad

- `SCAVIUM_Faucet_Impl26_HANDOFF_Corte6565.md`: estado, incidente y alcance.
- `SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6565.md`: reglas vigentes, entrega y permisos.
- `SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6565.md`: secuencia DEV, despliegue Phase30 y acreditación posterior.
- `SCAVIUM_Faucet_Impl26_WALLET_CANONICALITY_Corte6565.md`: adenda API, errores y procedimiento Wallet con el mismo hash.
- `SCAVIUM_Faucet_Impl26_X5_Corte6565.md`: implementación frente a aceptación pendiente; global histórico 82%/18% sin ponderación nueva.

TESTNET continúa con 6564 hasta un despliegue posterior. Mantener deshabilitada la campaña. No introducir correcciones manuales en SQLite, nuevas transferencias, acreditaciones automáticas, activación, reclamos o Mainnet como parte de esta entrega.

## Registro Git local, después de revisar el incremental

En el repositorio habitual del operador, comprobar primero el estado y crear una rama para este corte antes de aplicar el ZIP. No mezclar cambios ajenos ni hacer un reset de trabajo existente.

```bash
git status --short
git switch -c impl26-6565-canonicalidad-financiera
```

Después de aplicar y validar, preparar únicamente los paths sellados de esta entrega, revisarlos y crear el commit:

```bash
python3 - <<'PY'
import subprocess
from scripts.impl26 import verify_impl26_delivery_6565 as delivery
delivery.verify(delivery.ROOT)
paths = sorted(delivery.REQUIRED | {delivery.MANIFEST})
subprocess.run(['git', 'add', '--', *paths], check=True)
PY
git diff --cached --stat
git diff --cached --check
git commit -m "Impl26 6565: canonicalidad financiera publicada y guardia Besu/QBFT"
```

El commit local no despliega ni acredita depósitos. La publicación/merge de la rama sigue el flujo habitual del operador, conservando cualquier trabajo simultáneo existente.

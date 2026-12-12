# SCAVIUM Faucet — Implementación 26 — correctivo 6569.2

## Base y alcance

Base única: `scavium-netgen-phaseX.impl26.iter6569.1.implementado.zip` recibido del propietario.
SHA256 de la base: `9897c85fa04d4a320d27faf73bf1c4df6be58ec1209f07a05a94a4035aacd715`.
Este ZIP es parcial y se aplica sobre 6569.1. Mantiene Implementación 26.

## Diagnóstico confirmado

La ejecución DEV de Go 1.24.13 falló en `CompiledGoProbeTests.setUpClass`, antes de iniciar los 75 casos focales de Faucet. La compilación de su ejecutable sintético utilizaba `subprocess.run(..., timeout=60)` fijo. El valor de `GO_BUILD_TIMEOUT` del runner principal no alcanzaba esa etapa. Además, el script anterior definía un valor de compilación por defecto como variable shell sin exportarlo al proceso Python.

Ese límite quedó fuera de la corrección 6569.1. No es el timeout acumulativo de paquetes corregido anteriormente ni una aserción contable fallida. La lentitud exacta de DEV no se reprodujo en este host: el probe original pasó con caché vacía. Se valida aparte una demora de compilación inducida superior a 60 segundos con caché nueva. Esa prueba comprueba el límite efectivo; no pretende reproducir el rendimiento del equipo del propietario.

El PASS del verificador anterior acredita archivos e historia; no acredita el resultado de las pruebas que después fallaron. Con `set -e`, los pasos posteriores `make clean` y `make build` de la misma secuencia no se ejecutaron después de este error.

## Correcciones

1. El probe, los binarios focales y las dos compilaciones finales usan el mismo supervisor de compilación, con presupuesto propio por invocación. `GO_BUILD_TIMEOUT` vale `600s` por defecto y también funciona en la invocación directa de `unittest`.
2. El script nuevo exporta y valida `GO_BUILD_TIMEOUT` y `GO_TEST_TIMEOUT`. Un valor explícitamente vacío o malformado falla al inicio.
3. Cada compilación muestra etapa, ejecutable, presupuesto y avisos de progreso cada 15 segundos. Al vencer el presupuesto o interrumpirse, termina el grupo de procesos que inició y espera al proceso principal. La salida real del compilador sigue visible.
4. Se conserva `GO_TEST_TIMEOUT=180s` por prueba principal con todos sus subtests; el paquete completo no comparte ese límite.
5. Los límites sintéticos Go de 1 segundo y 100 ms siguen verificando fallos reales. El watchdog externo del caso agrupado ahora deja los mismos 15 segundos de margen que el motor de pruebas existente.
6. Se conservan las 75 pruebas por pasada: 63 originales, 4 del fixture durable y 8 de rate limiting. El JSON del inventario y el motor de eventos quedan intactos; siguen siendo errores el FAIL, panic, SKIP, test ausente o evidencia incompleta.
7. Solo se modifican dos archivos existentes de infraestructura, con sus preimágenes exactas archivadas. Ningún archivo Go, migración, dependencia ni contrato API forma parte de este correctivo. El verificador 6569.2 reconstruye y valida 6569.1 y toda la cadena anterior mediante copias independientes.

El guard de canonicalidad mantiene su comando `make check-canonicality` y su configuración existente. No se convierte toda la aceptación en un único proceso con timeout global.

## Archivos revisados

Se revisaron las reglas del proyecto, los runners, los inventarios y las pruebas de infraestructura 6568.1/6569.1, el shell de aceptación 6569.1, sus verificadores, manifiestos, deltas, documentación de entrega y el prefijo íntegro de auditoría. El análisis se hizo sobre los archivos reales del ZIP indicado, no sobre una reconstrucción de entregas previas.

## Validación

La evidencia completa de los ciclos internos está en `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.2.log`. El log externo de validación limpia se genera después de aplicar el ZIP final a una extracción nueva de la base; no se incluye en el manifiesto para evitar un ciclo entre sellado y log.

Resultados internos sobre la base recibida:

| Comprobación | Resultado |
| --- | --- |
| Probe original con caché vacía en este host | 4 PASS; no reproduce el timeout de DEV |
| Probe real con demora inducida de 62,001 s y caché nueva | Compilación de 67,673 s; 4 pruebas PASS; presupuesto 180 s |
| Pruebas Python de runner, compilación y errores | 29 PASS (15 anteriores + 14 nuevas) |
| Integridad y escenarios de adulteración | 9 pruebas principales PASS |
| Historia con temporales en otro filesystem | PASS; copias independientes, sin hardlinks |
| Focales Faucet, primera pasada | 75 principales + 111 subpruebas PASS |
| Focales Faucet, segunda pasada | 75 principales + 111 subpruebas PASS |
| Guardia de canonicalidad | PASS; 295 archivos de producción, 48 paquetes, 0 violaciones |
| Compilación Faucet y accounting-reconcile | PASS |
| Inventario focal 6569.1 | Sin cambios |
| Comparación contra ZIP base | 2.709 archivos Go idénticos; ningún cambio de producción |

Los valores de duración son observaciones de este entorno. La compilación lenta empleó una demora inducida explícita; no se atribuye esa demora al Go real ni al equipo del propietario.

El compilador de esta validación local es Go 1.23.2, suministrado en los archivos del proyecto, con dependencias offline. La ejecución DEV del propietario con Go 1.24.13 queda pendiente. No se ejecuta la suite integral.

## Aplicar y verificar en DEV

Descargar el ZIP y su `.sha256` en la misma carpeta. Desde esa carpeta:

```bash
sha256sum -c scavium-netgen-phaseX.impl26.iter6569.2.incremental.zip.sha256
unzip -o scavium-netgen-phaseX.impl26.iter6569.2.incremental.zip -d "$HOME/scavium"
```

La extracción presupone que el repositorio está en `~/scavium/scavium-netgen`, como en los logs recibidos.

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
  set -e
  python3 scripts/impl26/verify_impl26_delivery_6569_2.py --check-cut-6569.2
  FOCUSED_PASSES=2 GO_BUILD_TIMEOUT=600s GO_TEST_TIMEOUT=180s \
    bash scripts/check-impl26-functional-6569.2.sh
  make clean
  make build
) 2>&1 | tee /tmp/scavium-impl26-6569.2-dev.log
resultado6569_2=${PIPESTATUS[0]}
echo "Resultado final 6569.2: $resultado6569_2"
```

Esperado: dos pasadas de 75 casos, 0 FAIL/SKIP, mensaje final `PASS: Impl26 cut 6569.2 x2`, compilación completa y código final 0. El conjunto de la aceptación puede durar más de 600 segundos: los presupuestos corresponden a cada compilación o a cada test, no a toda la secuencia.

Usar el nuevo script y el nuevo verificador. Los puntos de entrada anteriores se conservan como historia y no son el procedimiento para el árbol modificado. No editar timeouts dentro de archivos sellados ni regenerar hashes para obtener PASS.

## Git

Crear una rama desde el estado 6569.1 antes de aplicar el ZIP, conservando el trabajo local:

```bash
cd ~/scavium/scavium-netgen
git status --short
git switch -c impl26-6569.2-runner-build-budget
```

Después de aplicar y validar, agregar solamente el payload descrito por el manifiesto nuevo (más el manifiesto) y revisar el diff:

```bash
python3 - <<'PY_STAGE'
from pathlib import Path
import subprocess
manifest = Path('docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.2.txt')
paths = [line.split('  ', 1)[1].removeprefix('scavium-netgen/')
         for line in manifest.read_text().splitlines() if line and not line.startswith('#')]
subprocess.run(['git', 'add', '--', *paths, str(manifest)], check=True)
PY_STAGE
git diff --cached --stat
git diff --cached --check
git commit -m "Impl26 6569.2: unify bounded Go compilation for runner probes"
```

Para integrar en la rama principal después de revisar y validar:

```bash
git switch main
git merge --ff-only impl26-6569.2-runner-build-budget
git branch -d impl26-6569.2-runner-build-budget
```

No se publica a un remoto como parte de esta entrega.

## Estado operativo y coordinación

La última aceptación operativa recibida de TESTNET sigue siendo 6568.1. La recuperación de Wallet Windows impl23 ya fue informada como PASS. El PLAN histórico contable fue PASS con `applied=false`; no hay evidencia de APPLY ni de aceptación financiera final. Este correctivo no cambia ese estado ni ejecuta operaciones remotas.

Se mantiene pendiente el mensaje final a Wallet (punto 9), conforme a la decisión del propietario de cerrar primero Faucet. No hace falta un cambio contractual de Wallet por 6569.2. No se realizan nuevos reclamos, depósitos, retransmisiones, consumo del segundo SCTEST1, edición manual de SQLite ni operaciones Mainnet.

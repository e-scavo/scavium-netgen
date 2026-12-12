# SCAVIUM Faucet — Implementación 26 / PhaseX — Corte 6568.1

## Resultado y base

Corrección de la infraestructura de pruebas de **6568**, sobre el ZIP completo
`scavium-netgen-phaseX.impl26.iter6568.implementado.zip` entregado por el operador.
SHA256 de esa base: `20c5cd60f096a5b1182756d55ed7012536326758a89141a8256c08df2251d7b1`.
La compilación de los 17 ejecutables mediante `make clean && make build` fue
informada como satisfactoria en el log del operador.

La entrega es un único ZIP parcial acumulativo **6568.1** que se aplica sobre
esa base. El código de producción, las 114 migraciones, `go.mod`, `go.sum`, los
contratos HTTP y la herramienta de conciliación histórica conservan sus bytes.
El ajuste afecta fixtures `_test.go`, el nuevo runner, documentación y su
verificación incremental. No requiere una nueva operación financiera.

## 1. Qué ocurrió con los timeouts

El log recibido contiene dos ejecuciones del runner 6568, con límites de
180 y 300 segundos. La selección SQLite original ejecutaba **55 funciones de
prueba principales en un único proceso**. El límite de `go test -timeout`
corresponde a todo ese proceso; no se reinicia al comenzar cada prueba.

| Evidencia del log | Límite 180 s | Límite 300 s |
| --- | ---: | ---: |
| Pruebas principales ya aprobadas | 11 | 11 |
| Subpruebas ya aprobadas | 25 | 25 |
| Suma de tiempos de las principales aprobadas | 161,40 s | 218,85 s |
| Tiempo de la principal en curso al abortar | 19 s | 81 s |
| Tiempo de la subprueba en curso al abortar | 1 s | 2 s |

Las dos trazas terminan en `fsync`, dentro del commit WAL de una migración:
`Store.applyMigration → Store.Migrate → Open`, al preparar una base temporal
para `TestAck6261InspectionRejectsTransactionMetadataDrift`. Los casos anteriores
continuaban pasando. El log demuestra agotamiento del presupuesto acumulado
durante la preparación; no demuestra un interbloqueo del ACK ni permite atribuir
una avería concreta al disco o a Go 1.24.13.

Los fixtures históricos abrían una base vacía por caso de corrupción. Cada
apertura volvía a aplicar las **114 migraciones**, con sus commits. Aumentar el
límite global permitía avanzar más casos, pero conservaba el trabajo repetido y
el mismo presupuesto compartido.

La latencia del equipo del operador no se reproduce fielmente en este entorno.
La evidencia del incidente se conserva separada de las mediciones locales. La
regresión del runner usa procesos Go reales para demostrar que varias pruebas
que individualmente caben en un límite pueden excederlo al compartir proceso.

## 2. Cambios del runner

El nuevo `scripts/check-impl26-functional-6568.1.sh` utiliza un inventario
sellado de la selección original: **125 funciones principales en nueve paquetes**,
con todos sus subtests. Agrega cuatro pruebas de la preparación de fixtures.

Cada paquete se compila una vez. Cada prueba principal se ejecuta en un proceso
nuevo, desde el directorio de su paquete, con su timeout propio, `-test.count=1`
y todos sus subtests. Las dos pasadas reutilizan los binarios compilados, pero
ejecutan nuevamente las pruebas: no reutilizan resultados del caché de tests.

El inventario descubierto debe coincidir con los nombres esperados. Una
selección vacía, un nombre faltante o extra, un fallo, un timeout, un `SKIP` o la
ausencia de una terminación válida impiden el resultado PASS. El log identifica
paquete, prueba, pasada y tiempo; el último subtest no hereda tiempo consumido
por otras funciones principales.

`GO_TEST_TIMEOUT=180s` sigue siendo el valor predeterminado. Ahora se aplica a
una prueba principal y todos sus subtests. La corrida completa puede durar más
de 180 segundos y seguir siendo válida. `FOCUSED_PASSES=1` permite solicitar
expresamente una pasada; el valor predeterminado sigue siendo dos.

## 3. Preparación SQLite sin repetir todo el historial

El nuevo helper de pruebas reutiliza la imagen de esquema vacío y migrado que
ya existía en el repositorio. Esa imagen se obtiene ejecutando realmente las
migraciones, haciendo checkpoint WAL y cerrando la base antes de leer sus bytes.
Ese caché pertenece al proceso de cada prueba principal: evita repetir las
migraciones entre sus subcasos; no comparte una base mutable entre procesos.

Cada fixture recibe una copia física independiente, creada exclusivamente en
un directorio temporal de la prueba. Se abre con **`Open(path)` normal**. Las
conexiones que ejercitan ACK, contabilidad y recuperación conservan
`journal_mode=WAL`, `synchronous=FULL` y `busy_timeout=5000`. La optimización
consiste en no reconstruir el esquema en cada caso. No utiliza una base
compartida mutable ni modifica los pragmas de producción.

Las reaperturas del archivo probado siguen siendo cierres y aperturas reales.
Los tests cuyo propósito es aplicar migraciones desde una base nueva conservan
su preparación original. Los casos negativos, comprobaciones de idempotencia,
journals, financiación, canonicalidad y balances siguen ejecutándose.

Las pruebas nuevas comprueban aislamiento entre copias, persistencia al reabrir,
pragmas en varias conexiones, rechazo de sobreescritura/rutas inválidas,
integridad de guards al reabrir y esquema completo sin datos operativos.

## 4. Aplicación y validación en DEV

Partir del árbol 6568 aplicado que corresponde al ZIP enviado. Identificar los
cambios locales antes de aplicar; no volver a una rama suponiendo que contiene
una base más reciente.

```bash
cd ~/scavium/scavium-netgen
git status --short
git switch -c impl26-6568.1-test-timeouts
cd ~/scavium
unzip -o /RUTA/scavium-netgen-phaseX.impl26.iter6568.1.incremental.zip
cd scavium-netgen
set -o pipefail
(
  set -e
  GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6568.1.sh
  python3 scripts/impl26/verify_impl26_delivery_6568_1.py --check-cut-6568.1
) 2>&1 | tee /tmp/scavium-impl26-6568.1-dev.log
resultado6568_1=${PIPESTATUS[0]}
printf 'Resultado final 6568.1: %s\n' "$resultado6568_1"
```

El ZIP contiene el prefijo `scavium-netgen/`; por eso se extrae desde
`~/scavium`. Sustituir `/RUTA/` por la ubicación de la descarga.

Usar el runner y el verificador **6568.1** para el árbol actualizado. Los
archivos sellados del corte 6568 se verifican reconstruyendo sus bytes históricos
en una copia independiente. No recalcular sus manifiestos ni editar sus hashes
para aceptar los tests modificados.

Después de PASS, registrar exactamente los archivos de este subcorte:

```bash
cd ~/scavium/scavium-netgen
python3 - <<'PYFILES'
import subprocess
from scripts.impl26 import verify_impl26_delivery_6568_1 as v
v.verify(v.ROOT)
subprocess.run(['git', 'add', '--', *sorted(v.REQUIRED | {v.MANIFEST})], check=True)
PYFILES
git diff --cached --stat
git commit -m "impl26 6568.1 isolate focal timeouts and reuse durable test schemas"
```

Para integrar, volver a la rama base real y ejecutar
`git merge --ff-only impl26-6568.1-test-timeouts`. Revisar divergencias si la
rama avanzó. Esta entrega no hace commits ni cambia remotos por el operador.

## 5. Evidencia y límites de aceptación

La evidencia final de validación se entrega como log separado del ZIP y se
genera aplicando el ZIP exacto a otra extracción de la base subida por el
operador. El inventario, las preimágenes y el manifiesto preservan todos los
cortes anteriores. La auditoría estática se amplía al final, sin recortar ni
reescribir su historia.

La validación incluye los 125 tests originales por pasada, cuatro adicionales,
las regresiones del runner, 14 pruebas del verificador, la guardia de
canonicalidad y compilación focal. No se ejecuta la suite integral.
La pasada central previa al empaquetado completó 129 funciones principales y
246 subtests, con cero fallos y cero skips. La validación local utiliza Go 1.23.2
con las dependencias de la base; el log del operador usa Go 1.24.13. El correctivo
no cambia el toolchain ni las dependencias del proyecto.

**Estado operativo:** primer reclamo ERC-20 on-chain PASS informado por el
operador; conciliación contable real y recuperación HTTP pendientes. La
corrección de tests no equivale a haber desplegado 6568 ni conciliado el claim.
Continúa el procedimiento oficial plan/apply descrito en el handoff 6568,
después de la validación DEV. No se ejecutaron claims, retransmisiones, acceso
RPC real ni escrituras sobre la base operativa.

**Wallet Phase 10 impl22:** este subcorte no agrega cambios contractuales.
Sigue vigente el documento de recuperación de resultado entregado con 6568.
**Seguimiento X.5:** referencia histórica global 82% / 18% conservada; este
ajuste de pruebas no inventa un nuevo avance funcional ni cierra los pendientes
operativos.

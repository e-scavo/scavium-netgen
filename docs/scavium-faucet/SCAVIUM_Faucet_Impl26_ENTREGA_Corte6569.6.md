# SCAVIUM Faucet — Implementación 26 — Entrega 6569.6

## Resultado y base

Este corte corrige el costo de preparación que hacía poco práctica la suite general y los fallos históricos observados al recorrerla. La integral real **sin `-v` y sin `-json` terminó con exit 0**, con **49 paquetes: 33 con tests aprobados y 16 sin tests**, en **285.386 segundos** locales. Se ejecutó `go test ./... -count=1 -p=1 -timeout=600s` en un único proceso de test por paquete, sin filtros ni caché de resultados.

Aplicar **una sola vez sobre 6569.5 implementado**, fuente exacta `scavium-netgen-phaseX.impl26.iter6569.5.implementado.zip`, SHA256 `7cc28e424b77a6fda405aa4e4656c341145c83a00b1145bf3a21fefeb8db8f60`. Es un incremental con archivos nuevos/intervenidos y preimágenes históricas; no contiene el proyecto completo ni requiere reaplicar 6569.4 o 6569.5.

La aceptación adicional del ZIP exacto, aplicado a otra extracción de esta base, depende del resultado registrado en el log externo y el resumen JSON de 6569.6. Para aceptar ese archivo, el registro debe acreditar el inventario completo, todas las finalizaciones y cero SKIP. El log silencioso por sí solo no permite afirmar ausencia de omisiones.

## Qué cambia y por qué

1. **678 sitios de preparación**: 404 aperturas iniciales SQLite, 239 en admin/app/httpapi y 35 en Faucet/CLI. Se migra el esquema vacío una vez por proceso y se copia a un archivo temporal nuevo por fixture. Los datos no se comparten. Las nuevas aperturas durables pasan por `Open` productivo, con WAL/FULL/5000; las fixtures raw conservan su propio DSN. Se preservan las reaperturas, segundos handles, upgrades, DSN, migraciones y procesos de crash.
2. **22 fallos observados corregidos**: un doble de cancelación, 17 pruebas de campañas sin financiación vigente, dos fixtures RPC sin la capacidad requerida de hash publicado y dos reaperturas que dejaban triggers retirados. Las aserciones se mantienen; la preparación refleja los requisitos actuales.
3. **10 omisiones históricas SQLite eliminadas**: tres pruebas principales ahora siembran corrupción histórica en su DB privada, restauran el DDL exacto y ejercen el rechazo del lector. La prueba nginx existente se ejecuta con el servidor real disponible en PATH.
4. **Runner integral verificable**: inventario compilado, un proceso por paquete, JSON completo, rechazo de filtros en GOFLAGS/GOENV, deadlines finitos y limpieza del grupo de procesos. Un SKIP real produce INCOMPLETE. El resultado no se sustituye por pruebas individuales aisladas.
5. **Herramientas y continuidad**: Makefile, aceptación 6569.6, inventario de las 108 entradas nil actualizado, revisión, logs, SHA, preimágenes y replay histórico obligatorio.

Hay **515 archivos de test existentes intervenidos**; la mayor parte contiene solamente la adopción explícita del helper revisada por AST. Se agregan cuatro archivos Go de soporte/test, incluidos ocho tests nuevos del aislamiento y la durabilidad de las fixtures. **295 Go productivos existentes, 115 migraciones y go.mod/go.sum conservan sus bytes**. El helper nuevo no pertenece al grafo de los 24 ejecutables examinados.

## Aplicación

Conservar los cambios propios y la base 6569.5. Desde el directorio que contiene la descarga:

```bash
sha256sum -c scavium-netgen-phaseX.impl26.iter6569.6.incremental.zip.sha256
unzip -o scavium-netgen-phaseX.impl26.iter6569.6.incremental.zip -d "$HOME/scavium"
```

La raíz del ZIP es `scavium-netgen/`; extraer en su directorio padre. La aceptación usa la toolchain DEV ya configurada del operador (Go 1.24.13). Comprobar la versión impresa; el entorno local de entrega dispone de Go 1.23.2.

## Validación recomendada en DEV

```bash
cd "$HOME/scavium/scavium-netgen"
set -o pipefail
(
  set -e
  export GOTOOLCHAIN=local PYTHONDONTWRITEBYTECODE=1
  go version
  command -v nginx
  TEST_TIMEOUT=1800s TEST_PACKAGE_PARALLELISM=1 \
    GO_TEST_TIMEOUT=600s GO_BUILD_TIMEOUT=600s \
    bash scripts/check-impl26-functional-6569.6.sh
) 2>&1 | tee /tmp/scavium-impl26-6569.6-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado final: %s\n' "$resultado"
```


`nginx` es requisito de una prueba real de proxy/roles que ya existía. No hace falta habilitar un servicio global para esa prueba: ella inicia su proceso local con configuración temporal. Si falta el binario, el runner reporta INCOMPLETE y enumera el test omitido.

`TEST_TIMEOUT` es el presupuesto **por paquete completo**; el default nuevo de 1800s permite margen acotado en DEV. La entrega local se probó con 600s. `GO_TEST_TIMEOUT` sigue siendo el presupuesto separado del guard/focal y no controla `go test ./...`. `TEST_PACKAGE_PARALLELISM=1` evita competencia entre paquetes. `-v` cambia la salida, no amplía el presupuesto.

Para correr solo la integral auditable: `python3 scripts/impl26/run_go_integral_6569_6.py --timeout 1800s --package-parallelism 1`. Imprime la carpeta con `inventory.json`, `test.jsonl` y `summary.json`. El script de aceptación agrega clasificadores, integridad, guard canónico y builds.

## Git

Antes de extraer el incremental, desde un árbol limpio en DEV y la rama que contiene la base 6569.5:

```bash
cd "$HOME/scavium/scavium-netgen"
git status --short
git switch -c phasex-impl26-6569.6-suite-general
```

Después de aplicar y validar, agregar exclusivamente el inventario de entrega. Se usa `-f` sobre esa lista exacta porque el repositorio ignora `*.log` y los logs revisados forman parte del manifiesto:

```bash
python3 - <<'PY'
import json
from pathlib import Path
import subprocess
manifest = Path('docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.6.txt')
paths = [line.split('  ', 1)[1].removeprefix('scavium-netgen/')
         for line in manifest.read_text().splitlines()
         if line and not line.startswith('#')]
paths.append(manifest.as_posix())
subprocess.run(['git', 'add', '-f', '--', *paths], check=True)
PY
git diff --cached --stat
git commit -m "PhaseX Impl26 6569.6: durable fixtures and complete test suite"
```

Si `main` es la rama base de integración del repositorio:

```bash
git switch main
git merge --ff-only phasex-impl26-6569.6-suite-general
git branch -d phasex-impl26-6569.6-suite-general
```

No se ejecutaron acciones Git ni remotas sobre el repositorio del operador. El trabajo local parte de su ZIP, que no incluye una historia Git utilizable.


## Estado y límites

El detalle técnico y los resultados están en la auditoría de suite general. La ejecución local no sustituye la aceptación en Go 1.24.13/disco del operador ni una auditoría de la intención de cada prueba histórica. No se ejecutó una suite general con `-race` ni se midieron otra vez Staticcheck/gopls. Los 108 SA1012 deliberados siguen visibles; la ubicación de uno cambió una línea y se actualizó su pin.

X.5 conserva 82%/18% histórico: este cierre corresponde a infraestructura y pruebas, sin inventar avance funcional. Último TESTNET confirmado sigue en 6569.2 con APPLY/replay/POST-APPLY aceptados; no hay una operación financiera o despliegue nuevo en este corte.

# SCAVIUM Faucet — Implementación 26 — Entrega 6569.4

## Base obligatoria y resultado

Aplicar exclusivamente sobre `scavium-netgen-phaseX.impl26.iter6569.3.implementado.zip` ya validado. SHA256 de esa base: `32deaaa2361bce294bc9b336e33604494d22efca7ba40b209a6602c5403f19d3`.

El incremental retira 15 declaraciones privadas obsoletas de ocho archivos Go. La auditoría no encontró controles desconectados. Todos los cuerpos de las declaraciones productivas conservadas permanecen iguales. Añade dos tests antiabuso con nueve subtests, un inventario de 56 casos focales, verificador estricto, preimágenes, auditoría y continuidad X.5.

No se cambia un contrato API ni se requiere trabajo nuevo en Wallet por este corte. Esta entrega no incluye un despliegue. Mantener el estado operativo reportado por el propietario; no deducirlo de la versión DEV.

## Archivos leídos

- Reglas `cmd/scavium-faucet/.agent/rules.md`.
- Ocho Go modificados y sus callers/controles actuales en abuse, admin, faucet, httpapi, SQLite, worker y sqlite-upgrade-rehearsal.
- Tests existentes de esos controles, informes Staticcheck/gopls del operador e inventarios focales.
- Verificadores, manifiestos, deltas, runner y supervisor de compilación de 6569.1/6569.2/6569.3.
- Documentos de entrega, auditoría y X.5 vigentes y prefijo completo del audit acumulativo.

La matriz individual y los reemplazos se encuentran en `SCAVIUM_Faucet_Impl26_AUDITORIA_U1000_Corte6569.4.md`.

## Validación efectuada y alcance

El log sellado contiene el ciclo local previo al empaquetado. El log externo `scavium-netgen-impl26-6569.4-clean-validation.log` registra la aplicación del ZIP final en una extracción nueva de la base y su validación, sin alterar el paquete ya sellado.

- 56 tests principales y 79 subtests por pasada, dos pasadas focalizadas.
- Compilación una vez por paquete; ejecución nueva por cada test principal con todos sus subtests; rechazo de FAIL/SKIP/inventario incompleto.
- `go vet` de siete paquetes afectados.
- Guard canónico: 295 archivos de producción, 48 paquetes, 47 selectores de hash de transacción, una excepción QBFT revisada, cero violaciones.
- Build de Faucet y sqlite-upgrade-rehearsal.
- Quince tests Python de entrega, incluidos manipulación del sello/histórico, diagnóstico con ruta/hash, symlinks, prohibición de hardlinks y replay completo en un segundo filesystem cuando está disponible.
- Formato e imports de los nueve Go nuevos/intervenidos comprobados antes del sellado. No se formateó el resto del árbol.

SDK local de ejecución: Go 1.23.2. Aceptación DEV requerida: Go 1.24.13 del operador. Staticcheck/gopls completos no fueron ejecutados aquí; conservar las versiones fijadas 2025.1.1/v0.6.1 y 0.19.0. No se modifica `go.mod`/`go.sum`.

## Aplicar en DEV

Conservar el ZIP completo 6569.3 como respaldo y ejecutar primero `git status --short`. No sobrescribir modificaciones propias en las ocho rutas afectadas. Los logs propios que ya existan pueden permanecer; no incluirlos automáticamente en el commit.

En la terminal del repositorio, antes de aplicar el ZIP:

```bash
cd "$HOME/scavium/scavium-netgen"
SCAVIUM_BASE_BRANCH="$(git branch --show-current)"
test -n "$SCAVIUM_BASE_BRANCH"
git status --short
git switch -c impl26-6569.4-u1000-audit
```

En el directorio donde descargaste el incremental y su `.sha256`:

```bash
sha256sum -c scavium-netgen-phaseX.impl26.iter6569.4.incremental.zip.sha256
unzip -o scavium-netgen-phaseX.impl26.iter6569.4.incremental.zip -d "$HOME/scavium"
```

Validación, desde DEV:

```bash
cd "$HOME/scavium/scavium-netgen"
set -o pipefail
(
  set -e
  export PATH="$HOME/sdk/go1.24.13/bin:$HOME/.local/scavium-go-tools/go1.24.13/bin:$PATH"
  export GOTOOLCHAIN=local PYTHONDONTWRITEBYTECODE=1
  go version
  test "$(go env GOVERSION)" = 'go1.24.13'
  python3 scripts/impl26/verify_impl26_delivery_6569_4.py --check-cut-6569.4
  GO_BUILD_TIMEOUT=600s GO_TEST_TIMEOUT=180s \
    bash scripts/check-impl26-functional-6569.4.sh
) 2>&1 | tee /tmp/scavium-impl26-6569.4-dev.log
resultado=${PIPESTATUS[0]}
echo "Resultado final: $resultado"
```

Esperado: dos pasadas de 56 top-level, sin FAIL/SKIP; verificador `status=PASS`, `verified_files=28`, `historical_6569_3_shadow=PASS`, `historical_chain=PASS`, `hardlinks_used=false`; resultado final 0. En máquinas sin segundo filesystem, el test de cruce real indicará SKIP explícito; la prueba con EXDEV simulado y replay completo seguirá siendo obligatoria. En esta entrega se exige verificar que la ejecución interna sí ejercitó el cruce real.

Usar las variables de timeout sin editar scripts sellados. Los 180 s corresponden a cada test principal, no a toda la selección; 600 s a cada compilación. No ejecutar el verificador 6569.3 directamente en el árbol 6569.4: el nuevo verificador reconstruye la base anterior y la valida íntegramente.

## Repetir los informes del operador

Con la misma toolchain fijada, generar nuevamente los tres reportes de auditoría habituales: log de entorno/vet/canonicalidad/formato, Staticcheck y gopls. No instalar `@latest` ni actualizar dependencias. Los analizadores pueden devolver código distinto de cero por los avisos que permanecen; conservar y compartir tanto la salida como su código, sin ocultarlos con un PASS genérico.

La expectativa medible es que desaparezcan las 15 declaraciones de producción listadas en la auditoría. El total estimado sería 126 diagnósticos Staticcheck, incluidos cuatro U1000 de pruebas, si no aparece ningún hallazgo adicional. Esa cifra es una expectativa, no una medición local. Los SA1012 históricos y el formato masivo no se corrigen ni se silencian en este corte.

## Git después de validar

Seleccionar exclusivamente el inventario del incremental. El `-f` se limita a estas rutas selladas para incluir el log de validación ignorado por `.gitignore`; no agrega otros logs del operador:

```bash
cd "$HOME/scavium/scavium-netgen"
python3 - <<'GITPY'
from pathlib import Path
import subprocess
manifest = Path('docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.4.txt')
paths = [line.split('  ', 1)[1].removeprefix('scavium-netgen/')
         for line in manifest.read_text().splitlines()
         if line and not line.startswith('#')]
subprocess.run(['git', 'add', '-f', '--', *paths, str(manifest)], check=True)
GITPY
git diff --cached --stat
git commit -m "Impl26 6569.4: audit and remove obsolete private declarations"
```

Si la rama de partida continúa siendo la que capturaste antes de aplicar, integrar localmente:

```bash
test -n "${SCAVIUM_BASE_BRANCH:-}"
git switch "$SCAVIUM_BASE_BRANCH"
git merge --ff-only impl26-6569.4-u1000-audit
git branch -d impl26-6569.4-u1000-audit
```

No incluye push ni operaciones remotas. No realizar transferencias, acreditaciones, activaciones, reclamos o reparación manual de SQLite como parte de esta aceptación.

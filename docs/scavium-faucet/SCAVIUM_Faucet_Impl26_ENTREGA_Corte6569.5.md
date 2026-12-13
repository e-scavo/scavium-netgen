# SCAVIUM Faucet — Implementación 26 — Entrega 6569.5

## Resultado y base de aplicación

Entrega única acumulativa de la limpieza pendiente sobre **6569.4 implementado y aceptado**. Contiene las 19 correcciones accionables de los informes recibidos, la clasificación individual de los 108 SA1012 deliberados, los 53 archivos de formato, pruebas focales, verificadores e información de continuidad.

Base exacta: `scavium-netgen-phaseX.impl26.iter6569.4.implementado(1).zip`, SHA 256 `b5139234b857f106670bb11417318d8dab5e35ad9f3ac258dd4746d67d2a80c9`. El mensaje posterior escribió 6564.4; se usa la base 6569.4 efectivamente adjunta y verificada. El paquete anterior de continuidad era documental y **no debe aplicarse antes de este incremental**.

## Qué cambia

- 16 archivos con correcciones puntuales: cuatro U1000 de tests, seis Fatalf, cinco constantes HTTP, dos escapes Unicode equivalentes, un return y una condición redundante.
- 53 archivos de la lista de formato, sin cambios de AST salvo orden/agrupación de imports. Total: 69 archivos Go, 67 tests y dos no test de alcance mínimo.
- Inventario documentado de 108 entradas nil negativas en 66 archivos/71 tests, con hashes, motivos y guardas reales. Ninguna supresión de reglas.
- Runner exacto de 95 tests en nueve paquetes, dos pasadas; nuevos defaults de 600s por test y 600s por compilación.
- Clasificador de fuente y reportes, verificador histórico 6569.5, preimágenes, pruebas de integridad, documentación, reglas y comandos.

No se cambia go.mod/go.sum, migraciones, backend financiero, contratos HTTP vigentes ni configuración operativa. La contabilidad ya aceptada y los journals se conservan.

## Archivos leídos y revisión

Se leyeron los tres informes del operador, reglas/comandos del proyecto, documentación de 6569.4 y continuidad, cada test con SA1012 y sus guardas productivas, los 16 archivos de correcciones, los 53 de formato y los verificadores/runners existentes. El inventario JSON y la auditoría detallan cada ubicación.

La revisión independiente confirma AST esperado en 69/69 archivos y los mismos bytes Unicode. La doble pasada focal, vet, canonicalidad, builds y pruebas Python se documentan en `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.5.log`. La validación del ZIP final sobre una extracción limpia queda en el log externo de entrega, sin modificar retrospectivamente bytes sellados.

## Aplicación una sola vez en DEV

Conservar la base completa 6569.4 y cualquier cambio propio antes de aplicar. Desde el directorio de descargas:

```bash
sha256sum -c scavium-netgen-phaseX.impl26.iter6569.5.incremental.zip.sha256
unzip -o scavium-netgen-phaseX.impl26.iter6569.5.incremental.zip -d "$HOME/scavium"
```

La raíz del ZIP es `scavium-netgen/`; no extraerlo dentro del repositorio de manera que cree otro subdirectorio del mismo nombre. Incluye solamente archivos nuevos o intervenidos; no incluye el proyecto completo.

Validación desde DEV con la toolchain fijada del operador:

```bash
cd "$HOME/scavium/scavium-netgen"
set -o pipefail
(
  set -e
  export PATH="$HOME/sdk/go1.24.13/bin:$HOME/.local/scavium-go-tools/go1.24.13/bin:$PATH"
  export GOTOOLCHAIN=local PYTHONDONTWRITEBYTECODE=1
  go version
  test "$(go env GOVERSION)" = 'go1.24.13'
  GO_BUILD_TIMEOUT=600s GO_TEST_TIMEOUT=600s \
    bash scripts/check-impl26-functional-6569.5.sh
) 2>&1 | tee /tmp/scavium-impl26-6569.5-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado final: %s\n' "$resultado"
```

Esperado: dos pasadas de 95 pruebas principales con todas sus subpruebas, cero FAIL/SKIP Go, guard canónico sin violaciones, builds completados y verificador final PASS con cadena histórica completa. El test de cruce real de filesystems puede declarar SKIP explícito si el equipo no dispone de un segundo filesystem con espacio; la copia independiente y los casos de integridad siguen siendo obligatorios. El log interno debe mostrar que el entorno de entrega sí ejercitó el cruce real.

El presupuesto es por test principal y todos sus subtests, no por el runner entero. Los scripts anteriores conservan sus defaults y hashes; usar el runner/verificador actuales, que reconstruyen los cortes anteriores.

## Auditoría externa: qué resultado esperar

Repetir los reportes habituales con **Staticcheck 2025.1.1/0.6.1 y gopls v0.19.0**, sin actualizar herramientas a latest. Conservar su salida y exit code reales. Después ejecutar:

```bash
python3 scripts/impl26/verify_warnings_6569_5.py \
  --staticcheck-report logs/staticcheck-report.txt \
  --gopls-report logs/gopls-report.txt
```

El resultado esperado no es un archivo vacío: deben permanecer exactamente **108 SA1012 deliberados**, y ningún otro hallazgo. Gopls debería tener 108 únicos y 216 líneas si repite las variantes con/sin darwin. Staticcheck puede seguir devolviendo 1; ese exit no se presenta como 0. El clasificador distingue casos revisados de cualquier diagnóstico nuevo y rechaza reportes incompletos o de otra ubicación.

El modo sin reportes verifica la fuente y señala `analyzer_reports_checked=false`. No sustituye a Staticcheck/gopls. Su ejecución local no permite afirmar una medición nueva de los analizadores del operador.

## Estado y límites

Se cierra la implementación del alcance de limpieza de los informes: 19/19 correcciones, 108/108 clasificados y 53/53 archivos de formato. Queda la aceptación DEV de esta entrega con Go 1.24.13 y la medición externa posterior a aplicar. La implementación local usa el SDK Go 1.23.2 suministrado y las dependencias del ZIP.

Esta entrega no requiere acciones en TESTNET ni cambios de Wallet. Último TESTNET confirmado: 6569.2; APPLY histórico, replay idempotente y POST-APPLY ya PASS. No repetirlos para validar limpieza. X.5 conserva referencia histórica 82%/18%.

# SCAVIUM Faucet — Implementación 26 — Handoff técnico — 6569.6

## Fuente y estado

Base única: ZIP completo 6569.5 del operador, SHA256 `7cc28e424b77a6fda405aa4e4656c341145c83a00b1145bf3a21fefeb8db8f60`. El incremental 6569.6 se aplica una sola vez. Las reparaciones afectan los tests, su preparación y las herramientas de validación. El código productivo existente, las dependencias y las migraciones permanecen idénticos.

La integral real silenciosa terminó con 33 paquetes PASS, 16 sin tests y exit 0, en 285.386 s. Se usó un timeout de 600s por paquete y p=1. La aceptación del ZIP final requiere además la corrida JSON sobre una extracción limpia, documentada en la evidencia externa. Consultar su summary antes de declarar aceptado ese archivo concreto.

## Implementación

- SQLite: 404 aperturas nuevas en 294 archivos, con un helper durable basado en la imagen migrada existente. Se preservan las 749 llamadas originales a Open.
- admin/app/httpapi: 239 aperturas en 180 archivos. El helper compartido genera la imagen vacía una vez, crea una copia independiente para cada fixture y usa el Open real.
- Faucet/CLI: 35 sitios de preparación. El helper central deja de pedir synchronous(OFF). Las rutas explícitas y las reaperturas conservan su comportamiento, sin volver a sembrar la DB.
- Casos históricos: el doble de cancelación implementa la capacidad opcional y controla sus invocaciones; 17 pruebas de campañas reciben financiación mediante la API real y receipts completos; 2 fixtures usan el adaptador RPC actual y 2 reaperturas restauran el DDL.
- Tres lectores SQLite recuperan 10 casos que terminaban en SKIP. Comprueban la guarda activa, siembran filas en su DB privada, restauran el DDL y verifican el rechazo del lector. Nginx real está disponible para su prueba existente.

## Verificación y alcance

La auditoría y la revisión JSON detallan la equivalencia AST, las fuentes fijadas, las pruebas focales, el benchmark controlado y el entorno. El nuevo runner mantiene la ejecución conjunta de los tests de cada paquete. Rechaza filtros efectivos de GOFLAGS, incluidos los persistidos mediante GOENV, además de repeticiones, omisiones, inventarios incompletos, fallos y vencimientos del plazo. Cada subtest observado debe finalizar. Los paquetes sin tests tienen un inventario vacío.

Valores por defecto: TEST_TIMEOUT=1800s por paquete, TEST_PACKAGE_PARALLELISM=1, GO_TEST_TIMEOUT=600s para el guard del runner y GO_BUILD_TIMEOUT=600s para los builds. En Makefile, el guard conserva su propio valor por defecto de 180s. Todos estos presupuestos son finitos. La integral silenciosa del candidato se probó localmente con 600s.

El clasificador 6569.6 fija 168 fuentes y las 108 entradas nil anteriores; solo se desplazó una línea. El archivo `scripts/impl26/focused_go_selection_6569_6.json` conserva la trazabilidad de 95 nombres previos para el clasificador. La integral incluye todos los paquetes y no utiliza esa selección como filtro. Los reportes externos deben regenerarse: un PASS de verificación de fuentes no acredita una ejecución del analizador.

## Reproducción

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


No reutilizar el verificador 6569.5 directamente contra las fuentes modificadas: su inventario es histórico. El verificador 6569.6 restaura las preimágenes y el prefijo de auditoría para ejecutar toda la cadena anterior. No editar los hashes aceptados ni suprimir el replay. Los 6 tests de integridad cubren el manifiesto, el delta, las preimágenes, la auditoría, los symlinks, las copias sin hardlinks y el cruce de filesystems.

## Continuidad

Este corte conserva como último TESTNET confirmado el 6569.2 y no repite APPLY, replay, POST-APPLY, claims ni despliegues. X.5 mantiene 82/18. El siguiente paso es recibir la aceptación DEV de 6569.6 en Go 1.24.13. Ante un fallo posterior, conservar el resumen, el JSON y la pila para analizar la causa. No atribuirlo por defecto a la última iteración ni resolverlo ocultando un test.

La integral acredita la ejecución y los resultados observados, junto con los casos reparados. No se hizo una revisión semántica exhaustiva de todas las intenciones históricas ni una ejecución global con race. Los retornos históricos que ya daban PASS y quedaban fuera del alcance no se redefinieron.

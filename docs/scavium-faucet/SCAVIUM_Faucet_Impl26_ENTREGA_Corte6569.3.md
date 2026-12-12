# SCAVIUM Faucet — Implementación 26 — Entrega correctiva 6569.3

## Base
ZIP completo obligatorio: `scavium-netgen-phaseX.impl26.iter6569.2.implementado.zip`.
SHA256 ZIP base: `f186294a2804a270bfa96ed70699e2bd84e7f9fd915171177ef1e5d74376b82d`.

**NO aplicar sobre 6568.1 o sobre una copia que ya haya incorporado el parche histórico 6568.2.** Este payload es acumulativo sobre 6569.2: conserva las nuevas funciones Wallet, los 75 tests focales de 6569.1 y los presupuestos de compilación de 6569.2.

## Alcance
Siete archivos Go de correcciones selectivas de Staticcheck/gopls, más verificador, runner, auditoría y preimágenes. Ningún ajuste de backend 6569 ni cambio remoto, esquema, API, balance o permisos.

## Aplicación DEV (en la carpeta del ZIP y su .sha256)

```bash
sha256sum -c scavium-netgen-phaseX.impl26.iter6569.3.incremental.zip.sha256
unzip -o scavium-netgen-phaseX.impl26.iter6569.3.incremental.zip -d "$HOME/scavium"
cd "$HOME/scavium/scavium-netgen"
set -o pipefail
(
  set -e
  python3 scripts/impl26/verify_impl26_delivery_6569_3.py --check-cut-6569.3
  GO_BUILD_TIMEOUT=600s GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6569.3.sh
) 2>&1 | tee /tmp/scavium-impl26-6569.3-dev.log
echo "Resultado final: ${PIPESTATUS[0]}"
```

El verificador histórico 6569.2 se ejecuta mediante reconstrucción del árbol anterior efectuada por el nuevo verificador 6569.3. No ejecutar directamente `scripts/check-impl26-functional-6569.2.sh` sobre el árbol modificado: ese runner verifica el sello 6569.2 en el árbol actual, por lo que rechazará justificadamente el apéndice de auditoría 6569.3. Si se desea repetir la selección de 75 pruebas de 6569.1 sobre el código nuevo, invocar directamente su motor focal con el presupuesto existente, o ejecutar el runner anterior sobre un árbol 6569.2 aislado.

### Nuevos informes de análisis en DEV

Utilizar las versiones de herramientas establecidas en el entorno del operador (Go 1.24.13, Staticcheck 2025.1.1/v0.6.1, gopls 0.19.0). Repetir `staticcheck ./...` y `gopls check` de los archivos Go tras la aplicación para cuantificar los avisos restantes en el árbol 6569.3.

## Comportamiento esperado
Dos pasadas de pruebas focalizadas en admin, chain y SQLite; guard canónico; `go vet` de paquetes intervenidos, build Faucet mediante supervisor de 6569.2, pruebas negativas del sello y replay íntegro. Este corte NO necesita despliegue TESTNET por sí solo.

La ejecución local interna no sustituye la aceptación DEV del operador con Go 1.24.13, ni constituye aceptación operacional de reclamos.

# SCAVIUM Faucet · Implementación 26 · Incremental 6571.1
**Base exclusiva:** `scavium-netgen-phaseX.impl26.iter6571.implementado(1).zip`.
**Ámbito:** pruebas SQLite, rendimiento de preparación y robustez SIGKILL. Sin cambios productivos, de migraciones SQL ni de dependencias.

## Causas observadas en DEV (Go 1.24.13)
- `make test` ejecutó `go test ./... -count=1 -p=1 -timeout=1800s`.
- Todos los paquetes excepto `internal/store/sqlite` concluyeron en PASS.
- SQLite informó dos fallos de readiness en pruebas de SIGKILL (`TestBroadcast2929...` y `TestBroadcast2768...`, ambos después de 10 s) y agotó el **tiempo acumulado del paquete** al ejecutar `TestLegacy2857...`. El stack final estaba en `fsync` durante `Store.Close`, no demuestra que esa prueba individual tuviera un bloqueo de 30 minutos.
- Los otros paquetes no justifican nuevas modificaciones.

## Modificaciones
1. Cuatro pruebas SIGKILL (`2712`, `2768`, `2915`, `2929`) preparan únicamente un esquema SQLite vacío mediante `cloneDurableTestSchema6568_1` **antes** de lanzar el proceso hijo. El hijo continúa realizando y confirmando todos los writes, markers, locks y pruebas reales de muerte de proceso.
2. En `2712`, `2768` y `2929` se reutiliza `waitFor2915SignedWindow`: observa salida temprana del hijo, captura su error real, impone un límite de arranque y cosecha el proceso en todos los caminos. Ningún fallo se convierte en éxito.
3. En 11 archivos de pruebas adicionales se sustituyen 14 aperturas **iniciales de bases vacías** por `openFreshDurableTestStore6569_6`. Las aperturas por segunda vez, comparaciones entre handles, escenarios de recuperación, pruebas de migración, corruptelas y guards siguen utilizando la ruta productiva real.
4. El verificador propio del corte comprueba `gofmt` y agrupación estable de imports **antes** del SHA-256, además de reconstruir el corte 6571 original desde preimágenes aisladas.

## Verificadores históricos
Los runners anteriores (`6569.7`, `6571`) sellaban fuentes de su propio corte y no deben ejecutarse directamente sobre fuentes de cortes nuevos. Por ejemplo, el comprobador de advertencias de 6569.7 sigue esperando el SHA antiguo de `internal/app/app.go` y da FAIL legítimo en 6571.1. El nuevo runner **no ejecuta** ese verificador obsoleto sobre el árbol actual: lo valida dentro de la reconstrucción histórica del verificador nuevo.

## Integridad
- El manifiesto de 6571 sigue inalterado; las 15 preimágenes se incluyen bajo `historical-cuts/6571.1/`.
- El prefijo histórico de la auditoría se conserva byte a byte; los nuevos hashes pertenecen al corte 6571.1.
- No se modificaron las 115 migraciones SQL, `go.mod`, `go.sum`, ni fuentes Go productivas.
- No hay side effects remotos, tx, SQLite de DEV/TESTNET ni actualizaciones administrativas.

## Aplicación
Desde el directorio que contiene el ZIP y su `.sha256`:
```bash
sha256sum -c scavium-netgen-phaseX.impl26.iter6571.1.incremental.zip.sha256
unzip -o scavium-netgen-phaseX.impl26.iter6571.1.incremental.zip -d "$HOME/scavium"
```
Validación focal recomendada en DEV:
```bash
cd "$HOME/scavium/scavium-netgen"
set -o pipefail
GO_TEST_TIMEOUT=600s GO_BUILD_TIMEOUT=600s \
  bash scripts/check-impl26-functional-6571.1.sh \
  2>&1 | tee /tmp/scavium-impl26-6571.1-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado focal: %s\n' "$resultado"
```
No ejecutar un runner antiguo (`6571.sh`) sobre un árbol legítimamente modificado: cada corte histórico verifica sus propios bytes. El runner actual es `6571.1.sh`.

**Aceptación integral en DEV, independiente de la focal:**
```bash
cd "$HOME/scavium/scavium-netgen"
set -o pipefail
make test 2>&1 | tee /tmp/scavium-impl26-6571.1-make-test.log
resultado=${PIPESTATUS[0]}
printf 'Resultado make test: %s\n' "$resultado"
```
Esto ejecuta la suite completa, sin omitir pruebas ni reemplazar SQLITE FULL/WAL por configuraciones menos durables. El estado de la aceptación en tu Go 1.24.13 se determinará con el resultado real, no con la validación local Go 1.23.2.

## Evidencia
Consultar `SCAVIUM_Faucet_Impl26_AUDITORIA_SQLITE_Corte6571.1.md` y `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6571.1.log`.

X.5 global: permanece como referencia histórica 82 % completado / 18 % pendiente; esta reparación no modifica el porcentaje funcional.

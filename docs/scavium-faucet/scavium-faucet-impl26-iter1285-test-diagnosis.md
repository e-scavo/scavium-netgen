# SCAVIUM Faucet — Diagnóstico de verificaciones del usuario / corte 1285


## Corte aplicado por el usuario — 1285 (20/11/2026)

**Fuente de verdad nueva:** ZIP COMPLETO adjuntado por el usuario `scavium-netgen-phaseX.impl26.iter1051-1285.zip`, que declara implementación 26 con todos los incrementales 1051–1285 ya aplicados. Su CRC/ZIP comprobado: PASS. `go.mod` declara Go 1.23.2. **No volver a aplicar 1285** ni partir de 1050. Cualquier cambio futuro será diferencial respecto de este ZIP completo aplicado, con numeración **1286 en adelante**. El ZIP de dependencias no forma parte del diferencial.

**Regla de cierre documental solicitada:** el usuario pidió que el ZIP de entrega de este chat se etiquete como incremental 1285; al ser el 1285 ya aplicado, el corte entregado es exclusivamente documental, sin cambios productivos ni reenumeración ficticia. El próximo chat iniciará cambios de implementación en 1286.

### Resultados reales del usuario

El usuario ejecutó `scripts/verify-impl26-all-after1050.sh`, creado manualmente para ejecutar scripts `.sh`, `.py`, `.js` que incluyan `iterNNNN` con NNNN >1050. Resultado reportado en el log aportado: **107 ejecuciones; 65 PASS; 42 FAIL; 0 SKIP**. No afirmar PASS general. El script invoca Python directamente sin argumentos y ejecuta certificadores que requieren archivos temporales de otra sesión; no es un verificador end-to-end autosuficiente.

Causas observadas en el log:
- Muchos FAIL: `go: could not create module cache: mkdir /mnt/data: permission denied` o `mkdir /mnt/data` (portabilidad del entorno).
- Otros FAIL: `usage` de scripts Python con argumentos requeridos (`attest-impl26-iter1231.py`, `test-attest-impl26-iter1234.py`, `attest-impl26-iter1244-sqlite-contracts.py`, etc.).
- Otros FAIL: faltan `tests.txt`, `shard-XX.regex`, inventarios JSON y rutas temporales `/mnt/data/scavium-...` (evidencia histórica no incluida en el repositorio).
- **Dos FAIL no resueltos y no atribuibles sin prueba al entorno:** `verify-impl26-iter1204.sh` / `TestCampaign1202AuthorizedClaimSIGKILLDuringSQLiteWriteThenRecover` y `verify-impl26-iter1209.sh` / `TestCampaign1205StaleKilledWriterCannotResolveAuthorizedClaim`: `writer never reached uncommitted checkpoint`. Repetir focalizados, sin silenciar fallos, y estudiar temporización/checkpoint del proceso.
- Los scripts JavaScript `test-impl26-iter1277-admin-decimals.js` y `test-impl26-iter1282-admin-invalid-decimals.js` PASS.

El usuario indicó que luego ejecutó un `go test` general y un `-race`, pero **no aparecen sus salidas finales verificables en el archivo de log aportado**; su estado en este corte es **pendiente de corroborar**. La certificación histórica SQLite 893/893 con `-race` corresponde a una revisión anterior (1269), NO se debe extrapolar automáticamente al ZIP aplicado 1285.


## Script de recorrido

`verify-impl26-all-after1050.sh` descubre scripts por `iterNNNN` y ejecuta cada `.sh`, `.py` o `.js` sin conocer sus argumentos ni prerequisitos; esto explica fallos de uso de Python y de artefactos temporales. Se recomienda no cambiarlo a `set -e` sin preservar resumen, y no marcar errores como PASS; crear un runner reproducible que filtre por prerequisitos y registre `NOT_RUN` de forma explícita.

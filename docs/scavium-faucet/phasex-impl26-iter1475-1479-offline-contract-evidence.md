# SCAVIUM Faucet impl26 — iter1475–1479: evidencia offline transversal

Base: ZIP completo 1471 más incremental diferencial 1474. Implementación 26 inmutable.

## Pasadas internas

- 1475: PX2.1, autenticación Bearer de administración; tres pruebas HTTP explícitas (credencial ausente, incorrecta, configuración deshabilitada).
- 1476: PX3.4, catálogo público de tokens y alias Wallet; dos pruebas HTTP.
- 1477: PX4.5, rollback de registro y auditoría SQLite; una prueba de persistencia.
- 1478: PX5.4, atomicidad de auditoría de campañas Owner en creación, actualización y deshabilitación; una prueba SQLite.
- 1479: PX6.4, rollback de ciclo de vida de campañas y tokens; dos pruebas SQLite. Se amplía el verificador de mapeos, sin modificar los testigos históricos.

El test de integridad de 1474 se ajustó para exigir **al menos** sus 15 mapeos históricos, en lugar de bloquear extensiones futuras. El nuevo test exige exactamente 20 y verifica firmas Go existentes en archivos *_test.go. La atestación ejecuta realmente los tests seleccionados, no certifica la aplicación completa.

## Pruebas reales en entorno aislado

Go 1.23.2; ZIP `scavium-go123-dependencies-impl26-v2.zip` accesible y restaurado en caché local. `GOPATH=/mnt/data/go123offline GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.

- `bash scripts/verify-impl26-iter1479-offline-coverage.sh`: PASS.
- `python3 scripts/verify-impl26-iter1461-contract-evidence.py --output ...`: PASS, 20 testigos individuales, 0 certificaciones completas.
- `go test -count=1 -timeout=900s` para `internal/httpapi`, `internal/admin`, `internal/config`, `internal/faucet`: PASS.
- `go test -race` para tres paquetes: **NO CONCLUYÓ** dentro del tiempo de ejecución de la herramienta. No informar PASS ni FAIL funcional.
- Aceptación offline completa 1396 sobre este incremental: PENDIENTE. El usuario confirmó PASS de 1396 sobre 1471.

## Pendientes

26/46 contratos sin testigo individual; 0/46 certificados integralmente. X.1 documental, UI real de administración, EVM real/controlado, finality/reorg y aceptación integral siguen pendientes. La cifra global 82%/18% es estimación histórica, no un cálculo nuevo a partir de los testigos.

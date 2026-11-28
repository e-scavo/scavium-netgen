# SCAVIUM Faucet — Implementación 26 — Corte 3612

## Estado y contrato
- Base **aplicada por usuario**: 3603 (ZIP integral recibido).
- Incremental correctivo: 3604–3612, **solo archivos modificados**, aplicar encima de 3603.
- No afirmar que 3612 está aplicado o validado externamente hasta recibir los resultados.
- Go 1.23.2 linux/amd64, dependencias offline `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Entorno local con GOPROXY=file:///.../cache/download, GOSUMDB=off, GOTOOLCHAIN=local.
- No ejecutar suites completas ni `-race` general durante iteraciones internas; el usuario las corre al aplicar el incremental.
- Conservar la denominación Implementación 26, auditoría estática y documentación de continuidad. Evitar microentregas; acumular varios cierres y distinguir test de producción.

## Diagnóstico de logs 3603
- `go test ./... -timeout=1800s`: FAIL, 11 tests Faucet y 9 SQLite.
- `go test -race ./... -timeout=1800s`: FAIL por regresiones y timeout 1800s, no DATA RACE explícito detectado en registros.
- `go vet ./...`: PASS.
- `sqlite-repeat.log`: vacío, exit 1, no se puede certificar.
- Se corrigieron expectativas y fixtures de pruebas (reloj fijo histórico, relojes futuros, timestamps no canónicos, release de lease perdido, header incoherente, identidad y diagnóstico de destinatario, inspección de filas corruptas). **No se cambió código productivo**.
- Focal SQLite 9 grupos PASS ×5, servicio PersistentReadService PASS ×2, vet focal PASS.

## Pendientes
- El usuario debe aplicar 3604–3612 y ejecutar suite general, race, vet y SQLite x3 para confirmar corrección integral.
- PX1.3 aceptación integral; PX6.1 RPC externo/finality/reorg; PX1.1/PX1.2 evidencia semántica; X.5 independiente; 46 E2E externos; verificación de idempotencia/concurrencia a escala.
- Porcentaje global **82% histórico / 18% pendiente** (sin recalibración); X.5 no verificable; E2E externos 0/46.
- Próxima tarea: analizar nuevos logs, corregir cualquier remanente; si pasan, fijar 3612 como base validada y preparar prompt de continuidad del próximo chat.

Solicitar resultados de las pruebas generales tras aplicar el parche correctivo.

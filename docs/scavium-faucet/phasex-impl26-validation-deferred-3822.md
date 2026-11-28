# Implementacion 26 - validacion diferida (iter3822)

Acuerdo del 2026-11-28: las suites SQLite integral y `go test -race` general quedan diferidas para el entorno local del usuario. No bloquear implementacion funcional por limites de tiempo del entorno de trabajo.

## Reglas de continuidad

- Ejecutar pruebas focales y `go vet` de paquetes modificados cuando sea posible.
- NO declarar SQLite integral, Go general ni race general como PASS sin evidencia terminal verificable.
- NO convertir el diferimiento en aprobacion de PX1.3, PX6.1 o de los 46 E2E.
- No ejecutar blockchain, wallet ni fondos reales sin autorizacion expresa.
- Entregar incrementales acumulativos desde la base aplicada 3616; no solicitar aplicacion antes de cierre funcional general.

## Validacion local pendiente

En el entorno del usuario, despues de decidir aplicar un incremental cerrado:

```sh
# Desde la raiz del repositorio, con toolchain y dependencias disponibles:
go test ./cmd/scavium-faucet/internal/store/sqlite -count=1 -timeout=30m
go test -race ./cmd/scavium-faucet/internal/store/sqlite -count=1 -timeout=45m
go test ./... -count=1 -timeout=30m
go test -race ./... -count=1 -timeout=45m
```

Conservar stdout, stderr, exit code y version de Go; no interpretar timeout como PASS.

## Pendientes funcionales independientes

- PX1.1/PX1.2: criterios semanticos y aceptacion integrada.
- PX1.3: aceptacion funcional de contabilidad historica y continuidad/lease; politica historica documentada, sin reconstruccion retroactiva de aprobaciones inexistentes.
- PX6.1: circuito RPC->journal->ACK entre procesos, interrupciones internas de Commit, reconciliacion, finality/reorg; escenarios de nodo externo aun no certificados.
- X.5: medicion y certificacion individual pendientes.
- Contratos externos: 0/46 E2E formalmente certificados.

Estimacion historica: 82% global, 18% pendiente. X.5 sin porcentaje verificable.

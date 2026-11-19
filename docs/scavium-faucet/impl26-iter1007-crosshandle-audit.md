# Implementacion 26 - iteracion 1007: regresiones cross-handle

Base: ZIP completo iter1004; incremental acumulativo 1005-1007, aun no recomendado para aplicar.

## Cambios comprobados

- Nuevas regresiones SQLite con dos conexiones independientes al mismo archivo: rechazo de adquisicion mientras el lease esta vivo; renovacion de token valido sin cambiar generacion; transferencia tras liberacion; rechazo de renovacion y liberacion de token obsoleto; comprobacion de autoridad del sucesor.
- Regresion adicional: contexto cancelado no puede renovar ni liberar un lease adquirido desde otra conexion.
- No se ha modificado codigo productivo: las rutas examinadas ya rechazaban los escenarios reproducidos. No atribuir una correccion de runtime a estas pruebas.

## Evidencia local

- Go 1.23.2; dependencias extraidas del ZIP offline; GOPROXY=off y GOSUMDB=off en la repeticion.
- `go test -count=1 -timeout 240s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence100[567]'`: PASS.
- `go test -count=5 -timeout 600s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence100[567]|TestReconciliationFence795'`: PASS (20.359s).
- `go test -race -count=2 -timeout 900s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence100[567]'`: INTERRUMPIDO por limite externo de ejecucion durante compilacion/ejecucion; no atribuir PASS.
- Suite global y EVM real: NO EJECUTADAS. EVM real diferida por decision del usuario.

## Pendiente prioritario

Probar el heartbeat de reconciliacion real con contencion y cancelacion mientras un cliente RPC esta bloqueado, verificar que no hay escrituras sin fence ni doble payout. Continuar matriz X.1-X.7, especialmente X.7 y finality; realizar tests globales y race. No aumentar porcentajes por cobertura adicional solamente.

# Implementacion 26 - Iteraciones 951-952 - aceptacion parcial

Base: ZIP completo 945 + incremental acumulativo 950. Este paquete 952 es acumulativo desde 945 (incluye 946-950).

## Cambios
- 951: regresion de un intento firmado durable atravesando desconexion RPC, recibo huerfano y ChainID incorrecto con reaperturas SQLite independientes; seis sucesores finales y comprobacion de prueba unica.
- 952: regresion de confirmacion durable seguida de ocho sucesores obsoletos con RPC no disponible, sin rebroadcast ni segunda confirmacion.
- Verificador acumulativo 952 y auditoria actualizada.

## Evidencia
- PASS local: `bash scripts/verify-impl26-iter952.sh` (10 repeticiones de 944, 946-952 y `go vet` del paquete SQLite).
- PASS local: `go test -race -count=2 ... -run '^TestSender(951|952)'`.
- PENDIENTE: `go test -count=1 -timeout 300s ./...` iniciado, pero interrumpido por limite de tiempo del ejecutor; NO se declara PASS.
- PENDIENTE: E2E con nodo EVM real, reservado para el cierre de implementaciones segun decision del usuario.

## Limitaciones
No se modifico codigo productivo: estas dos iteraciones fortalecen cobertura de regresion y no prueban aceptacion por nodo EVM. Mantener porcentajes historicos PhaseX 82% (18% pendiente), X.5 97% (3% pendiente), journal 97%, concurrencia 96%, reorg/finality 95%. Son estimaciones, no certificaciones.

## Proxima tarea
Auditar transiciones productivas, contratos X.1-X.7 y autoridad X.7; reproducir defectos y corregirlos con pruebas. No aplicar este ZIP aun: seguir acumulando hasta un bloque productivo mas amplio.

# SCAVIUM Faucet Implementacion 26 - corte 2628

Base: ZIP acumulativo 2405-2625. Nuevo ZIP acumulativo 2405-2628, repositorio completo.

## Implementaciones efectivas

- 2626: `PrepareSignedTransaction` distingue ausencia de reserva `sending` de la version historica 0, rechazando antes de escribir journal.
- 2627: validacion explicita de versiones soportadas 0 y 1; version 0 conserva compatibilidad, version 1 mantiene binding economico firmado.
- 2628: prueba focalizada de ausencia de reserva y compatibilidad legacy, y verificacion de regresiones.

## Pruebas puntuales

Go 1.23.2, GOMODCACHE offline, GOPROXY=off, GOTOOLCHAIN=local. Pruebas focalizadas de reserva/version/commit SIGKILL en tres repeticiones: PASS. Pruebas focalizadas -race: PASS. go vet SQLite: PASS. No se ejecutaron suites generales.

## Proxima tarea prioritaria

1. Circuito multiproceso RPC -> journal -> ACK: identificar un fallo reproducible entre procesos y corregirlo, no continuar solamente con microvalidaciones.
2. Politica operativa segura para reservas historicas version 0 (sin reinterpretar version 1).
3. Finality/reorg y PX1.1/PX1.2/PX1.3/PX6.1.
4. Certificacion E2E 46 contratos despues del cierre funcional; suites generales en entorno local del usuario al aplicar.

Estado conservador: 82% implementado, 18% pendiente, 0/46 certificados. NO aplicar todavia.

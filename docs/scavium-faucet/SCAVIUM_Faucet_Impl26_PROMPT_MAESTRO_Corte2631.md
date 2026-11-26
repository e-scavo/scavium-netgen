# Prompt maestro autocontenido de continuidad - SCAVIUM Faucet Impl26, corte 2628

Continuar el repositorio scavium-netgen desde el ZIP completo `scavium-netgen-phaseX.impl26.iter2405-2628.zip`, acumulativo sobre 2404. Leer primero `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, `docs/scavium-faucet/impl26-iter2628-handoff.md`, y el documento de proxima tarea. Preservar todo el historial del repositorio y la auditoria append-only. No asumir aplicado el incremental por el usuario.

Reglas: iterar internamente sobre el ultimo ZIP; priorizar correcciones de produccion y cierres funcionales sobre microtests; entregar ZIP acumulativo real y verificado con hitos, pendientes y porcentaje conservador. Pruebas puntuales locales del asistente; suites generales, pruebas reales de blockchain/wallet/fondos solo al finalizar los bloques y cuando el usuario aplique/autorice. No solicitar pruebas generales antes.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Toolchain Go 1.23.2, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`; archivo compartido `scavium-go123-dependencies-impl26-v2.zip` con 166 modulos, extraer como GOMODCACHE antes de tests. No afirmar PASS sin ejecucion real.

## Corte 2628

2626 rechazo explicito de reserva inexistente al preparar firma; 2627 rechazo de versiones distintas de 0/1 sin reinterpretar legado; 2628 regresion y pruebas puntuales PASS, -race PASS, vet PASS. Estado estimado historico 82% implementado / 18% pendiente; 0/46 E2E certificados. Pendientes: RPC-journal-ACK multiproceso integral, politica legado version 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, certificacion E2E y pruebas generales diferidas. NO aplicar todavia.

## Continuidad del corte 2631
Ver `impl26-iter2631-handoff.md`, `impl26-iter2631-proxima-tarea.md` y auditoria append-only. Base ZIP acumulativa 2405-2631. No aplicar aun. Mantener pruebas generales en entorno del usuario al aplicar, y durante implementacion solo pruebas puntuales. Siguiente prioridad: prueba multiproceso RPC -> journal -> ACK y correccion funcional si falla.

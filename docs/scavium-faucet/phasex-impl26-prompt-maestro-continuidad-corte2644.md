# Prompt maestro de continuidad — SCAVIUM Faucet Impl26, corte 2644

Continuar el proyecto `scavium-netgen` desde el ZIP acumulativo 2405–2644. Leer antes los documentos maestros previos del repositorio, `phasex-impl26-static-implementation-audit.md` (append-only) y el handoff corte2644. No borrar el historial ni reiniciar la numeración.

Entorno: Go 1.23.2, `GOTOOLCHAIN=local`, dependencias offline `scavium-go123-dependencies-impl26-v2.zip` (166 módulos), `GOPROXY=off`, `GOSUMDB=off`.

Contrato: iterar internamente varias veces, implementar correcciones reales, generar ZIP acumulativo, registrar pruebas puntuales reales y fallos, hitos, pendientes y porcentaje fundamentado. No solicitar ni ejecutar suites generales hasta que el usuario aplique en su entorno local. No realizar pruebas reales blockchain, wallet o fondos sin completar bloques y autorización. No inventar PASS ni certificación E2E.

Corte 2644: nueva barrera de recuperación canónica tras reserva y antes de Send, regresiones focalizadas PASS. Pendientes prioritarios: fencing durable multiproceso RPC→journal→ACK, recuperación ante SIGKILL sin retransmisión, política de reservas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E. Estimación histórica 82/18; no aplicar todavía.

# SCAVIUM Faucet Impl26 — HANDOFF Corte2433

Use the complete master prompt and handoff from Corte2431 in this repository as the governing context. This document is a cumulative continuation addendum, not a replacement for those instructions.

Applied base 2404; ZIP cumulative 2405–2433, only changed/new files, directly overlay on 2404. Prior user requested multiple internal passes and explicitly no live blockchain/wallet/funds tests until implementation is complete.

2432: existing multiprocess ACK recovery test now uses production `TestAck2304CheckpointChild` instead of synthetic `TestAck2298WriteBoundaryChild`, and covers four checkpoints including `precommit`.
2433: independent WAL reader confirms no partial committed state before writer SIGKILL. Writer SIGKILL, independent contender rejection, successor recovery and replay rejection remain enforced by existing test.

Evidence: targeted 2432 PASS; five repeated 2433 runs PASS; related 2301 and 2304 PASS; SQLite go vet PASS. `-race` attempted, timed out; not certified. No global suite. No production code modified in these two iterations.

Outstanding: real commit syscall boundary, broader multiprocess journal/ACK and RPC fencing, reorg/finality, PX1.1 PX1.2 PX1.3 PX6.1 witnesses, 46 formal contract certifications. Historical estimate 82%/18%. No new functional production block certified.

Offline Go 1.23.2 dependencies: shared `scavium-go123-dependencies-impl26-v2.zip` (166 modules); use GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local. See Corte2404 master prompt for full environment contract.


## Continuidad adicional: corte 2434 (2026-11-25)

- Base aplicable: 2404; acumulativo 2405–2434.
- Iter2434 instrumenta un checkpoint de prueba posterior a `Store.Ack` commit y extiende la regresión multiproceso para verificar atomicidad de estado y rechazo de replay tras SIGKILL antes de devolver éxito.
- PASS: cinco repeticiones normales del escenario multiproceso y regresión SIGKILL 2304. Intento `-race` no finalizó (timeout de compilación); suites SQLite/global pendientes. No afirmar certificación integral.
- Próximo objetivo 2435+: validar race y suites por particiones, evaluar interrupciones internas reales de commit sin alterar atomicidad, completar recuperación RPC/journal/ACK/finality, testigos PX1.1/PX1.2/PX1.3/PX6.1 y certificación 46 contratos.
- Mantener pruebas blockchain/Wallet/fondos suspendidas hasta cierre y autorización.


## Corte 2436 — continuidad acumulativa (2026-11-25)

Base aplicable: incremental 2404. El ZIP acumulativo 2436 incluye 2405–2436; no aplicar intermedios. Último hito: cuatro replays concurrentes en procesos independientes tras ACK duradero, más comprobación de identidad hash firmada después de recuperación. Regresión focalizada PASS, diez repeticiones normales PASS, go vet SQLite PASS; `-race` intentado pero timeout (NO PASS), suite global pendiente. No se modifica código de producción en 2435–2436. Porcentaje histórico 82% implementado / 18% pendiente, sin incremento certificado.

Próxima tarea 2437: continuar recuperación real durante commit y fencing RPC/journal/ACK, reorg/finalidad, testigos PX1.1/PX1.2/PX1.3/PX6.1 y certificación de 46 contratos. No ejecutar pruebas reales de blockchain, Wallet ni fondos hasta completar pendientes y autorización del usuario. Preservar auditoría append-only, Go 1.23.2 y 166 módulos offline, pruebas focalizadas, ZIP diferencial acumulativo sobre 2404.

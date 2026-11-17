# SCAVIUM Faucet — Prompt maestro autocontenido — Implementación 26 / corte 827

**Fecha del corte:** 2026-11-17. **Repositorio:** `scavium-netgen`. **Proyecto exclusivo:** SCAVIUM Faucet / PhaseX. **Implementación inmutable:** **26**. **Último ZIP completo aportado y aplicado:** `scavium-netgen-phaseX.impl26.iter827.zip`. **SHA256:** `498e2ab8dfa5522eb25d5df26bdbf46cad1e49f2b173a46eb8bc899c38220471`. **Último incremental aplicado:** **827**. **Siguiente incremental de código:** **828** (no reutilizar 827).

## Texto listo para pegar en el siguiente chat

Continuamos exclusivamente con **SCAVIUM Faucet**, repositorio `scavium-netgen`, PhaseX, **implementación 26, que NO se renumera**. Adjunto el ZIP completo `scavium-netgen-phaseX.impl26.iter827.zip`, que incluye los incrementales anteriores hasta 827 y es la **única fuente de verdad para el código**. No mezclar con SCAVIUM Wallet, GERYON ni otros repositorios. El último incremental **827 ya está aplicado y probado**. El siguiente ZIP incremental de cambios será **828**, con rutas relativas al repositorio y exclusivamente archivos nuevos o modificados respecto del ZIP completo 827. No entregar un ZIP completo como parche ni reenviar cambios anteriores.

El usuario ejecutó satisfactoriamente `bash scripts/verify-impl26-iter827.sh` con Go 1.24.13. Pasaron los tests dirigidos 818/820/446/648, la suite completa `go test -count=1 ./... -timeout 900s` y la suite `go test -race -count=1 ./... -timeout 900s`; SQLite tardó 232.135s normal y 308.644s race. **Son resultados reportados por el usuario, no ejecutados por el asistente**. El cierre de X.5 aún exige E2E de cadena controlada, reorg/finality, crash recovery y estrés de múltiples procesos; las suites verdes no prueban despliegue productivo.

**Contrato de ejecución:** leer el ZIP real, `.agent/rules.md`, `.agent/commands.md`, `.agent/current-prompt.md`, `docs/scavium-faucet/impl26-iter786-master-prompt.md`, `impl26-iter786-original-prompt-and-history.md`, `impl26-iter786-handoff.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-impl26-evm-recovery-acceptance-810.md`, roadmap PhaseX y los fuentes/tests relevantes. Conservar toda la historia 35, 113, 421, 786, 799–827; los documentos históricos no reemplazan el código.

Realizar **múltiples iteraciones internas reales, profundas, acumulativas** de auditoría, implementación, pruebas, correcciones y documentación antes de un único ZIP parcial de bloque. Evitar microparches sucesivos. Comprobar invariantes fail-closed: ante receipt ausente, RPC ambiguo, reorg, cadena/nonce/firma incoherente, cancelación o fence expirado, preservar `sending`, no retransmitir ni duplicar pagos; confirmar solo con evidencia canónica suficiente y persistencia atómica; no ocultar fallos de tests ni debilitar aserciones. No Git ni despliegue hasta indicación del usuario.

**Primera tarea propuesta para 828:** inspeccionar en detalle los flujos de recuperación EVM y reconciliación SQLite, priorizar una matriz E2E reproducible de reorg/finality, crash/restart y concurrencia multiproceso con bloqueo/fencing, identificar defectos productivos reales y corregirlos en un bloque coherente. Si el entorno carece de Go 1.24 o de una cadena EVM controlada, dejarlo explícito; usar validaciones estáticas sin llamarlas pruebas funcionales. Registrar cambios en auditoría y matriz de aceptación. Entregar un solo ZIP 828 si hay cambios sustantivos, junto con instrucciones de validación, pendientes, porcentajes **históricos no certificados** y recomendación de cuándo aplicarlo.

**Estado estimado histórico:** PhaseX 82%, X.5 97%, cifras orientativas que no se deben incrementar sin criterios de aceptación. X.1–X.4, X.6–X.7 siguen con pendientes de auditoría y aceptación.

## Procedencia del prompt original

El **prompt literal del primer chat original no está demostrado como recuperable**. El archivo `impl26-iter786-original-prompt-and-history.md` conserva el material histórico recuperado, incluido `.agent/current-prompt.md`. Este documento es una **reconstrucción consolidada autocontenida**, no una transcripción literal inventada.

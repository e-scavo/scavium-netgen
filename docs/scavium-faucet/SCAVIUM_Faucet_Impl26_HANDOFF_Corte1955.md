# SCAVIUM Faucet — HANDOFF / CONTINUIDAD — Implementación 26 / corte 1955

## Corte consolidado 1955 — 22 de noviembre de 2026

- Proyecto único: **SCAVIUM Faucet / PhaseX**, repo `scavium-netgen`, **implementación 26 inmutable**.
- **Base completa aplicada por el usuario:** `scavium-netgen-phaseX.impl26.iter1953-1955.zip`, que contiene el código completo actualizado a 1955; **NO** aplicar encima otra vez los diferenciales 1802–1952 ni 1953–1955.
- ZIP completo verificado por CRC, SHA-256: `72ba19fca30b985af85f0872c73cb7179d673a38c8aebaca686f0f29ac2bf59a`. Priorizar este ZIP real sobre cualquier relato o archivo antiguo.
- **Siguiente iteración: 1956**. Diferenciales futuros: **solo archivos nuevos o modificados contra la base completa 1955**, acumulando internamente iteraciones 1956–N hasta una entrega sustantiva.
- **Resultados aportados por el usuario tras aplicar 1955:** `go test -count=1 -timeout=900s ./...` **PASS** (SQLite 270.463 s); `go test -race -count=1 -timeout=900s ./...` **PASS** (SQLite 675.985 s); verificador 1942–1946 multiproceso **PASS** (7 pruebas); verificador 1947–1952 recuperación integrada **PASS** (seis grupos). Los cuatro logs se recibieron y revisaron. No atribuir estas ejecuciones al entorno local del asistente.
- **Antecedente:** la base 1952 tenía FAIL en SQLite normal/race por lectura incompleta de `prepared_at` en journal firmado. Iteraciones **1953–1955** repararon lookup directo y watcher/terminal, agregaron regresión de paridad y actualizaron expectativa del test de cronología; ahora las suites generales aportadas por el usuario pasan. No debilitar controles fail-closed.
- **Estimación histórica:** 82% implementado / 18% pendiente, no es certificación. Inventario previo: 46 contratos, 42 testigos offline individuales, **0/46 certificados formalmente E2E**; testigos PX1.1, PX1.2, PX1.3, PX6.1 faltantes, sujeto a auditoría del inventario actual. No inferir que un PASS general equivale a cierre contractual.
- No ejecutar blockchain real, Wallet real, despliegues, Git remoto ni transacciones sin autorización. Preservar invariantes de no doble payout, lease/fencing, journal firmado, recuperación, idempotencia, finality/reorg, autoridad X.7 y seguridad fail-closed.

## Entorno Go 1.23.2 y dependencias offline del proyecto

**Regla adicional obligatoria; no sustituye ninguna instrucción histórica.** Archivo de Fuentes compartidas: `scavium-go123-dependencies-impl26-v2.zip`, inventario de **166 módulos Go** con metadatos de resolución y archivos `.mod` históricos. En el chat de corte 1955 se verificó acceso a los bytes e integridad CRC del ZIP; el próximo chat debe volver a comprobar su disponibilidad efectiva, no inferirla de que figure en Fuentes.

1. Buscar **primero** el ZIP entre las Fuentes compartidas de SCAVIUM Faucet.
2. Verificar acceso real a bytes, CRC y extracción completa; no asumir acceso por mera presencia del nombre.
3. Restaurar dependencias mediante **proxy local de módulos** desde el ZIP (por ejemplo `GOPROXY=file:///ruta/cache/download GOSUMDB=off GOTOOLCHAIN=local go mod download`, ajustando a su estructura real). Después, ejecutar pruebas con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` y `GOMODCACHE` local restaurado. No utilizar Internet.
4. Si no se puede acceder a los bytes o faltan módulos, solicitar al usuario adjuntar el ZIP antes de intentar pruebas dependientes de ellos.
5. Mantener compatibilidad con **Go 1.23.2**; no actualizar `go.mod`, `go.sum` ni dependencias innecesariamente.
6. Mantener ZIP de dependencias **separado** de ZIPs incrementales de código.
7. No regenerar ni volver a pedir los 166 módulos si el archivo compartido es accesible y funciona.
8. Registrar origen, comando y resultado real de pruebas: **PASS, FAIL, PENDIENTE o INTERRUMPIDO**; distinguir ejecución del usuario y del asistente.

SHA-256 del archivo compartido verificado en el corte 1955: `2925384283ad823285e852fc77208f7d8fd38e3274f04cce38700b7cf0d4d4c7`. No incluirlo en los incrementales.

## Evidencia y alcance

| Evidencia | Resultado | Origen |
|---|---|---|
| `go test -count=1 -timeout=900s ./...` | PASS, SQLite 270.463 s | `go-test(1).log` del usuario |
| `go test -race -count=1 -timeout=900s ./...` | PASS, SQLite 675.985 s | `go-test-race(1).log` del usuario |
| `verify-impl26-iter1942-1946-multiprocess.sh` | PASS, 7 pruebas | `multiprocess(1).log` del usuario |
| `verify-impl26-iter1947-1952-recovery-integrated.sh` | PASS, 6 grupos | `recovery-integrated(1).log` del usuario |
| ZIP completo 1955 | CRC PASS | inspección local de ZIP |
| ZIP dependencias offline | CRC PASS | inspección local de ZIP |
| Verificador global `verify-impl26-all-after1050.sh` en esta entrega | PENDIENTE / no aportado | — |
| Certificación contractual E2E X.1–X.7 | PENDIENTE | — |
| Blockchain real / Wallet real / testnet | PENDIENTE | — |

Los PASS son de **los logs aportados por el usuario**, no pruebas ejecutadas nuevamente en este handoff. Las regresiones SQLite de 1952 desaparecieron tras aplicar 1953–1955. El resultado global es PASS, no una declaración de completitud funcional.

## Documentos y archivos que debe consultar el próximo chat

- ZIP completo de código 1955 indicado arriba, prioridad absoluta.
- `.agent/rules.md`, `.agent/commands.md`, `.agent/current-prompt.md` (este último es un prompt operativo antiguo; **no** reemplaza el maestro PhaseX).
- `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte1801.md`, `SCAVIUM_Faucet_Impl26_HANDOFF_Corte1801.md`.
- `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` (registro histórico acumulado; revisar sus últimas entradas 1953–1955).
- `docs/scavium-faucet/phasex-impl26-iter1953-1955-sqlite-signed-journal-regression.md`.
- Matriz de aceptación `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, roadmap PhaseX, especificación X.7 y scripts de aceptación 1576/1722/1726.
- El presente prompt maestro 1955 y el archivo `SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte1955.md`.

## Cómo continuar y qué no repetir

La base 1955 está **aplicada y validada**; no volver a aplicar el ZIP correctivo 1953–1955. El próximo incremental inicia en **1956**. No confundir código instalado con 82% de certificación: la estimación histórica es 82/18, mientras que los 46 contratos siguen sin certificación formal E2E. Mantener la disciplina de iteraciones internas acumulativas, sin cambiar de implementación ni mezclar proyectos.

## Próxima tarea concreta: iteración 1956+

1. Verificar ZIP completo 1955, reglas `.agent/rules.md`, `.agent/commands.md`, auditoría estática y matrices contractuales. Releer `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte1801.md`, handoff 1801 y documentación 1953–1955. **No empezar por repetir sin propósito 28 pruebas ya existentes**.
2. Reconciliar inventario de 46 contratos con testigos reales; priorizar **PX1.1, PX1.2, PX1.3, PX6.1**, documentar qué requisito exacto falta y si puede certificarse offline. No inventar testigos.
3. Cerrar un bloque funcional completo, no solo pruebas: recuperación multiproceso con SQLite real, lease/fencing/journal firmado y no doble payout, o un defecto de producción demostrado en esa ruta. Incorporar SIGKILL/commit/broadcast/restart y regresiones adversariales si faltan, sin duplicar escenarios cubiertos.
4. En paralelo o siguientes hitos: finality/reorg y sucesor canónico; autoridad on-chain X.7 (separar offline de RPC real); paridad SQLite/in-memory de `UpdatedAt` sin alterar cronología durable; trazabilidad X.1–X.7 y OpenAPI/frontend/config.
5. **Iterar internamente varias veces** en el mismo árbol, documentar cada hito con cambio productivo, test, fallo corregido y estado. Si un test falla, investigar y corregir antes de empaquetar. Evitar entregas que solo reagrupen pruebas existentes cuando hay implementación pendiente.
6. Validar suites focalizadas, `go test ./...`, `go test -race ./...` cuando el entorno permita; conservar estados precisos y logs. Preparar un solo ZIP diferencial **1956–N**, solo intervenidos/nuevos, con auditoría estática y handoff actualizados; verificar CRC/SHA256; indicar **APLICAR/NO APLICAR** y porcentaje fundamentado.

**No ejecutar automáticamente una iteración sin solicitud del usuario en el chat nuevo**: primero confirmar acceso a ZIP completo y fuentes; una vez pedido continuar, proceder con código y pruebas reales sin preguntas innecesarias.

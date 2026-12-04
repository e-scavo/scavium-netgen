# SCAVIUM Faucet — Implementación 26 — Política permanente de cierre de hitos

**Vigencia: desde el corte documental 6428 (2026-12-04).** Este documento es normativo para la continuidad del proyecto, inclusive después de cambiar de conversación. Reproduce el acuerdo explícito del usuario: **primero terminar los hitos funcionales generales; después profundizar el hardening no bloqueante**, sin abandonar las protecciones existentes ni los errores que impidan el funcionamiento seguro.

## 1. Orden de prioridad obligatorio

1. **Cerrar capacidades funcionales completas:** integrar código y componentes, pruebas focalizadas y procedimiento operativo; priorizar trabajos que eliminen un pendiente de PX1, PX5.1–PX5.5, PX6.1 o transversales.
2. **Resolver bloqueantes de seguridad o correctitud:** nunca permitir pagos duplicados, rebroadcast ambiguo, saltarse fences, aceptar recibos sin vinculación o violar confianza proxy/XFF para cumplir una fecha.
3. **Preparar validación real de forma controlada:** dejar procedimiento, preflight y criterios de aceptación; el usuario ejecutará pruebas sobre SQLite, RPC, infraestructura, custodios y Flutter cuando sea conveniente. Estas dependencias NO bloquean otras tareas autónomas.
4. **Postergar el hardening marginal:** nuevos tests de drift/casos límite, afinamientos y auditorías profundas que no desbloquean un cierre deben quedar en una lista explícita para la fase posterior. No regresar automáticamente a ellos porque exista un caso límite hipotético.

**Excepción:** un defecto crítico descubierto durante un hito se corrige con test focal y regresión antes de seguir; no se pospone la seguridad imprescindible.

## 2. Criterio de terminación y orden de implementación

- Priorizar un flujo operativo de extremo a extremo (con adaptadores reales o simuladores focales), no una serie indefinida de subcontroles de un mismo módulo.
- Distinguir **capacidad implementada localmente**, **integración local verificada**, **validación operativa real pendiente** y **hito general cerrado**. No llamar cerrado a un hito mientras le falten requisitos esenciales o evidencia real acordada.
- Para cada hito informar: estado previo y actual, código concreto faltante, integración faltante, validación externa pendiente, bloqueos y próximo paso autónomo.
- Si un bloque depende de Flutter ausente, infraestructura, hardware o RPC EVM real, registrarlo y continuar con otra implementación resoluble.
- No inventar porcentajes. Conservar 82% global histórico / 18% pendiente hasta contar con una base de recálculo auditada; PX5/X.5 sin denominador ponderado.

## 3. Protocolo incremental y pruebas

- Numeración histórica continua, iteraciones internas **reales**, ZIP **diferencial acumulativo desde la última base aplicada confirmada**, control de archivos nuevos/modificados/eliminados/renombrados, auditoría estática **append-only**, manifiesto SHA256, DIFF y reconstrucción independiente desde la base aplicada.
- **Documentos de cada corte obligatorios** en `docs/scavium-faucet/`: `SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_CorteN.md`, `SCAVIUM_Faucet_Impl26_HANDOFF_CorteN.md`, `SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_CorteN.md`. Incluir esta política o referencia inequívoca en los tres.
- Pruebas focales, `go vet` y builds cuando corresponda. Diferir por acuerdo la **SQLite integral concluyente, `go test ./...`, race general y E2E prolongados**. Señalar claramente cualquier timeout o limitación; no contabilizar tests sin ejecución efectiva.
- No reescribir migraciones SQL 001–101 ni atribuir validaciones reales no ejecutadas. Mantener separación entre lecturas RPC de recuperación y operaciones de emisión de pagos.
- **Última base aplicada confirmada al emitir 6428: 6143.** El 6427 es un corte generado, no confirmado aplicado. El 6428 es corrección exclusivamente documental, sin implementación de código. Hasta confirmación expresa de aplicación de 6428, siguiente paquete acumulativo `6144-N`; si 6428 es aplicado, próximo rango `6429-N`.

## 4. Focos funcionales y dependencias vigentes

| Hito | Capacidad disponible hasta 6427 | Pendiente específico | Bloqueo externo |
|---|---|---|---|
| PX1 | Ensayo sintético de upgrade/backup/restore SQLite | Upgrade real 069–101 en copia con datos legados y rollback/restauración verificados | SQLite del usuario |
| PX5.1 | Preflight nginx/systemd/TLS/proxy y smoke opt-in | Firewall, XFF, roles y despliegue real | Red e infraestructura |
| PX5.2 | Web embebida wallet EIP-1193/EIP-6963, reclamo firmado/manual, idempotencia y resume | Proof-IP/captcha operativos, integración de adaptadores, Web/Android Flutter y E2E navegador reales | Flutter no está en este repositorio; navegador/entorno |
| PX5.3 | CLI de ensayo de rotación Ed25519 | Custodios independientes, promoción y rotación real, hardware | Custodios/hardware |
| PX5.4 | Fallback RPC solo lectura para watcher/auditoría, CLI recovery-inspect con corroboración dual | Procedimiento seguro completo de recuperación del worker, decisiones operativas ante recibos ambiguos, RPC EVM real | RPC e infraestructura reales |
| PX5.5 | Regresiones focalizadas | Suites integrales diferidas y evidencia de aceptación | Usuario ejecuta suites largas |
| PX6.1 | Observación de bloques y recibos, detección sintética de reorg | Reorg/finality real y comprobación bajo consenso real | EVM real |
| Transversal | Guardas SQLite/ACK/linaje y recuperación focalizadas | Contención multiproceso sostenida, linaje restante y hardening residual posterior | Pruebas carga real |

## 5. Obligación de continuidad entre conversaciones

- En todo nuevo chat leer primero los **tres documentos del corte vigente**, este documento, la auditoría y el ZIP completo o la reconstrucción acumulativa.
- **Si el usuario confirma aplicado 6428:** actualizar la base aplicada a 6428, crear incrementales `6429-N` y conservar la misma prioridad de cierre funcional. **Si no confirma:** no asumir aplicación y seguir desde 6143 con `6144-N` acumulativo.
- Una referencia a un corte anterior como "último generado antes de este corte" es histórica, no equivale al último generado actual. El HANDOFF 6427 mencionaba 6416 como corte previo y 6427 como corte corriente; el HANDOFF 6428 lo especifica sin ambigüedad.
- El siguiente trabajo de código empieza en **6429**. Esta actualización 6428 no se contará como iteración funcional, ni como avance porcentual.

**Decisión al cierre documental 6428: APLICAR** si el objetivo es establecer una nueva base clara antes de migrar de chat. El paquete contiene todos los cambios 6144–6427 más estos documentos; no exige pruebas integrales para aplicar su contenido documental.

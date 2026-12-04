# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6428

**Base APLICADA confirmada al emitir este documento: 6143.** Corte generado inmediatamente anterior: **6144–6427**. Corte actual generado: **6144–6428**, no confirmado aplicado. Próxima iteración **6429**. El ZIP 6144–6428 contiene todos los cambios desde 6143, sin requerir aplicar 6427 por separado. Si se confirma aplicado 6428, el próximo diferencial es 6429–N desde 6428; en caso contrario, continuar 6144–N desde 6143. **No asumir aplicación.**

## Cambio permanente de enfoque — no perder en otro chat

Se acordó explícitamente **PRIORIDAD 1: cerrar hitos funcionales generales**, integrando capacidades completas, y **PRIORIDAD 2: hardening profundo no bloqueante una vez cerrados**. La seguridad y los defectos críticos sí se atienden durante implementación; no convertir la búsqueda de nuevas variantes de drift en la actividad principal. Mantener múltiples ciclos reales y pruebas focalizadas. Política normativa: `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`, y directiva duplicada en PROMPT_MAESTRO y PRÓXIMA_TAREA de este corte.

## Última implementación de código efectiva — corte 6417–6427

- CLI `recovery-inspect`: observación de recibo RPC read-only vinculada a journal firmado y corroboración opcional mediante segundo RPC. Contradicciones de chain ID, génesis o recibo => rechazo; la barrera persiste y se exige revisión manual incluso con corroboración positiva.
- Ensayos locales focalizados PASS reportados en corte 6427: CLI completo x2, dos servidores HTTP JSON-RPC locales, regresiones app/chain seleccionadas x2, `go vet` y compilaciones faucet/CLI.
- Sin cambios SQL 001–101 ni emisión/rebroadcast automático; ni pruebas en EVM/SQLite productiva reales.

## Corte 6428 — sólo continuidad documental

- Se añadió política estable de prioridades, se actualizaron los tres documentos de corte y se aclararon las dependencias externas.
- **Cero implementaciones productivas, cero tests Go nuevos, cero hitos cerrados adicionales y +0 puntos de progreso.** La auditoría estática se amplió al final (append-only), sin modificar entradas anteriores.
- **Aclaración histórica del HANDOFF 6427:** su frase «último generado 6144–6416» refería al corte anterior AL 6427, no a la última versión de ese mismo corte. Los estados aquí se explicitan con «corte anterior» y «corte actual». Se preserva el documento histórico intacto.

## Estado de hitos y pendientes concretos

| Hito | Estado al 6427/6428 | Trabajo pendiente de código/integración | Validación en entorno real |
|---|---|---|---|
| PX1 | Ensayo de upgrade y restore SQLite sintético | Resolver diferencias que surjan de datos legados y cerrar runbook de rollback | Copia SQLite real 069–101, backup/restore |
| PX5.1 | Preflight proxy/nginx/systemd/TLS y smoke | Ajustes de integración desplegable que se detecten en preflight | Firewall, XFF, roles, TLS y red |
| PX5.2 | Wallet Web EIP-1193/EIP-6963, reclamo firmado, idempotencia, resume | Contratos de proof-IP/captcha y adaptadores en Web existente; Flutter ausente de este repo | Navegador/wallet real, Flutter Web/Android y E2E |
| PX5.3 | Ensayo rotación Ed25519 disponible | Procedimiento operativo con custodios y promoción | Independencia real y hardware |
| PX5.4 | Watcher y auditoría con fallback read-only; CLI dual RPC recovery | Flujo operativo de recuperación del worker; no autorizar rebroadcast ambiguo | RPC EVM real y failover completo |
| PX5.5 | Tests focalizados sin suites prolongadas | Cerrar restantes integraciones autónomas | SQLite integral, `go test ./...`, race general y E2E largos diferidos |
| PX6.1 | Comparación sintética de bloques/recibos canónicos | Cerrar manejo de situaciones de reorg/finality en integración | Reorg/finality real |
| Transversal | Linaje ACK/SQLite reforzado | Contención sostenida y hardening residual para fase posterior | Carga multiproceso real |

**Avance global histórico: 82% antes y después (+0 pp), pendiente 18%. PX5/X.5 sin ponderación auditada. Ningún hito general completado al 100%.**

## Para abrir un chat nuevo después de aplicar

1. Aplicar **6144–6428 sobre 6143**; conservar respaldo SQLite consistente. No aplicar 6427 separadamente.
2. Confirmar expresamente **«apliqué 6428»** para fijar la nueva base. Preparar ZIP completo del proyecto actualizado o aportar el completo 6143 más acumulativo 6144–6428.
3. Adjuntar los tres documentos `...Corte6428.md` y este archivo de política estable; indicar: «Continuar desde la iteración 6429 con prioridad obligatoria al cierre funcional, no al hardening marginal».
4. En el nuevo chat leer primero el PROMPT_MAESTRO, HANDOFF, PRÓXIMA_TAREA, política y auditoría antes de editar. No repetir preguntas ya respondidas; no fingir que el 6428 añadió código.

**Decisión APLICAR** el correctivo documental 6428 para consolidar una base de continuidad antes del cambio de chat. Las pruebas reales e integrales siguen diferidas y no son un bloqueo para implementar otros hitos.

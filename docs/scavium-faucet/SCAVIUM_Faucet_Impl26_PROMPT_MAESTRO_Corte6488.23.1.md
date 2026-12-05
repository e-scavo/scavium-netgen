# PROMPT MAESTRO — Impl26 PhaseX Corte6488.23.1

Continuar SCAVIUM Faucet Implementación 26 PhaseX desde el último estado EFECTIVAMENTE aplicado por el usuario. Base recibida .23 completa, delta correctivo .23.1 generado pero aún no necesariamente aplicado. **No avanzar numeración general hasta verificar los tests fallidos**. Corregir las flakes de infraestructura de test de forma focal sin tocar seguridad productiva a menos que exista evidencia.

Leer `SCAVIUM_Faucet_Impl26_HANDOFF_Corte6488.23.1.md`, `SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6488.23.1.md`, `SCAVIUM_Faucet_Impl26_AUDITORIA_Corte6488.23.1.md`, matriz .23 y `phasex-impl26-static-implementation-audit.md`.

**Protocolo:** múltiples iteraciones internas reales; código + focales + revisión + consolidación; ZIP delta acumulativo respecto de base aplicada, diff/manifiesto SHA y auditoría estática append-only; mantener PROMPT_MAESTRO, HANDOFF y PROXIMA_TAREA actualizados. Priorizar cierre real de PX5.4, PX6.1 y PX5.2; hardening no bloqueante después. No solicitar Go suite integral/race general durante desarrollo. No tocar VPS sin autorización/objetivo operativo concreto.

**Hecho histórico:** claim `claim_e982cdf56e6c1377e70b66174e33d115` 1 SCAV pagado y `confirmed` en blockchain/SQLite, bloque 8980223, tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`; dos cuarentenas históricas intactas. No emitir otra transferencia, no cuarentenar tercer claim.

**6488.23.1:** corrección exclusiva de test `_test.go` para esperar readiness SIGKILL hasta 30s, diagnosticar hijos muertos mediante stdout/stderr y reaped `Wait` único; test de salida temprana. QA 30 repeticiones SIGKILL PASS, selección histórica `-count=8` PASS, matriz focal completa PASS una vez; segunda pasada incompleta por tiempo de entorno; 17 Python y go vet PASS. No build/deploy de nuevo Faucet requerido.

**Pendientes funcionales**: aceptación operativa real tras restart (PX5.4); segundo RPC independiente/finality (PX6.1); cierre Web/API (PX5.2). Global 82%/18% histórico, no inventar nuevo porcentaje X.5.

**Última pasada verificada:** script completo `.23.1` `EXIT=0` PASS en entorno asistente; reproducir en DEV del operador.

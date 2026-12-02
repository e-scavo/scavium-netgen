# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5813

**Ultima base APLICADA 5580. Ultima GENERADA 5813 NO aplicada. Proxima 5814. ZIP acumulativo 5581-5813; NO APLICAR TODAVIA.**

Prioridades independientes y concretas:

1. Auditar reintentos owner Wallet **postcommit con respuesta perdida** frente a receipts durable y challenge consumido; verificar contrato cliente sin reenviar una firma gastada, y no degradar autorizaciones. Diseñar pruebas focales con interrupcion despues de COMMIT y reapertura SQLite. La atomicidad entre mutacion y proof ya esta implementada solamente en misma instancia SQLite oficial; no atribuirla a memoria ni a adaptadores externos.
2. Revisar paridad y opciones de atomicidad para adaptadores in-memory/terceros sin inventar transacciones cruzadas; si no hay forma segura, documentar limites y seguir con claims/reconciliacion, idempotencia postcommit o finality local.
3. Extender pruebas focales de campañas owner con claves/CAS y concurrentes cuando aparezcan casos concretos; preservar reglas de verificacion criptografica, permisos, tokens verificados, fallback y proxy/XFF. No tocar go.mod ni go.sum ni migraciones sin necesidad.
4. Pendientes externos: PX1 snapshots/aceptacion, PX5.1 topologia desplegada, PX5.2 Flutter/captcha/riesgo/proof-IP/E2E, PX5.3 Ed25519 custodia/rotacion y aprobacion independiente, PX5.4/PX6.1 nodo RPC externo finality/reorg, PX5.5 SQLite integral concluyente y race general con E2E prolongados en entorno del usuario **SIEMPRE DIFERIDOS**.
5. Migracion SQLite 069 incluida desde 5705; validar sobre datos reales cuando el usuario aplique corte suficiente. Campaign1178 FAIL preexistente en 5705; NO desactivar restricciones de revocacion ordinaria verificada para hacerlo pasar. Siete diferencias de hashes del manifiesto 5580 sin restauracion especulativa.

Evidencia ultimo corte: baseline5800 RED sobre challenge consumido por fallo de auditoria; nuevo SQLite owner 3 CRUD atomic con prueba real, error challenge 401, mismatch Store RED/GREEN, dos conexiones concurrentes x5; 158 ejecuciones principales y 102 subpruebas PASS (repeticiones x2), vet8 y build PASS. Global historico 82% implementado/18% pendiente +0pp; X.5 sin formula; cero hitos generales nuevos cerrados. Proxima iteracion **5814**, ZIP futuro `5581-N` relativo a base 5580. **NO APLICAR TODAVIA.**

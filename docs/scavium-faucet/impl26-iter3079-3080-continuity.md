# Impl26 - continuidad 3079-3080

Base aplicada: 3020. Delta acumulativo NO aplicado: 3021-3080. Proxima iteracion: 3081.

- 3079: perfil `combined` para los 12 testigos core+extended en una unica invocacion Go; verificador JSONL acepta `--profile combined` y exige los 12 nombres sin duplicados. Regresiones de perfiles incompletos PASS.
- 3080: auditoria de ejecucion. `python3 scripts/verify-impl26-iter3062-crash-witness-test.py` PASS (incluye escenarios previos y nuevos), `bash -n` PASS. Ejecucion real del perfil combined con `IMPL26_RACE=1 IMPL26_COUNT=1` iniciada; NO CONCLUYENTE por timeout externo durante `TestVersionedPrepare2596And2597CrashBoundary/precommit`. No se genero `crash.witness.json` ni se considera aprobado el grupo combinado. Los testigos anteriores mantienen su evidencia focalizada independiente.

Limites: no se ejecutaron suites Go integrales ni EVM externo. PX1.3 requiere snapshots historicos autenticos; PX6.1 aceptacion normal/race integral pendiente. SQLite power-loss real y 46 E2E no certificados. Global historico 82%/18%; X.5 no recalculado. NO APLICAR TODAVIA.

# PhaseX / impl26 / iter915 — Unicode owner authority hardening

## Scope

Incremental sobre 914, sin cambio de implementación. Hardening de identidades de leases de reconciliación para rechazar Unicode format controls (`Cf`) y espacios Unicode interiores. Estos caracteres podían crear propietarios visualmente indistinguibles y dificultar la auditoría de autoridad. Los tokens legítimos ASCII y UTF-8 visible siguen siendo aceptados.

## Rondas internas

1. Inspección del contrato productivo de adquisición, renovación, liberación y validación transaccional.
2. Identificación de controles Unicode `Cf` y separadores Unicode que escapaban al control de `unicode.IsControl`.
3. Corrección de `validFenceInput`, compartida por las cuatro operaciones.
4. Tests de mutación nula y protección del propietario vigente ante propietarios suplantados.
5. Tests de corrupción persistida en SQLite y rechazo fail-closed.
6. Integración con recuperación canónica y prohibición de rebroadcast mediante token falsificado.
7. Verificador encadenado, auditoría y comprobación estática del diferencial.

## Estado de aceptación

Se requiere ejecutar `bash scripts/verify-impl26-iter915.sh` con Go compatible antes de aceptar. Las comprobaciones estáticas no equivalen a un PASS funcional. No aplicar en producción sin suite y aceptación integral.

## Pendientes

Aceptación integral de X.5 en entorno controlado con nodo EVM, caídas de proceso entre firma/RPC, reorganizaciones, finalidad, idempotencia y validación transversal X.1–X.7. Los porcentajes históricos X.5=97%, PhaseX=82% no se incrementan por pruebas sin ejecutar.

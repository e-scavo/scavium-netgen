# Implementación 26 — Iter1472–1474: extensión de evidencia offline

**Base:** ZIP acumulativo iter1471, con aceptación offline 1396 PASS reportada por el operador (30 paquetes, 3102 tests/subtests en full y race). No modificar el runtime por una suposición.

## Pasadas incrementales

- **1472 — X.7.16:** mapeo exacto de `TestPersistentTokenRegistrationAuthenticatesBeforeAuthorityRPC` en `faucet`; verifica rechazo antes de alcanzar el lector RPC, que falla por panic si se invoca.
- **1473 — X.4.6:** dos pruebas SQLite de desafío de wallet: uso único concurrente y vínculo owner/expiración.
- **1474 — X.5.5:** prueba de rechazo de mutaciones Owner si el store carece de capacidad atómica. Es evidencia **parcial** del contrato de semántica transaccional, no una certificación completa de rollback o COMMIT.

## Límites y siguiente trabajo

La matriz alcanza **15/46 contratos con testigos offline explícitos**, sin promoción automática de ninguno a certificación integral. **31/46** aún carecen de testigos offline individualmente mapeados; **46/46** siguen sin certificación end-to-end. No se ejecutaron Wallet real, navegador real, RPC EVM real, ni SIGKILL dentro del syscall COMMIT. El 82%/18% histórico no se recalcula. La validación Go y aceptación integral deben ejecutarse en el entorno del operador con caché de dependencias.

**Aplicación:** instalar el ZIP diferencial sobre el repositorio 1471. Ejecutar `bash scripts/verify-impl26-iter1474-witness-coverage.sh` y luego `bash scripts/verify-impl26-iter1396-full-acceptance.sh`. No es necesario correr individualmente las pruebas ya contenidas en la aceptación.

# SCAVIUM Faucet — HANDOFF Y CORTE OPERATIVO — implementación 26 / iteración 904

**Fecha:** 2026-11-17. **Fuente de verdad:** ZIP completo del usuario `scavium-netgen-phaseX.impl26.iter903.zip`, SHA256 `62b462f822bac603a42d27e7711fd89e43e6e9d0e8b6d15a013fa545d656e9eb`. **Último incremental confirmado aplicado por usuario:** 903. **Incremental documental de esta entrega:** 904 sobre 903. **Siguiente:** 905 sobre ZIP completo actualizado con 904 aplicado.

## Evidencia real del usuario en iter903

- `bash scripts/verify-impl26-iter903.sh`: primer bloque `TestSendingRecoveryInspectorRejectsNonTextSignedIdentity209` PASS (`ok`, 0.566s).
- Segundo bloque `go test -count=1 ./... -timeout 900s`: TODOS los paquetes PASS o `[no test files]`; `cmd/scavium-faucet/internal/store/sqlite` PASS (155.163s), app PASS (48.404s), faucet PASS (44.066s).
- **NO hay salida adjunta de las etapas posteriores del encadenamiento 902 -> 901 -> 900 -> 899 -> anteriores.** No equiparar inicio del script con finalización total.
- **NO se adjuntó `go test -race -count=1 ./... -timeout 900s` en este corte.** Tampoco E2E real de cadena.

## Decisiones persistentes y errores corregidos

- Implementación 26 es inmutable. Numeración incremental estrictamente creciente; 904 NO se reutiliza para otra corrección; siguiente 905.
- Los ZIPs deben ser **diferenciales contra el último ZIP completo aplicado que adjunte el usuario**, no acumulativos desde 864. En este corte, comparar contra 903. El usuario detectó y corrigió expresamente errores anteriores de empaquetado de 900.
- Scripts `verify-impl26-iterN.sh` **encadenados**, para ejecutar una sola orden. No romper la cadena; evitar bucles de recursión.
- Iter900–903 resolvieron regresiones en tests antiguos por nuevas barreras de integridad: `malformed historical identity`, `non-text signed journal identity`, `malformed resolution timestamp`, `duplicate sender/chain nonce history`, `malformed unresolved preparation timestamp`. Los casos de corrupción deben seguir siendo rechazados, pero las expectativas deben aceptar la validación que realmente se alcanza sin perder el objetivo del test.
- Iter889: prueba de transferencia de fence durante RPC bloqueado; se modificó mock y espera; suite 903 verde reportada, pero sigue requiriendo stress/race prolongado y pruebas multiproceso.
- Iter903: última falla `TestSendingRecoveryInspectorRejectsNonTextSignedIdentity209/tx_hash`; test acepta el error seguro de identidad no textual y sigue exigiendo ausencia de inventario. El usuario confirmó PASS.
- No alterar código de producción solo para pasar fixtures; tampoco relajar garantías de fail-closed, doble payout, journal, atomicidad o fencing.

## Primera tarea precisa en el siguiente chat

1. Verificar integridad del ZIP completo con 904 aplicado; leer prompt maestro 904 y auditoría; inspeccionar `go.mod` y verificadores 903/904.
2. Solicitar/analizar salida final de `bash scripts/verify-impl26-iter904.sh` y de la suite `-race` si no está disponible; si falla, reparar conjuntamente y entregar 905 diferencial. El nuevo script 904 ejecuta primero race y luego la cadena 903, que contiene suite general.
3. Si ambos pasan, elegir bloque funcional amplio de aceptación E2E en devnet aislada: interrupción entre persistencia de firma y envío, resultado RPC incierto, reorg/receipt drift, concurrencia entre procesos, expiración/transferencia de lease, crash/restart y rollback; confirmar no doble payout.
4. Documentar escenarios, invariantes, pruebas ejecutadas, y aceptación por criterio; iterar internamente varias veces antes de un solo ZIP 905. No desplegar en producción ni transmitir fondos reales.
5. Revisar roadmap X.1–X.7 y documentar pendientes y porcentajes sin inventar certificación.

## Pendientes y porcentajes históricos

- **X.5 97%**, **PhaseX 82%**: estimaciones heredadas, no porcentajes certificados por el PASS de 903.
- Pendiente P0: completar cadena de verificadores y race, E2E con blockchain controlada, RPC ambiguo, reorg/finality, crash/restart, multiproceso y doble payout.
- Pendiente P1: aceptación de X.1 trazabilidad, X.2 admin, X.3 catálogo/stores, X.4 Wallet, X.6 API/OpenAPI, X.7 autoridad on-chain.
- El entorno de empaquetado tiene Go 1.23.2 y `go.mod` requiere 1.24; DNS no permite descargar toolchain. No se ejecutaron pruebas Go localmente para 904. Los PASS citados son exclusivamente del log del usuario.

## Archivos del corte 904

- `docs/scavium-faucet/scavium-faucet-impl26-iter904-prompt-maestro.md`
- `docs/scavium-faucet/scavium-faucet-impl26-iter904-handoff.md`
- `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` (apéndice)
- `scripts/verify-impl26-iter904.sh`

**Recomendación:** aplicar 904 en entorno de desarrollo como corte documental y ejecutar verificador. No considerar aceptada producción hasta cerrar race y E2E.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.

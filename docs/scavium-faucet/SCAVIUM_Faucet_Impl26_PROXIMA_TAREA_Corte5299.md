# SCAVIUM Faucet — Implementación 26 — Corte 5299

**Última base aplicada:** 5225. **Incremental acumulado NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5299.zip`. **Próxima iteración:** 5300.

## Cambios realizados (5296–5299)

- 5296: restricción productiva de `admin.RoleAllowsRequest` al namespace administrativo también para el rol administrador; regresión de uso del predicado y middleware fuera del namespace.
- 5297: normalización productiva de pares IPv6 entre corchetes sin puerto en `iputil.RealIP`; test de trusted/untrusted proxy y de IPv4-mapeado.
- 5298: prueba HTTP real para credenciales de administrador, operador y visualizador con proxy IPv6 confiable y no confiable.
- 5299: consolidación, pruebas focales, `go vet`, auditoría cronológica y manifiesto SHA256 del ZIP.

**Pruebas efectivamente corridas:** pruebas focales de `admin` + `iputil` en 2 pasadas PASS; selección focal HTTP 3 pasadas PASS; `go vet` de `admin`, `iputil` y `httpapi` PASS. No se hicieron suites integrales SQLite/race ni EVM externo.

**Estado funcional:** dos cambios productivos pequeños en PX5.1; ningún cierre general nuevo. PX5.1: quedan reglas de roles/proxies y certificación adversarial; PX5.3: revocación extraordinaria con autorización independiente y paridad; PX5.4: despliegue/testnet externa y fallos operativos; PX6.1: finality/reorg EVM E2E externo; PX5.2: Flutter Wallet; PX1: aceptación/snapshots; PX5.5: SQLite integral/race locales diferidos; E2E externos históricos (~46) sin ejecutar.

**Estimación histórica:** 82% completado / 18% pendiente; X.5 sin ponderación acreditada, no recalcular. **Decisión: NO APLICAR; seguir acumulando** desde 5300. No se modificó el fallback administrativo.

## Acciones siguientes

1. PX5.3: definir/autenticar un canal independiente de autorización extraordinaria para revocación de token verificado, con auditoría y prueba transaccional; mantener rechazo fail-closed mientras no exista el contrato.
2. PX5.1: completar casos adversariales de roles, rutas canónicas y proxies entre HTTP e infraestructura; revisar rutas nuevas con matriz explícita.
3. PX5.4/PX6.1: avanzar con funcionalidad que no requiera nodo externo y preparar validaciones EVM externas para aceptación local; no representar pruebas simuladas como testnet real.
4. PX5.2 Flutter y PX1: retomar cuando exista el código específico y condiciones de aceptación. Mantener diferidas las suites SQLite integral y race general.

La última entrega 5299 no cierra un hito general. El próximo incremento se numera 5300 y debe seguir siendo 5226–N sobre base 5225.

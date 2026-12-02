# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5591

**ULTIMA BASE EFECTIVAMENTE APLICADA POR EL USUARIO: 5580** (confirmacion expresa en esta conversacion del 02-12-2026). **SIGUIENTE ITERACION: 5592.** Este corte **5581-5591** es incremental acumulativo **solo respecto de 5580**. El texto heredado del corte 5580 que dice "base aplicada 5456" describia el estado ANTERIOR a que el usuario aplicara 5580: no debe utilizarse para decidir el rango del proximo ZIP.

**RECOMENDACION: NO APLICAR TODAVIA.** La elegibilidad de Wallet del backend gano coherencia con presupuesto y modo operativo, pero PX5.2 general aun no esta cerrado (integracion Flutter Wallet y aceptacion externa). No declarar PX1/PX5.1/PX5.3/PX5.4/PX5.5/PX6.1 cerrados. No confundir las pruebas focalizadas SQLite con la suite SQLite integral ni con E2E completo.

## Lo implementado entre 5581 y 5591

- **Presupuesto suficiente para el siguiente reclamo:** `AddressStatus` en memoria y SQLite ahora compara el remanente en wei con el importe real requerido por el token. Antes solo trataba como insuficiente un remanente exactamente igual a cero. Igualdad remanente=importe admite el reclamo; menor remanente indica `daily_budget_exceeded`. `budgetCannotCoverPayout5581` valida la lectura numerica; la decision atomica final permanece en el escritor SQLite.
- **Modo operativo en Wallet:** `PersistentReadService.AddressStatus` informa `eligible=false`, motivo `faucet_unavailable` y los tokens no elegibles cuando el modo esta en `paused` o `maintenance`. Reactivacion restaura la elegibilidad normal. No altera el rechazo transaccional de `CreateClaim` ni la politica del control de modos.
- **Integracion:** rutas HTTP publicas de estado y alias Wallet, presupuesto parcial SQLite tras cerrar/reabrir, override de policy, catalogo dinamico real, limites exactos, fecha UTC siguiente simulada para LECTURAS, y pruebas focales del admin de modo. RED/GREEN observados para presupuesto y modos.
- **Incidente de integridad heredado:** el ZIP 5580 tiene CRC valido, pero 7 archivos de test no coinciden con su manifiesto SHA256 5580; el log de validaciones 5580 falta del ZIP original. El log externo suministrado coincide con el SHA256 esperado y se reincorpora. El contenido desconocido de los siete tests NO se sustituyo ni se adivino. El nuevo ZIP comprueba sus propios bytes y hashes.

## Reglas y restricciones

Preservar auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` **append-only** (el contenido exacto del corte 5580 como prefijo). No alterar `go.mod`, `go.sum`, esquema SQL, fallback de seguridad, XFF/proxy ni revocacion ordinaria de tokens verificados. Go 1.23.2 offline para pruebas del asistente. Diferir SQLite integral concluyente, race general y suites E2E extensas al usuario. No afirmar pruebas de EVM externo, reverse proxy desplegado ni flujo Flutter final.

## Pendientes por hito general

- PX1: snapshots historicos originales disponibles y aceptacion externa. Evidencia interna no sustituye el material historico original.
- PX5.1: topologia real nginx/proxy/firewall, XFF y matriz de roles desplegada, con aceptacion operativa.
- PX5.2: integracion Flutter Wallet completa con backend y aceptacion; estado de elegibilidad backend mejorado pero no equivale al cierre global.
- PX5.3: aprobacion verdaderamente independiente, custodia y rotacion de llaves Ed25519 desplegadas.
- PX5.4 y PX6.1: nodos RPC EVM externos y aceptacion finality/reorg por escenarios reales.
- PX5.5: SQLite integral, race general y E2E historicos del entorno del usuario.

**Porcentaje global historico: 82% realizado / 18% pendiente, sin nueva ponderacion**. X.5 y porcentajes individuales no cuentan con formula historica verificable; no inventarlos. Siguiente trabajo: buscar cierres integrales en las interfaces Wallet/backend y en claims/reconciliacion, distinguir restricciones externas de implementaciones locales posibles, auditar nuevamente el delta y ejecutar pruebas focales. El proximo ZIP, si no se aplico este, acumula **5581-N sobre 5580**; si se aplica, comienza desde la nueva base aplicada.

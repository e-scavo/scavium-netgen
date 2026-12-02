# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5730

**Ultima aplicada 5580; pendiente acumulativo 5581-5730; siguiente 5731. NO APLICAR TODAVIA.** Go offline 1.23.2, deps v2. Conservar auditoria append-only y tres documentos. Siguiente entrega `scavium-netgen-phaseX.impl26.iter5581-N.zip` con diferencial completo desde 5580, manifiesto y SHA final.

## Prioridades de implementacion

1. Revisar la integracion real entre los tres escritores legacy catalog-aware ya protegidos y los consumidores de los escritores generic noncatalog; no romper contrato legacy, prioridad de errores ni replays historicos. En el corte 5730 se conservaron `daily_budget_exceeded` y errores de token deshabilitado tras corregir una regresion detectada en tests anteriores.
2. Buscar cierres de claims/reconciliacion, finality y Wallet/backend con pruebas RED/GREEN que reproduzcan defectos reales, en lugar de sumar utilitarios marginales. SQLite es autoridad de escritura; elegibilidad Wallet es lectura consultiva, sin prometer payout si hay cambios de estado.
3. PX1 exige snapshots originales y aceptacion; PX5.1 requiere proxy/firewall/XFF/roles desplegados; PX5.2 Flutter Wallet final/E2E; PX5.3 custodia/rotacion/independencia Ed25519; PX5.4/PX6.1 RPC EVM y finality/reorg externos; PX5.5 suites SQLite integral y race general diferidas para usuario, E2E largos tambien diferidos. No ejecutar pruebas largas en el entorno del asistente.
4. Migracion 069 NOCASE ya incluida en 5581-5705 requiere validacion local antes de aplicacion. No modificar fallback, politica de revocacion ordinaria verificada, proxy/XFF ni go.mod/go.sum sin requisito. Falla Campaign1178 preexistente en 5705 y siete discrepancias historicas del manifiesto 5580 documentadas.

## Resultados de 5721-5730

Dos pruebas RED reales en escritores legacy de catalogo, luego GREEN; prueba Wallet challenge y prueba SQLite dos conexiones PASS. Barrido focal final 84 ejecuciones principales/49 subpruebas PASS, `go vet -tests=false` 8 paquetes PASS y `go build` PASS. Pruebas integrales diferidas. Global historico 82%/18% (+0 pp) y X.5 no ponderado. No se cerro hito general.

# PhaseX impl26 — iteraciones 1810-1812

## Problema

SQLite `unixepoch()` redondea internamente fracciones submilisegundo y puede promover `HH:MM:SS.999999999` al segundo siguiente. Las consultas de cronología corregidas en 1802-1809 todavía podían invertir dos registros a ambos lados del límite de segundo, afectando paginación, inventarios de recuperación y selección de lotes del journal firmado.

## Solución

Para timestamps RFC3339 admitidos por el almacenamiento, calcular el segundo UTC sin fracción, conservando el offset original (`Z` o `+/-HH:MM`); después ordenar por la fracción decimal y desempatar por identificador. No se modifican estados de payout, se alteran límites ni se autorizan reenvíos.

## Evidencia

- 1810: claims, límites de segundo y offsets.
- 1811: reservas `sending`, límites de segundo.
- 1812: journal firmado con `LIMIT`, límites de segundo; índice único retirado solamente en fixture aislado.
- Regresiones focalizadas 1802-1812: PASS offline.

## Pendientes

Pruebas integrales y race; cierre multiproceso, finality/reorg y autoridad X.7. Pruebas reales EVM/Wallet/testnet diferidas.

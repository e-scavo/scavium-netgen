# PhaseX impl26 — iteraciones 1279–1281

- 1279: defecto productivo reproducido antes del cambio: `Config.validateTokens` aceptaba ERC20 con 256 decimales, aunque worker/sender exigen rango uint8. Corregida la validación de ERC20 a 0..255; se mantiene la compatibilidad del token nativo.
- 1280: pruebas de límites desde el JSON real de tokens (0, 255, 256, 999) y pruebas directas (-1, 0, 6, 255, 256, 1000).
- 1281: verificador de regresiones frontend, config, faucet y httpapi con race, más compilación completa; ZIP acumulativo sobre 1278.

No se ha reejecutado en este corte la suite completa SQLite 893/893 con race. Tampoco se certifican integralmente los 46 contratos X.1–X.7; 34 poseen evidencia focalizada y 12 siguen sin mapeo. No se realizaron operaciones EVM ni cambios de dependencias. Se recomienda conservar el corte y esperar un bloque más cerrado antes de aplicarlo.

Estimaciones históricas sin nueva medición: persistencia 97%, recuperación 96%, reorg/finality 95%, PhaseX.5 97%, PhaseX global 82%.

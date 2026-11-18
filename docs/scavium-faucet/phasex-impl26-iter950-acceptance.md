# Implementación 26 — corte acumulativo 950 (946–950)

**Base:** ZIP completo 945. **Entrega:** ZIP parcial acumulativo 946–950; no aplicar 946/948 por separado si se aplica este ZIP.

## Iteraciones internas

- 946: sucesores independientes sobre journal ambiguo.
- 947: caída física del emisor productivo y sucesores concurrentes.
- 948: payload firmado corrupto con sucesores concurrentes.
- 949: receipt huérfano (cabecera no canónica) y seis sucesores; recuperación con evidencia canónica.
- 950: ChainID discordante y cuatro sucesores; recuperación posterior con ChainID correcto.

## Evidencia local

- PASS: verificador acumulativo `scripts/verify-impl26-iter950.sh`, diez repeticiones, `go vet` del paquete SQLite.
- PASS: `go test -race -count=2` de las nuevas pruebas 949/950.
- NO EJECUTADO: suite completa del repositorio, race completo, nodo EVM real, pruebas de despliegue.
- Cambios productivos: ninguno. Las pruebas nuevas no sustituyen la aceptación de red real.

## Pendientes

1. Cerrar el análisis transversal de reorg/finality, fencing, transiciones y recuperación con defectos productivos reproducibles.
2. Completar matriz verificable de aceptación X.1–X.7, autorización on-chain, API/frontend y paridad de almacenamiento.
3. Al culminar implementaciones, ejecutar aceptación EVM real, reinicio, reorg y concurrencia conforme a decisión del usuario.

Estimaciones históricas, sin recalcular: journal 97%, recuperación/concurrencia 96%, reorg/finality 95%, X.5 97%, PhaseX 82% (18% pendiente). **Recomendación:** esperar para aplicar hasta un bloque funcional más amplio; este ZIP sirve como corte acumulativo verificable.

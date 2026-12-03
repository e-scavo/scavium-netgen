# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5868

**Base aplicada 5822. Ultima generada 5868 NO aplicada. Siguiente 5869.** Proximo ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5823-N.zip`; conservar todo el contenido generado 5830/5836/5844/5856/5868 y auditoria append-only, tres docs de continuidad, manifiesto/logs.

## Prioridades resolubles

1. Owner Wallet / PX5.2: revisar variantes pendientes de adaptadores/transportes, proof-ip, expiracion y recuperacion durable con firmas reales; no prometer atomicidad si wrappers externos ocultan ambos Stores. La suite focal de recibos v2 disable y verified-policy 5857-5867 paso, pero falta aceptacion Flutter Web/Android y pruebas E2E.
2. Claims/reconciliacion y finality simulada: evaluar bugs reproducibles con pruebas muy selectivas sin compilar los ~1336 tests SQLite historicos; mantener los fences actuales y no cambiar politica de RPC sin evidencia.
3. Verificar sobre infraestructura del usuario PX1 snapshots/migracion 069, PX5.1 proxy/firewall/XFF, PX5.3 custodios Ed25519 reales, PX5.4/PX6.1 EVM RPC/finality/reorg, PX5.5 suites integrales diferidas.
4. Receipt legacy v1 disable: mantener compatibilidad; no se puede detectar drift sin version porque el formato no contiene snapshot. Evitar backfill destructivo o suponer que la ausencia de evidencia es integridad. Nuevas escrituras usan snapshot v2.
5. Integridad historica 5822: 28 archivos del manifest declarados ausentes en ZIP (27 logs por gitignore, 069 reincorporada), 10 hashes distintos por investigar si se dispone de originales; gofmt es plausible, no confirmado.

## Test y salida esperados

RED seis variantes disable, RED dos variantes approved-verification, GREEN de ambos bloques y prueba ECDSA/reapertura PASS, regresion historica + HTTP PASS; vet/build PASS. SQLite integral, `go test -race` general y E2E largos siempre diferidos al usuario. Global historico 82%/18%, X.5 no ponderado, cero hitos generales nuevos. **NO APLICAR TODAVIA**, continuar autonomamente con integraciones realizables; proximo corte 5869+.

# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA corte 5836

**Base APLICADA = 5822; último GENERADO = 5836, NO aplicado; próxima 5837.** Mantener `scavium-netgen-phaseX.impl26.iter5823-N.zip` y usar estado generado 5836 como punto de partida técnico, diferencia acumulativa respecto a 5822 aplicada. Mantener auditoría append-only, tres documentos por corte, manifest/hash y logs.

## Pendientes ejecutables priorizados

1. **Owner Wallet / protección de wrappers:** además del fail-closed de SQLite detectable 5832–5834, analizar adapters opacos por ambos lados y definición de garantías sin afectar fallback legítimo. Agregar pruebas acotadas reales de transacción al superar fallos (no prometer éxito tras COMMIT). Confirmar que claims, recibos keyed y challenge son consistentes al cambiar estado/propietario y que errores HTTP son definitivos vs retryable.
2. **Claims/finality/reorg local:** cerrar fences y recuperaciones focales que no requieran RPC externo, sin ejecutar SQLite integral ni race general. Tests 1183/1184, case-index 5696/5698 y recuperación Owner focal PASS.
3. **Verificaciones externas pendientes:** Flutter Wallet web/android, captcha/riesgo/proof-IP, proxy/firewall/XFF/roles reales, Ed25519 custodio/rotación/independencia, RPC EVM real, migración 069 en SQLite con datos reales. Si no existen recursos, continuar con código independiente; no atribuir aceptación externa.
4. **Integridad:** discrepancias antiguas del 5822: 28 faltantes declarados (27 logs + 069, esta última restaurada desde 5830) y 10 hashes históricos diferentes. El usuario identificó logs afectados por `.gitignore`. No reconstruir archivos históricos mediante conjetura. En nueva entrega comparar solo bytes existentes y dejar constancia de archivos corregidos.

## Política y avance

DIFERIR suites SQLite integral concluyente, race general y E2E prolongados. Selección SQLite amplia cortada por timeout en 5834, no declarar PASS de ella. `go vet` seis paquetes y `go build` del Faucet sí PASS. Cero hitos generales nuevos cerrados; **82% implementado / 18% pendiente (+0pp)** e X.5 no ponderable históricamente. **NO APLICAR TODAVÍA** salvo alcanzar cierre funcional suficiente posteriormente.

# Implementación 26 — continuidad 3049–3052 (acumulativo 3021–3052)

Base aplicada: **3020**. No aplicar todavía. Los archivos del acumulativo 3021–3048 se conservan.

## Iteraciones reales

- **3049 — PX6.1 / fingerprint de activos**: el inventario SHA-256 de fuentes incluye ahora extensiones frecuentes de recursos `go:embed` (`.svg`, `.proto`, `.md`), scripts de procesos ubicados fuera de `scripts/` (`.sh`, `.py`, `.bash`) y archivos de configuración (`.env`, `.properties`, `.ini`, `.conf`). Antes, modificar estos recursos no alteraba el fingerprint y podía permitir reutilizar evidencia de una versión diferente.
- **3050 — regresión adversarial nueva**: `scripts/verify-impl26-iter3049-snapshot-assets-test.py` comprueba mutaciones de seis tipos de archivos, restauración del digest y rechazo de enlaces simbólicos en activos.
- **3051 — regresiones cruzadas**: PASS para snapshots 1580, caché reanudable 3047, atestación 3022, comparador PX1.3 2904 y ejecutor integral 1581.
- **3052 — auditoría y empaquetado**: comprobación sintáctica de Bash y compilación Python; ZIP acumulativo con verificación CRC y contenido. No se ejecutó la aceptación integral Go normal/race ni se certificó EVM/E2E.

## Pendientes / límites

PX1.3 requiere snapshots históricos originales; PX6.1 requiere ejecución integral normal/race y certificación; PX1.1/PX1.2 evidencia semántica; SQLite crash/Commit, recuperación multiproceso RPC/journal/ACK y finality/reorg con EVM real permanecen abiertos. Certificación E2E formal: 0/46. Avance global histórico 82%, pendiente 18%; X.5 sin porcentaje nuevo sustentado. El fingerprint sigue usando una lista explícita de extensiones: recursos con extensiones no enumeradas requieren una revisión de inventario antes de considerar cerrada PX6.1.

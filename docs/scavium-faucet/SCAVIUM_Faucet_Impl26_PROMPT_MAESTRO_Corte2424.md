# Prompt maestro — SCAVIUM Faucet implementación 26, corte 2424

Base de aplicación: 2404. El ZIP acumulativo incluye todas las modificaciones 2405–2424. Para el contexto histórico completo, consultar los documentos Corte2404 existentes y las entradas append-only de `phasex-impl26-static-implementation-audit.md`; este documento es un suplemento de continuidad, no reemplaza los contratos originales.

## Cambios del corte 2423–2424

- `cmd/scavium-faucet/internal/store/sqlite/ack_real_process_iter2423_test.go`: dos pruebas multiproceso reales de ACK y bloqueo por fence.
- 2423: PASS normal y diez repeticiones con `-race`.
- 2424: PASS normal y una ejecución con `-race`.
- Subhito de pruebas de ACK multiproceso cerrado; no se modificó código de producción en 2423–2424.

## Pendientes prioritarios

1. Recuperación SIGKILL en múltiples ventanas de commit y pérdida de ACK; testigos reales y verificación de no duplicación.
2. Journal firmado, fence durante RPC/commit, reorg/finalidad y consistencia transaccional.
3. Testigos PX1.1/PX1.2/PX1.3/PX6.1 y certificación de 46 contratos.
4. Suite SQLite completa y suite global; pruebas reales blockchain/Wallet solo al finalizar pendientes y con autorización del usuario.

Estimación histórica: 82 % implementado, 18 % pendiente. No elevar sin cierre integral de bloques.

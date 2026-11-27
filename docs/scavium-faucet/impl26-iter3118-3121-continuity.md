# SCAVIUM Faucet — Impl26, continuidad 3118–3121

Base aplicada: 3020. ZIP acumulativo: 3021–3121. Base de trabajo: incremental 3021–3117 recibido.

## Hitos reales

- 3118: preservar reserva con snapshots duplicados que difieren en reintentos, motivo, fecha de próximo intento o fecha de creación.
- 3119: 20 combinaciones adversariales (5 divergencias × 2 órdenes × 2 rutas de respuesta), más comparación de instantes en zonas horarias diferentes.
- 3120: impedir envío o liberación automática de reservas con contador de reintentos negativo.
- 3121: suite completa `worker` tres veces con `-race` PASS; `go vet` PASS. ZIP acumulativo auditado.

## Pendientes y criterio de aplicación

- SQLite integral normal y race: ejecutar en entorno del usuario al momento acordado para aplicar, no confundir con las pruebas focalizadas.
- PX6.1 aceptación integral, PX1.3 snapshots históricos auténticos, PX1.1/PX1.2 semántica, EVM finality/reorg real y 46 E2E formales siguen pendientes.
- Avance global histórico 82% / 18% pendiente; X.5 sin medición defendible.
- No aplicar este corte todavía. Continuar desde 3122 acumulando desde 3021 sobre base aplicada 3020.

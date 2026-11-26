# Corte 2735 — continuidad

Base aplicada 2611; delta acumulativo 2611–2735, no aplicar aún.

2734: lectura del marcador RPC con comprobación estricta de clases SQLite. 2735: rechazo de recibos del bloque génesis para evitar confirmaciones falsas y overflow. Regresiones focalizadas x3 PASS; vet SQLite PASS.

Pendiente prioritario: ACK externo y recuperación idempotente integral; luego reservas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 certificaciones E2E. Estimación 82/18 sin cambio.

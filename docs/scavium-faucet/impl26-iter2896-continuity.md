# SCAVIUM Faucet Impl26 — continuidad iter2896

- Base aplicada: 2822. Incremental diferencial acumulativo: 2823–2896, **NO aplicar todavía**.
- 2894–2895: las cuatro transiciones terminales (observed/legacy, confirm/fail) preservan identidad inmutable, versión histórica v0/v1, hash exacto, cronología de ambos registros y motivo de fallo. Comprobación dentro de la misma transacción y rollback ante triggers adversariales.
- 2896: prueba con 26 combinaciones adversariales y recuperación positiva tras retirar trigger; verificar con Go 1.23.2 offline.
- No se ejecutaron suite integral, race global, RPC real ni ACK externo. E2E 0/46.
- Próxima tarea: finality/reorg transversal con persistencia de ACK externo, reinicios y escenarios RPC reales; PX1.1/PX1.2/PX1.3/PX6.1. Priorizar cierre funcional y no validaciones aisladas.
- Estimación histórica sin recalibrar: 82% implementado / 18% pendiente.

# SCAVIUM Faucet Impl26 — corte 2874

Base aplicada: 2822. Incremental acumulativo: 2823–2874. No aplicar todavía.

Hitos 2873–2874: Store.Fail rechaza caracteres de control en reason; pruebas focalizadas negativas y Unicode positivo. No se declara cierre de reservas v0 ni finality/reorg.

Pendientes: reservas históricas v0, finality/reorg transversal, PX1.1/PX1.2/PX1.3/PX6.1, RPC/ACK externos, 46 E2E sin certificar. SQLite 32/32 PASS por lotes históricos; no repetir suite full local. Avance global histórico 82% implementado / 18% pendiente sin recalibrar.

Próxima tarea: inspeccionar contratos completos de reserva/reorg y cerrar transiciones de producción con pruebas focalizadas, actualizar auditoría y continuar acumulando desde 2822.

# SCAVIUM Faucet — iteraciones 2760–2763


## Corte 2763 — iteraciones 2760–2763 (26/11/2026)
- Base aplicada por usuario: 2611. ZIP acumulativo diferencial 2611→2763, **NO APLICAR** hasta cierre general.
- 2760: corrección productiva de overflow en confirmaciones del inspector RPC (saturación a MaxUint64).
- 2761: corrección productiva de segunda verificación RPC bajo transacción; comparar profundidad con minConfirmations-1 evita overflow.
- 2762: regresión del bloque de cabecera en MaxUint64, exactamente una confirmación.
- 2763: regresión del umbral exacto y conservación de la barrera ante insuficiencia de confirmaciones.
- Pruebas focalizadas SQLite (incluyendo 2703, 2720, 2740, 2758, 2759, 2760, 2762, 2763) x3: PASS; go vet SQLite PASS. No se ejecutó suite global ni E2E real.
- Pendientes: recuperación integral worker SIGKILL y ACK externo, RPC blockchain real/finality/reorg, reservas v0, PX1.1/PX1.2/PX1.3/PX6.1, certificaciones E2E 0/46. Avance histórico estimado 82%/18%, sin cambio.
- Próxima tarea: integración multiproceso real del worker tras respuesta perdida y cierre idempotente con prueba de no retransmisión; luego bloques funcionales.

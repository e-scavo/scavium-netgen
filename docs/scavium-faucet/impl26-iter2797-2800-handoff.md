# Iteraciones 2797-2800


## Corte 2800 - iteraciones 2797-2800 (no aplicado)
Base aplicada: 2611. ZIP acumulativo diferencial 2611->2800.
Hitos: 2797 recuperacion canonica de reserva historica v0 tras reabrir SQLite sin promocion a v1; 2798 finality insuficiente conserva journal; 2799 segundo reinicio impide confirmar nuevamente y evita retransmision; 2800 recibo con block hash no canonico rechazado, posterior recuperacion canonica aceptada.
Pruebas: go test paquete sqlite -run 'TestLegacy2797|TestLegacyReservation279' -count=3 PASS; go test -race -run '^TestLegacy2797' PASS; go vet sqlite PASS. RPC simulado, SQLite real; NO equivale a E2E externo. Sin cambios de codigo de produccion en este corte.
Estimacion historica 82% implementado / 18% pendiente, E2E 0/46. Pendientes: cierre integral reservas v0 en otros escenarios, finality/reorg transversal, ACK externo y blockchain real, PX1.1/PX1.2/PX1.3/PX6.1, certificaciones E2E. NO APLICAR hasta cierre general.
Proxima tarea: explorar casos historicos v0 en reorg/receipts y resolver defectos reales de produccion; luego avanzar bloques funcionales, evitar limitarse a tests aislados.

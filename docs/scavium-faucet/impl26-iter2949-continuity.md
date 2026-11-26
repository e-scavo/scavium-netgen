# SCAVIUM Faucet — Implementación 26 — continuidad 2949

- Base aplicada por usuario: 2822. Entrega actual: ZIP diferencial acumulativo 2823–2949. NO APLICAR todavía.
- Hito 2948: lease SQLite para ciclo de auditoría canónica; 120 s de expiración, límite de 45 s de RPC/ciclo, token por ejecución, exclusión entre instancias, liberación segura por propietario; conectado al worker opt-in en `internal/app/app.go`.
- Hito 2949: pruebas de RPC offline, contexto cancelado y reintento, más regresiones focalizadas repetidas tres veces; `go vet` sqlite/app/worker PASS.
- La auditoría no reabre claims ni retransmite fondos. Deshabilitada por defecto; requiere activación explícita en configuración.
- Pendiente: pruebas multiproceso/SIGKILL del lease, alertas operativas, finality/reorg con RPC real, PX1.3, PX6.1, 46 E2E, ACK externo. Estimación histórica 82% implementado, 18% pendiente, no recalibrada.
- Próxima tarea: pruebas con dos procesos SQLite sobre el mismo archivo, incluyendo SIGKILL/expiry, y exposición operativa de alertas.

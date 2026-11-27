# SCAVIUM Faucet — Continuidad Impl26 3140-3142


## Impl26/3140-3142 — reloj unico de autorizacion y recuperacion (corte 3142)

- Base aplicada: 3020. Incremental acumulativo sin aplicar: 3021-3142.
- 3140: validUnsentReservation2652 delega a validUnsentReservationAt3140(claim, now), evitando lecturas repetidas del reloj durante una misma decision. Prueba determinista de limites temporales, revision futura y compatibilidad legacy.
- 3141: signedReservationIDsAt3141(claims, now) evalua todo lote malformado con un instante comun, en las dos rutas de limpieza. Prueba de orden inverso y limite de nanosegundo. La primera compilacion fallo por una asuncion incorrecta del numero de callsites; se corrigieron ambos y la prueba posterior paso.
- Validacion real: go test -count=1 ./cmd/scavium-faucet/internal/worker PASS; go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/worker PASS; go vet ./cmd/scavium-faucet/internal/worker PASS. Go 1.23.2, dependencias offline.
- Limite: pruebas focalizadas de worker, NO certificacion SQLite integral, PX6.1 integral, EVM real ni E2E (0/46).
- Estado global historico 82% / 18% pendiente; X.5 sin porcentaje medible. No recalibrar sin evidencia integral.
- Proxima tarea 3143: investigar autorizacion/reconciliacion durable y PX6.1, ampliar pruebas de integracion, preparar el corte de migracion de chat; no pedir aplicar el ZIP hasta cierre funcional general. La suite SQLite integral normal/race queda acordada para el entorno del usuario al aplicar.
- Mantener docs de prompt maestro, handoff y proxima tarea, y el audit historico; NO truncar contenido anterior.

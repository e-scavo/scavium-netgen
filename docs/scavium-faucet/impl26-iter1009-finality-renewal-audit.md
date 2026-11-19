# Implementación 26 — iteración 1009 — finality y recuperación con heartbeat

Base: ZIP completo 1004 más incremental acumulativo 1008. Entrega acumulativa 1009, diferencial respecto de 1004.

## Cambios

- Nueva regresión que combina el API productivo de reconciliación con renovación de fence y la regresión de cabecera canónica/finality entre inspecciones: no debe resolver con altura regresiva.
- Nueva comprobación de recuperación posterior con evidencia estable, un único registro de confirmación y cero rebroadcasts.
- Nueva comprobación de cancelación previa a la adquisición del fence y adquisición posterior por otro operador.
- No se modificó código productivo: los escenarios examinados no justificaron una alteración del runtime.

## Validaciones ejecutadas localmente

- `go test -count=2 -timeout 180s -run 'TestRenewingBatch1009' ./cmd/scavium-faucet/internal/store/sqlite`: PASS, Go 1.23.2, dependencias offline.
- `go test -count=3 -timeout 180s -run 'TestRenewingBatch1009|TestRenewingBatch1008|TestFencedRecovery817' ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- Race focalizado: INTERRUMPIDO por límite de ejecución; NO atribuir PASS.
- Suite global: NO EJECUTADA. EVM real: DIFERIDA por decisión del usuario.

## Pendientes

SQLite/worker/finality: recuperación física multiproceso, cancelaciones y leases bajo stress, coherencia de estados terminales y migraciones. X.7: autoridad actual, roles, proxy, EIP-1271 y revalidación. X.1–X.6: aceptación transversal. Estimación heredada: PhaseX 82% y 18% pendiente; no aumentar por tests nuevos.

No recomendar aplicación hasta cerrar un bloque funcional más amplio y completar race/suite.

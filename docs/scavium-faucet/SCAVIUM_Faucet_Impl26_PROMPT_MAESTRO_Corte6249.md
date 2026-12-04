# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6249

Última base aplicada **6143**; generado más reciente **6144–6249**, NO confirmado aplicado. Siguiente iteración **6250**; si confirma aplicación del 6249, nuevo diferencial 6250-N desde 6249; en caso contrario seguir 6144-N desde 6143. Mantener auditoría append-only, tres archivos de continuidad exactamente nombrados, manifiesto, DIFF y SHA256, reconstrucción contra ZIP completo aplicado. No renumerar.

## Reglas operativas

Múltiples ciclos reales de código/pruebas RED→GREEN antes de cerrar. No modificar migraciones 001–101. Verificar compatibilidad de DDL con legados; no introducir hashes indiscriminados ni asumir semántica SQL universal. Pruebas focales y compilación sí; diferidas por acuerdo SQLite integral, `go test ./...`, race general y E2E largos. No declarar pruebas reales de producción. Avanzar con cualquier pendiente autónomo si el hito está bloqueado.

## Implementación 6238–6249

Guardas de tabla `abuse_signals` del esquema 003 reforzadas en `Migrate/Open` y en mantenimiento opt-in: DEFAULTs originales literales (vacío/0 o ausencia) contrastados mediante PRAGMA, UNIQUE extra y FOREIGN KEY extra rechazadas, CHECK añadido rechazado con tokenizer que ignora comentarios/literales. Índices no únicos adicionales y DEFAULTs equivalentes permitidos. Tres ciclos RED→GREEN: 4 + 2 + 2 tests RED reproducidos, GREEN x2. Nueva producción `abuse_maintenance_defaults_iter6239.go`, `abuse_maintenance_constraints_iter6242.go`; nuevos tests de iter6238, iter6241 e iter6243. Cambios además en store.go y abuse_maintenance_open_iter6178.go. Las migraciones originales NO cambiaron.

Regresiones focales `-count=2`, go vet y builds PASS; una tanda amplia interrumpida por timeout y no validada. Mantener global histórico 82%, pendiente 18%, PX5/X.5 sin ponderación. Nadie confirmó aplicado ninguno de los ZIP 6152–6249.

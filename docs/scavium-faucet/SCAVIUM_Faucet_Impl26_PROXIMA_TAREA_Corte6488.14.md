# SCAVIUM Faucet - PROXIMA TAREA Corte6488.14

1. Usuario aplica incremental `6488.14` sobre su ZIP completo 6488.13, compila `make build` (o `go build ./cmd/scavium-faucet`) y valida script Bash. VPS testing tiene servicio detenido deliberadamente.
2. Desplegar SOLO testing con migrador Phase30, backup SQLite consistente, actualizaciones de binario sin aplicar candidatos env/nginx; si falla, conservar servicio previamente detenido y no repetir automaticamente. Nuevo binario incorpora diagnostics de 6488.13 + cleanup de 6488.14.
3. Sin nuevos claims, comprobar `/health`, `/ready`, `systemctl NRestarts`, journal y que el worker no reporte `renewing ... fence`, `release reconciliation fence`, context deadlines durante una ventana sostenida. Confirmar por el operador el servicio estable, sin reorg o ambiguedad pendiente antes del proximo claim.
4. Solo con autorizacion posterior, una solicitud de prueba con Turnstile, **sin repetir ante timeout**. Buscar por request_id `diagnostic_stage`, `diagnostic_outcome`, `diagnostic_stage_ms`, `diagnostic_total_ms`, `diagnostic_aux_write_failed` en journal; investigar antes de modificar timeouts. Corroborar SQLite/worker/watcher/RPC y cadena reales con no-doble pago.
5. Si vuelve a fallar cleanup, revisar `cleanup elapsed=...` y contencion SQLite, ademas de registros de servicio; nunca limpiar fences/ACK/journal por SQL manual, desactivar worker guards ni habilitar rebroadcast ambiguo.
6. Tras resolver incidencias, cerrar hitos generales con evidencia real (PX1, PX5.1-5.5, PX6.1, transversal) segun politica permanente. Suites SQLite integral, `go test ./...`, race general, E2E largos diferidos. Global historico 82%/18%; cero hitos generales al 100%.

**ZIP:** delta 6488.14 solo sobre 6488.13 aplicado. Auditoria append-only, tres documentos, SHA256, DIFF y reconstruccion independiente; no SQL 001-101 ni go.mod/go.sum intervenidos.

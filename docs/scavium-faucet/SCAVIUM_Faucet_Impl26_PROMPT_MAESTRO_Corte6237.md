# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6237

**Base aplicada confirmada 6143; último generado 6144–6237 NO CONFIRMADO APLICADO. Próxima iteración 6238.** Si se aplica 6237, iniciar 6238–N; caso contrario continuar acumulativo 6144–N respecto de 6143. Mantener todos los archivos de cortes previos, numeración histórica, auditoría APPEND ONLY, tres documentos originales por corte, manifest/diff/sha256 y prueba de reconstrucción sobre ZIP completo 6143.

## Protocolo

Avanzar con múltiples ciclos reales implementación/RED/GREEN/corrección/validación focal. No alterar migraciones 001–101. No ejecutar SQLite integral concluyente, `go test ./...`, race general ni E2E largos (diferidos). Sí pruebas focalizadas, vet y build. Reportar tests con error, incompletos y no ejecutados sin convertirlos en PASS. No equiparar fixtures a infraestructura del usuario.

## Código 6226–6237

1. `Migrate/Open` llama ahora `verifyAbuseMaintenanceIndexes6205`, `verifyAbuseMaintenanceTargetColumns6203` y `verifyAbuseMaintenanceAutoincrement6219` para proteger el esquema físico 003 también en arranque productivo. RED índices faltantes/sustituidos (3), tabla reconstruida incompatible (3); GREEN x2. Permite columnas extra y DDL de índices equivalente (test 6236). `Migrate` no repara las corrupciones silenciosamente.
2. Backfill por página verifica que `total_changes()` de la conexión del Tx aumente exactamente por los UPDATE previstos, no por mutaciones de triggers o cascadas adicionales; un extra implica rollback de toda la página. RED real en revertir IP, cambiar claim_id y alterar hermano (3); GREEN x2. No es un comprobador integral de inmutabilidad.
3. Nuevo `abuse-ip-normalize --check-normalized --through-id VALOR --page-size ... --max-pages ...`: apertura estrictamente de solo lectura, repite el clasificador usado por preview/apply, falla con alias pendientes y con recorridos incompletos. Reporta invalid sin modificarlos; `--after-id` acota el rango que se puede certificar, no autoriza afirmar cobertura de ID previos. RED por bandera inexistente, GREEN x2. Rechaza combinaciones con preview, verify-only o apply.
4. 6234 SQLite/ACK/migraciones/CLI test -count=2 PASS, 6235 IP/abuso/proxy seleccionados -count=2 PASS; go vet cuatro paquetes, builds faucet+CLI PASS; 6236 prueba positiva equivalente PASS x2.

Global histórico 82%/18% y X.5 sin peso auditado; ninguno de PX1/PX5.1–5.5/PX6.1 cerrado al 100%. Pendientes y bloqueos en PROXIMA_TAREA_Corte6237. Recomendación APLICAR sobre 6143 con backup previo; no ejecutar backfill real todavía.

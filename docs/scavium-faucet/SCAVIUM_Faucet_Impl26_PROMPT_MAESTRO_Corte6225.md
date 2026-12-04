# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6225

**Base aplicada confirmada: 6143. Último generado acumulativo: 6144–6225 NO confirmado aplicado. Próxima iteración 6226.** Si usuario confirma aplicado, nuevo diferencial 6226–N; caso contrario continuar desde 6143 y numeración 6144–N. No asumir aplicación. Conservar cortes 6152/6163/6176/6188/6200/6215/6225, auditoría APPEND ONLY, documentos originales exactos por corte, manifest SHA256 y reconstrucción desde base aplicada.

## Protocolo obligatorio

Continuar con ciclos reales RED/GREEN y revisión; no modificar migraciones 001–101, priorizar cierres funcionales y transversales. No ejecutar SQLite integral, `go test ./...`, race general ni E2E largos (diferidos por acuerdo). Sí tests focales, vet, build. No equiparar fixtures a DB/EVM/proxy/hardware/Flutter reales. Documentar fallos intermedios, regresiones detectadas y cómo se corrigieron.

## Cambios 6216–6225

1. 6216 RED por método inexistente y CLI --through-id apply rechazado, 6217 GREEN x2: escritor bounded al mismo high-water de preview (filas nuevas > límite no mutan), SQL `id<=throughID`, cursor y finalización exacta; modo sin límite conservado.
2. 6218 RED por colación NOCASE/RTRIM y DESC en índices 003 (3 fallos); 6219 RED por ausencia de AUTOINCREMENT en ID (1 fallo). 6219 GREEN x2: PRAGMA collation/direction y tokens de declaración ID para monotonicidad de cursor.
3. 6220 RED de reporte apply sin bound ni resumen; GREEN x2 con totales, complete y through-id. 6221 GREEN x2 para DDL equivalente con comentarios/ID entrecomillado y comentario engañoso.
4. 6222 prueba SQLite/ACK focal PASS; test anterior 6209 FALLÓ al exigir la prohibición antigua de --through-id apply. 6223 ajuste intencional de regresión; x2 PASS sqlite+CLI. 6224 IP/proxy/abuso/ACK x2 PASS, vet + compilaciones PASS. 6225 documentación/paquete/reconstrucción.

**82% global histórico / 18% pendiente; +0pp. X.5 no cuantificable por falta de ponderación; cero hitos generales 100%.** Cambio de contrato: `--through-id` ya puede usarse tanto en `--preview` como con `--apply --backup-confirmed`; se rechaza en `--verify-only` o sin autorización. Modo sin límite conservado y no ejecutado automáticamente. `Complete` de backfill bounded puede ser true al alcanzar ID exacto. Limitaciones: high-water NO captura actualizaciones/borrados de IDs anteriores; no sustituye ventana exclusiva ni backup. Pendientes concretos en PROXIMA_TAREA_Corte6225; evidencias en VALIDACIONES/EVIDENCIA y MANTENIMIENTO_IP_Corte6225.

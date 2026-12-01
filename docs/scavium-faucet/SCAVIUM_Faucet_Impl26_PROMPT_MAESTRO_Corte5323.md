# SCAVIUM Faucet — Implementación 26 — Corte 5323

**Última base realmente aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5323.zip`. **Próxima iteración:** 5324.

## Trabajo efectivo desde el corte 5317

- 5318: validación productiva de puertos RPC explícitos para el comando `recover` (1..65535).
- 5319: verificación productiva de identidad de archivo después del segundo preflight de esquema y antes de abrir SQLite para escritura.
- 5320: segunda verificación de identidad después del `sqlite.Open` para no iniciar reconciliación ante sustituciones detectables. No da garantía atómica ante carreras de pathname a nivel de sistema operativo.
- 5321: regresión de autorizaciones administrativas basada en extracción directa de rutas `adminMux.HandleFunc` del router fuente, incluidos controles dinámicos y rechazo de rutas no declaradas.
- 5322: tres pasadas paquete `recover` PASS, dos pasadas focales de admin/httpapi PASS; `go vet` en tres paquetes PASS. SQLite integral y race general diferidas.
- 5323: actualización cronológica de auditoría y continuidad; paquete acumulativo, CRC y SHA256 verificados.

**Hitos generales cerrados:** ninguno. PX5.1 y PX5.4 avanzan parcialmente; PX5.3 (revocación extraordinaria) no implementado, por requerir autorización independiente y auditable sin degradar seguridad ordinaria. Global histórico estimado 82% / 18% pendiente, X.5 no recalculado sin matriz ponderada. **NO APLICAR TODAVÍA.**

## Protocolo siguiente

Partir desde iteración 5324 sobre el ZIP acumulativo anterior, sin reiniciar numeración. Realizar varias iteraciones reales de código+prueba+corrección+auditoría. Priorizar revocación extraordinaria PX5.3 sólo con autorización independiente verificable, evidencia, auditoría durable, idempotencia y protección de rollback; seguir con matriz PX5.1, recuperación PX5.4 y EVM PX6.1. No ejecutar SQLite integral ni race general. Conservar código previo, auditoría y tres documentos de continuidad. La recomendación de desactivar fallback no se ha aprobado, y no deben alterar su comportamiento.

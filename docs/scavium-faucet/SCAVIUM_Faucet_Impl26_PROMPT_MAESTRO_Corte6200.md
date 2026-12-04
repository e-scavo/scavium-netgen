# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6200

**BASE APLICADA CONFIRMADA 6143** (ZIP completo con fixes 6143.1–6143.6). Último generado diferencial **6144–6200**, pendiente de confirmación de aplicación. Próxima iteración **6201**. Si 6200 se aplica, nuevo corte 6201–N; si no, seguir acumulando 6144–N sobre base 6143. Auditar nombre y rango; preservar auditoría append-only, docs históricos y todas las modificaciones sin pérdida. Tres documentos de continuidad, manifiesto, evidencia, DIFF, SHA256 y reconstrucción del ZIP sobre 6143.

## Protocolo

Implementar ciclos reales con pruebas RED/GREEN y revisión interna; mantener módulos y migraciones 001–101, sin editar historia ni asumir aplicada una entrega por haberse generado. No correr SQLite integral concluyente, `go test ./...`, race general ni E2E largos: diferidos hasta acuerdo con usuario. Distinguir pruebas focales sintéticas de DB real, EVM RPC real, despliegue, Flutter y hardware.

## Realizado 6189–6200

1. `--preview` de IP históricas con conexión read-only, filtros y contadores por página/resumen (`would-update`, `canonical`, `invalid`, `next-id`, `complete`), sin mostrar IP individuales. 6189 RED bandera/método ausentes, 6190 GREEN x2.
2. Abrir la DB de escritura con `mode=rw` para prohibir recrear archivo desaparecido después de preflight. 6191 RED compilación helper faltante, 6192 GREEN x2; no afirmar RED conductual de carrera no ejecutada.
3. Cancelación en `--verify-only` y preflight: 6193 RED funcional (se informaba éxito con ctx cancelado), 6194 GREEN x2 con contextos y señales del OS.
4. 6195/6196 paridad preview/backfill, paths especiales, readonly real, clasificador de IP compartido, GREEN x2.
5. 6197 focal SQLite/migrations/ACK/abuso x2 PASS; cross maintenance/iputil/abuse x2 PASS; 6198 vet cuatro paquetes y build faucet/CLI PASS. 6199/6200 QA/documentación/paquete.

Subbloque de preview + resguardo operacional comprobado solo sintéticamente. **Global histórico 82%/18% sin cambio; PX5/X.5 sin denominador ponderado, cero hitos generales cerrados**. Ver HANDOFF para estados exactos. Recomendación APLICAR diferencial 6144–6200 sobre 6143; backup antes de upgrades, no ejecutar backfill automáticamente. Ver `MANTENIMIENTO_IP_Corte6200.md` para comandos separados de verificación y preview.

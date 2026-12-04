# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6152

**Base física aplicada que confirmó el usuario: ZIP completo 6143 (incluye 6143.1–6143.6 en su contenido).** Último paquete generado **6144–6152**; siguiente numeración **6153**. Si aún NO se aplicó 6144–6152, el nuevo ZIP debe seguir siendo 6144–N acumulativo desde el mismo ZIP 6143; no tratar 6152 como base hasta confirmación.

## Pendientes autónomos con prioridad

1. Revisar drift crítico **fuera** de las 20 guardas históricas 076–095, seis barreras 096–101 e índice único 013; diseñar pruebas RED sobre DDL sin imponer hashes universales de esquemas legacy.
2. Revisar `ALTER TABLE ADD COLUMN` en DEFAULT de expresiones SQL compuestas, otros tipos de constraints y semánticas equivalentes: el parser actual es lexical, strict, fail-closed, y se restringe a las migraciones soportadas. No inventar equivalencias no verificadas.
3. Auditar journal/reconciliación/linaje histórico y cancelaciones/crashes con contención multiproceso sintética acotada; mantener diferidas suites integrales.
4. Sintéticos proof-IP/IPv6/XFF, límites de proxy confiable, adaptadores y consultas de abuso con EXPLAIN; no confundir con despliegue real.
5. Simulaciones de RPC EVM canonical receipt/reorg/finality con errores de transporte bien tipados; falta RPC real proporcionado externamente.

## Validación dependiente del usuario

PX1 SQLite real 069–101 con backup/restore; PX5.1 proxy/firewall; PX5.2 Flutter/captcha/adapters/E2E; PX5.3 custodia Ed25519 y rotación real; PX5.4/PX6.1 RPC de red real y reorg; PX5.5 SQLite integral/race/E2E largos **diferidos**; hardware. Evitar pedir suites generales hasta cierres suficientes. Si al aplicar emerge deriva de triggers, conservar DB/evidencia sin borrado ni reconstrucción automática.

Global histórico 82%/18% (+0pp); X.5 sin denominador ponderado; ningún hito general 100%. Pruebas focales y vet/build del corte 6152 PASS. Recomendación **APLICAR** incremental 6144–6152 respecto del ZIP completo 6143 adjunto.

# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6176

**BASE APLICADA CONFIRMADA: ZIP COMPLETO 6143.** Los cortes 6144–6152 y 6144–6163 fueron generados y no se ha confirmado su aplicación. Este paquete es un **diferencial acumulativo 6144–6176 DESDE 6143** con todo 6152, 6163 y nuevas iteraciones. No se reinicia la numeración. Próxima iteración 6177. Si el usuario confirma aplicado 6176, siguiente ZIP 6177–N desde 6176; de lo contrario continuar 6144–N acumulativo desde el ZIP completo 6143.

## Cambios 6164–6176 (además de 6144–6163 conservado íntegro)

1. **6164 RED compilación / 6165 GREEN x2:** backfill histórico de `abuse_signals.remote_ip` bajo método `NormalizeLegacyAbuseSignalIPs(ctx, afterID, limit)`. Páginas de 1–512 filas, cursor `NextID`, `Scanned`, `Updated`, `Complete`, transaction rollback ante cualquier error, cancelación, normalización solo IP válida, sin tocar otros campos. Tests con IPv6, IPv4 mapeada, inválidas, idempotencia, abort en trigger y paginación.
2. **6166 RED 4 subcasos / 6167–6169 GREEN:** `verifyDuplicateColumnShape6119` ahora tokeniza SQL en vez de dividir por espacios, distinguiendo `DEFAULT 'literal CHECK ...'` de restricción real, comillas escapadas, texto con espacios, números negativos y CHECK anidado. Se detectaron y corrigieron dos regresiones propias durante QA (depth de CHECK y case de `sqlite_master`). Replay de 020/038–041 y regresiones históricas PASS x2.
3. **6170–6171:** utilidad explícita `cmd/scavium-faucet/maintenance/abuse-ip-normalize`: solo opera con `--database EXISTENTE --apply --backup-confirmed`, límite de páginas (1–100), tamaño por página (1–512), `--after-id` para reanudación. Test de no-op sin flags y paginado real PASS x2. Fixture ajustado tras compilación fallida por API no expuesta. Nunca se ejecuta en arranque normal, ni se ha ejecutado en DB real del usuario.
4. **6172–6175:** regresión SQLite elegida x2 PASS; cross extensa parcial (timeout, cuatro paquetes iniciales PASS, restantes no concluyentes); `go vet`, `go build` faucet+CLI, focales proxy/roles/app PASS. **No se ejecutó suite general SQLite/race**.

**Modificados:** store.go, auditoría (append-only). **Nuevos:** 2 Go productivos, 3 Go tests, documentos de corte con evidencia/manifest/diff. **No** se modificaron migraciones SQL 001–101, ni se eliminaron o renombraron archivos.

## Límites / estado de hitos

Histórico global **82% → 82% (+0pp), 18% pendiente**. PX5/X.5 e hitos individuales sin ponderaciones verificables: no atribuir números. Ningún hito general 100%. PX1 precisa DB real con backup/rollback/restore. PX5.1 proxy/firewall/XFF/roles. PX5.2 Flutter Web/Android/captcha/proof-IP/E2E y backfill opt-in en copia DB planificada. PX5.3 Ed25519 custodios/aprobadores independientes/rotación. PX5.4 RPC real. PX5.5 integral SQLite/race/E2E largos diferidos por acuerdo. PX6.1 reorg/finality real. Transversal: linaje/journal, multiproceso sostenido, anomalías históricas restantes. La herramienta transforma evidencia IP histórica SOLO si se llama explícitamente y con backup; un operador con control de SQLite puede manipular sus datos fuera de controles aplicados.

**APLICAR** acumulativo 6144–6176 directamente sobre 6143, con backup SQLite consistente antes del primer arranque. No ejecutar backfill ni integrales ahora salvo decisión posterior del usuario. Si el usuario opta por operar backfill, consultar las condiciones de la utilidad y el curso de reanudación (cursor) y trabajar primero con copia. Entrega verificable con SHA256, DIFF y MANIFEST; no considerar aplicada hasta confirmación.

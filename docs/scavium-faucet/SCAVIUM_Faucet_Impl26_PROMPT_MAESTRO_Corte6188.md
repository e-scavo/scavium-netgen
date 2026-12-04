# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6188

**BASE APLICADA CONFIRMADA 6143** (ZIP completo que incorpora 6143.1–6143.6); última entrega generada acumulativa **6144–6188** pendiente de confirmación. Próxima iteración **6189**. Si 6188 se aplica, siguiente paquete 6189–N desde 6188; si no, 6144–N desde 6143. Conservar cronología original, auditoría histórica append-only, tres documentos de continuidad, manifiesto, SHA256, DIFF y reconstrucción del ZIP sobre la base aplicada.

## Instrucción de continuidad

Leer primero HANDOFF Corte6188, PROXIMA_TAREA Corte6188, auditoría estática y logs. Cumplir protocolo incremental: cambios reales de código + tests RED/GREEN y QA interno múltiple; seguir hasta bloques funcionales suficientes, no solo planificación; entregar ZIP diferencial acumulativo desde la última aplicación confirmada. No asumir aplicado un ZIP por haberlo entregado. No modificar migraciones embebidas SQL 001–101 ni borrar cambios previos. No ejecutar SQLite integral concluyente, `go test ./...`, race general ni E2E largos: el usuario los difiere, ejecutarlos solo en su entorno local con acuerdo.

## Realizado 6177–6188

- Mantenimiento de IPv6 histórico ya existía (6164–6176) como CLI opt-in. Su apertura invocaba `Open` e iniciaba migraciones silenciosas; 6177 RED dos tests / 6178 GREEN nueva apertura de mantenimiento sin `Migrate`, dos verificaciones de schema, rechazo de archivo vacío o marcador faltante.
- 6179 RED desvío de ruta real con `?` / 6180 GREEN DSN literal escapado.
- 6181 RED cinco compatibilidades `DEFAULT` numéricas / 6182 GREEN usando parser limitado de literales numéricos (decimal, signo, exponente, hex); tests de incompatibilidad siguen fail-closed. NULL y +12 positivos.
- 6183 RED falta flag / 6184–6185 GREEN `--verify-only` read-only, corregido error de compilación introducido.
- 6188 RED `abuse_signals` ausente y marker presente / GREEN check de tabla física y forma de id/remote_ip.
- Focal SQLite ACK cancel/recovery y migration/abuse x2, CLI/IP/abuso x2, vet y build del faucet+CLI PASS; integrales deliberadamente no ejecutadas.

Archivos y pruebas exactas: ver HANDOFF. Ningún hito general 100%, global 82%/18% y X.5 no cuantificable sin pesos auditados. Recomendación APLICAR acumulativo 6144–6188 sobre 6143 con backup previo. No correr herramienta de backfill en DB operativa sin ventana y respaldo consistente. Para preflight manual, `abuse-ip-normalize --database /ruta/al/faucet.db --verify-only` no aplica migraciones ni escribe datos, pero solo verifica guardas seleccionadas y tabla de destino.

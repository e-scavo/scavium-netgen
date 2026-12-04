# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6260

**ÚLTIMA BASE APLICADA CONFIRMADA: 6143 completo (incluido 6143.1–6143.6).** Último paquete generado **6144–6260** acumulativo sobre 6143; incluye íntegros 6152, 6163, 6176, 6188, 6200, 6215, 6225, 6237 y 6249. Ninguno confirmado aplicado. La próxima iteración será **6261**. Si el usuario confirma aplicado este paquete, nuevo diferencial 6261-N sobre 6260; si no, continuar 6144-N desde 6143. Nunca renumerar. Mantener auditoría append-only, manifiesto, DIFF, tres documentos y pruebas RED→GREEN efectivas.

## Código real 6250–6260

- **6250 RED (cinco subcasos)**: `InspectDurableAck2749` certificaba journal firmado corrupto (payload RLP, nonce, chain, sender) en ACK sent y devolvía falso sin error para pending corrupto. **6251 GREEN x2**: se reutiliza `validateAckSignedPayload2009` en el mismo snapshot de inspección, preservando compatibilidad sin journal para ACK legacy.
- **6252 RED (seis subcasos)**: `database/sql` acepta algunos BLOB como números/cadenas; inspector aceptaba nonce BLOB, chain BLOB, sender BLOB, signed_tx TEXT, prepared_at BLOB y prepared_at futuro en pending. **6253 GREEN x2**: inspección física de tipos y timestamp de preparación; al revisar dos fixtures `CAST AS TEXT`, SQLite aplicó afinidad numérica, por lo que fueron corregidos a `CAST AS BLOB` para reproducir drift real. No atribuir esos dos resultados preliminares al producto.
- **6254 RED (siete subcasos)**: APIs de mantenimiento preview/backfill/high-water/preflight paniqueaban con `Store` o `context` nulo. **6255 GREEN x2**: fallan con errores explícitos, sin ejecución ni modificación.
- **6256** regresión SQLite/ACK focal `-count=2` PASS, **6257** CLI mantenimiento focal `-count=2` PASS, **6258** `go vet` 4 paquetes y builds faucet/CLI PASS, **6259** prueba reabrir ACK con RLP corrupto/restaurado x2 PASS; vet/regresión focal reejecutados tras añadirla PASS. **6260** auditoría y empaquetado. Ninguna migración SQL 001–101 modificada.

**Global histórico 82%→82% (+0pp), 18% pendiente. PX5/X.5 sin denominador ponderado auditado, cero hitos generales cerrados 100%.** Quedaron cerrados bajo pruebas sintéticas dos subbloques focales (inspección de journal firmado y fallos de entradas inválidas al mantenedor), NO la fase global ni validación sobre SQLite productiva. Diferidos por acuerdo: SQLite integral, `go test ./...`, race general y E2E largos. No ejecutados: RPC EVM/infra/proxy/Flutter/hardware o base real del usuario.

**APLICAR** acumulativo 6144–6260 directamente sobre 6143, con respaldo consistente de SQLite previo; las comprobaciones del ACK ahora pueden fallar cerradas en filas de journal corruptas que antes se aceptaban. El backfill sigue opt-in y no debe ejecutarse en producción sin copia y ventana exclusiva.

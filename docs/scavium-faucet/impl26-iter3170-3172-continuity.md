# SCAVIUM Faucet — continuidad 3170–3172


## Corte 3172 — iteraciones 3170–3172

- **Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021–3172. Sustituye al 3021–3169 sin aplicar.
- **3170 (producción):** `worker.go` impide usar IDs durables con caracteres Unicode de formato (`Cf`, incluidos controles bidireccionales y caracteres invisibles) además de controles Unicode (`Cc`). Protege el camino de envío y la liberación automática de reservas ambiguas. Se conservan identificadores con letras Unicode legítimas.
- **3171 (regresiones):** `worker_format_identity_iter3170_test.go` prueba rechazo antes de `Send` y sin ACK/Fail, compatibilidad Unicode, protección de limpieza en lotes mixtos y duplicados inconsistentes.
- **3172 (verificación):** suites `worker` + `chain` normales PASS; `-race -count=2` PASS; `go vet` de ambos paquetes PASS. Se actualizan auditoría y documentos por corte y se verifica ZIP CRC/bytes.
- **No certificados:** SQLite integral normal/race, PX6.1 integral, snapshots históricos PX1.3, evidencias PX1.1/PX1.2, EVM real finality/reorg, 46 E2E formales (0/46).
- **Avance histórico:** 82% implementado / 18% pendiente (no recalibrado). X.5: sin porcentaje independiente verificable.
- **Próxima tarea 3173:** priorizar reconciliación/ACK y PX6.1 con integración funcional, evitando que los siguientes cortes sean solo guardas pequeñas. No solicitar aplicar hasta cierre funcional amplio.
- **Entorno Go 1.23.2 y dependencias offline del proyecto:** `scavium-go123-dependencies-impl26-v2.zip` (166 módulos), `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` offline.

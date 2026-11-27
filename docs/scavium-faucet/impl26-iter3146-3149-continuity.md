# SCAVIUM Faucet — Impl26 iteraciones 3146–3149


## Corte 3149 — iteraciones reales 3146–3149

- **Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021–3149. El corte anterior no aplicado era 3021–3145.
- **3146:** corrección funcional en `cmd/scavium-faucet/internal/worker/worker.go`: `validUnsentReservationAt3140` rechaza IDs durables con caracteres de control. Una identidad ambigua no autoriza envío ni liberación automática; requiere reconciliación. Primera versión cubría CR/LF/TAB/NUL; suite `worker` normal PASS.
- **3147:** ampliación a todos los caracteres de control Unicode mediante `unicode.IsControl`, incluidos DEL y U+0085. Nuevas regresiones de identidad individual. `go test -race -count=3 ./cmd/scavium-faucet/internal/worker` PASS y `go vet` PASS.
- **3148:** regresión integrada de lote malformado con identidad inválida e identidad independiente válida, con y sin error del adaptador; exige liberar únicamente la identidad independiente, sin ACK ni envío. Regresión de compatibilidad con letras Unicode legítimas. `go test -race -count=3 ./cmd/scavium-faucet/internal/worker` PASS; `go vet` PASS.
- **3149:** auditoría histórica y los tres documentos nuevos por corte, ZIP incremental acumulativo con CRC y verificación byte a byte. No se ejecutaron pruebas SQLite integrales, PX6.1 integral, RPC EVM real ni 46 contratos E2E.
- **Pendientes sin cerrar:** PX6.1 aceptación integral; PX1.3 snapshots auténticos; PX1.1/PX1.2 evidencia semántica; EVM finality/reorg real; SQLite integral normal/race en entorno del usuario cuando se autorice aplicar; E2E formales 0/46.
- **Avance global histórico:** 82% / 18% pendiente, no recalibrado. **X.5:** sin porcentaje independiente verificable.
- **Próxima tarea 3150:** auditar autorización y reconciliación de pagos frente a respuestas contradictorias, realizar correcciones funcionales con pruebas y ampliar evidencia de integración PX6.1. Mantener base aplicada 3020 y ZIP acumulativo 3021–N hasta autorización expresa de aplicación.
- **Entorno Go 1.23.2 y dependencias offline del proyecto:** `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` del caché offline. Preservar íntegra la auditoría y documentos anteriores; no confundir corte 3149 con base aplicada 3020.

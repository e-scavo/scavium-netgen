# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5856

**Base APLICADA 5822. Ultima GENERADA 5856 (NO aplicada). Siguiente 5857.** Crear ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5823-N.zip` con todos los cambios posteriores a 5822, NO un diferencial desde 5856 aislado. Auditoria append-only y mismos 3 archivos de continuidad nombrados por nuevo corte.

## Pendientes concretos y orden recomendado

1. **Owner Wallet / PX5.2:** ampliar pruebas focales de interoperabilidad de adaptadores/transportes con proof real y un solo writer, comprobar errores de prueba firmada, expiracion y retiros de token bajo reparaciones con recibos durable. No prometer atomicidad para dos wrappers opacos sin contrato de Store. Nuevas guardias 5845 y cotejo de receipts 5849 listos y probados; falta Flutter Wallet web/android, captcha, riesgo/proof-IP y E2E/aceptacion.
2. **Claims y reconciliacion:** evaluar fences y casos canonicos/finality/reorg reproducibles localmente; preferir tests focales de seleccion explicita sin compilar los 1336 *_test.go de SQLite. Cinco pruebas de claims/canonical 5852 x2 PASS; agregar casos independientes cuando haya bug reproducible.
3. **Infraestructura/validacion externa:** PX1 snapshots historicos; PX5.1 proxy/firewall/XFF/roles reales; PX5.3 custodia/rotacion Ed25519 y aprobadores independientes; PX5.4/PX6.1 RPC EVM externo, finality/reorg y confirmaciones; PX5.5 SQLite integral concluyente/race/E2E prolongados diferidos al usuario; 069 sobre base local real.
4. **Integridad:** divergencias preexistentes del manifiesto 5822 (28 entradas ausentes, 10 hashes) no se corrigen por conjetura. Usuario identifico logs ocultos por .gitignore; archivo 069 ya restaurado. Diferenciar gofmt/fin de linea vs cambios semanticos cuando se disponga de ambos originales.

## Verificacion y criterios de avance

Corte 5845-5856: RED 4 callbacks Wallet y 9/10 replays no coherentes, GREEN tras dos correcciones productivas; test de recuperacion de firma/challenge x3 PASS, UTC/offset con budget nil x3 PASS; final 8 principales x3 = 24 tests, 51 subtests PASS; HTTP x2 PASS, claims x2 PASS, `go vet -tests=false` seis paquetes PASS, `go build -p 2 ./cmd/scavium-faucet/...` PASS. **No se corrio SQLite integral, `-race` general ni E2E largo**, por acuerdo. Go 1.23.2 offline, frente al Go 1.24 del usuario. Global historico 82% implementado/18% pendiente (+0 pp); X.5 no ponderado, cero hitos generales nuevos.

Proxima entrega: iterar codigo + pruebas + revision varias veces, mantener acumulacion 5823-N, incluir manifest SHA256 del ZIP y verificar reconstruccion, 3 docs de continuidad, auditoria y logs. **NO APLICAR TODAVIA** hasta cierre funcional general suficiente; continuar autonomamente con otros pendientes cuando uno dependa de infraestructura externa.

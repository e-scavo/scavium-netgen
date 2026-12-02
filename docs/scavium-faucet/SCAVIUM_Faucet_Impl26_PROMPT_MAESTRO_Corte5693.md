# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5693

**Ultima base realmente aplicada por el usuario: 5580.** Ultima iteracion GENERADA: **5693**. Acumulativo PENDIENTE: **5581-5693**. Proxima iteracion **5694**. **NO APLICAR TODAVIA**. No reinterpretar 5683 como base aplicada: fue un incremental anterior del mismo diferencial, todavia no aplicado. Go 1.23.2 linux/amd64 offline y cache de dependencias `scavium-go123-dependencies-impl26-v2.zip`.

## Normas de trabajo

- Retomar codigo desde el ZIP acumulativo 5581-5693 superpuesto sobre el arbol aplicado 5580; producir futuro ZIP 5581-N con la diferencia TOTAL respecto de 5580. Mantener numeracion, convenciones, auditoria historica append-only y tres documentos exactamente nombrados `SCAVIUM_Faucet_Impl26_{PROMPT_MAESTRO,HANDOFF,PROXIMA_TAREA}_CorteN.md` bajo `docs/scavium-faucet/`.
- Ejecutar iteraciones REALES de codigo, pruebas RED/GREEN y correccion. Preferir cierres funcionales transversales; seguir con pendientes independientes si alguno exige entorno externo.
- Pruebas puntuales, compilacion y vet focal SI; **no** SQLite integral concluyente, race general ni E2E prolongados (diferidos por acuerdo para el usuario). No afirmar pruebas no ejecutadas.
- Conservar fallback de seguridad, restricciones de headers del proxy y prohibicion de revocacion ordinaria de activos verificados. No alterar go.mod, go.sum o migraciones sin necesidad.

## Avance 5684-5693

1. `cooldown_approval_iter5633.go`: valida cada `approved_at`/fallback RFC3339Nano del mismo address/token y calcula maximo en Go; evita que SQLite `unixepoch()` oculte evidencia historica invalida bajo una fila mas nueva. Real test RED, GREEN focal, y prueba de rechazo de nuevo claim en `BEGIN IMMEDIATE` sin ocupar idempotencia. Limitacion: lectura de todas las aprobaciones por alcance, pendiente benchmark con historias grandes.
2. `service.go`: cada 32 challenges Wallet in-memory confirmados depura nonces expirados bajo el mutex, sin borrar activos, preservar una sola utilizacion e idempotencia. RED por retencion permanente, GREEN y prueba con firma Ethereum real.
3. Pruebas focales `cooldown_provenance_iter5684_test.go`, `wallet_challenge_gc_iter5687_test.go`. `go test` focal cruzado de 3 paquetes PASS: 156 ejecuciones principales + 8 subpruebas, incluye repeticion `-count=2`; `go vet -tests=false` 8 paquetes PASS; `go build ./cmd/scavium-faucet/...` PASS. SQLite integral/race/E2E prolongados no ejecutados.

## Pendientes

PX1 snapshots originales y aceptacion; PX5.1 topologia real proxy/firewall/XFF/roles; PX5.2 Flutter Wallet completo/captcha/riesgo/proof/IP/campanas/E2E; PX5.3 aprobacion independiente y custodia/rotacion Ed25519; PX5.4 y PX6.1 RPC externo/finality/reorg; PX5.5 SQLite integral/race general/E2E historicos diferidos. No se cerro hito general adicional. Progreso historico 82% global/18% pendiente (+0 pp), X.5 no ponderado, % funcional separado e individuales sin ponderacion historica comprobable.

## Integridad historica

Anomalia anterior: siete hashes del MANIFEST_Corte5580 divergen del ZIP 5580, log 5580 entregado externamente y ya incorporado en incrementales posteriores. No reemplazar esos tests sin evidencia. Los manifiestos 5591..5683 son historicos; la entrega actual se comprueba por MANIFEST_Corte5693 y SHA256 del ZIP. La auditoria estatica debe conservar byte a byte todo su prefijo del corte 5683.

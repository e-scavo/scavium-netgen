# HANDOFF - SCAVIUM Faucet Impl26 / PhaseX - corte 6518

**Fecha:** 2026-12-06. **Base efectivamente aplicada por operador:** 6515.1. **Ultimo delta generado:** 6516-6518, pendiente de aplicar. **Ultimo binario TESTNET confirmado:** 6488.24. Conservar numeracion principal 6519+ para nuevas iteraciones, subiteraciones solo para correctivos. No asumir despliegues adicionales.

## Contexto operativo probado

- DEV 6515: `make clean && make build` PASS con 16 ejecutables. Correctivo 6515.1 fue aplicado y runner PX1 8+6 x2 PASS; regresiones 6505-6509 y 6513-6515 completas PASS x2.
- TESTNET en 6488.24: aceptacion read-only sobre reclamo historico `claim_e982cdf56e6c1377e70b66174e33d115`, tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223, recibo 1, 30946 confirmaciones en esa aceptacion, 2 cuarentenas, 0 intentos firmados sin resolver. No transferir otros fondos para aceptar estas lecturas.
- Faltan PX1 copia SQLite historica real, PX5.1 controles externos, PX5.2 navegador/Wallet/CAPTCHA/historial tras despliegue, PX5.3 doble custodia real, PX5.4 failover vivo, PX5.5 suites diferidas, PX6.1 segundo operador RPC y finality QBFT.

## Implementacion nueva (3 iteraciones reales)

**6516, PX5.2:** el codigo productivo del navegador maneja fallos de red/JSON del catalogo en la misma generacion de solicitud. Un error tardio no borra el catalogo nuevo, ni invalida la seleccion mas reciente. Ante fallo de la solicitud vigente, falla cerrado para el activo previamente seleccionado.

**6517, PX5.2:** una respuesta HTTP 2xx que incluya ID pero omita `status` o incluya un estado ajeno al ciclo declarado en Go queda ambigua. No consume la clave de idempotencia ni inicia polling de un estado inventado. Un resultado `received/validated/queued/sending/sent/confirmed/failed/rejected/paused` valido conserva el comportamiento anterior. Se mantiene la reconciliacion exclusivamente explicita, sin POST automatico.

**6518, PX5.1/PX5.2:** Phase30 obtiene SHA256 de `cmd/scavium-faucet/internal/frontend/web/static/faucet.js` local en DEV, y por defecto exige el mismo SHA256 de `GET /static/faucet.js` publico luego de activar el nuevo binario. Cualquier fallo de HTTP, SHA distinto o recurso viejo inicia rollback del ejecutable. `SMOKE_WEB_ASSET_CHECK=no` solo permite omision expresa con WARNING; dicha omision NO cierra PX5.2. Un test Go asegura identidad byte a byte entre archivo y recurso embebido. No se altera el modelo de backup o rollback de SQLite.

## QA ejecutado

- Runner nuevo `bash scripts/check-impl26-functional-6516-6518.sh`: PASS x2, cada ronda 8 pruebas Node (6 historicas + 2 nuevas), 37 pruebas Python de release/migracion, 14 de PX1/PX5.1 y prueba Go focal del JS embebido.
- Runner historico `check-impl26-functional-6505-6509.sh`: PASS x2 con UI Wallet/CAPTCHA/idempotencia y 23 contratos Python por ronda.
- Build focal `go build -o ... ./cmd/scavium-faucet` PASS; `go vet ./cmd/scavium-faucet/internal/frontend` PASS; `bash -n`, `node --check` PASS.
- Simulacion Phase30: asset correcto PASS; asset viejo, recurso no disponible y desajustes de pago/admin provocan rollback segun pruebas focales. Se ejecuta el script remoto generado, no un duplicado teorico.
- No se ejecutaron suites integrales/race ni se hicieron llamadas de red a TESTNET, despliegues, pagos o escrituras SQLite productivas.

## Decision recomendada

**Aplicar 6516-6518 en DEV y ejecutar el runner focal nuevo y `make clean && make build` antes de preparar Phase30.** El bloqueo de cierre PX5.2 es ahora esencialmente operacional. No continuar indefinidamente introduciendo nuevas herramientas o endurecimientos locales; el siguiente paso de mayor valor es verificar plan, respaldar, desplegar y aceptar en TESTNET con el pago historico read-only. Leer `SCAVIUM_Faucet_Impl26_ACEPTACION_OPERATIVA_Corte6518.md`. No ejecutar `--execute` automaticamente ni emitir fondos.

**Global historico:** 82% / 18%; PX X.5 no recalculado sin ponderacion defendible; 0 hitos generales cerrados en este corte.

# SCAVIUM Faucet - Impl26 - HANDOFF corte 5683

**Ultima base efectivamente APLICADA 5580. Ultima iteracion GENERADA 5683. ZIP PENDIENTE acumulativo 5581-5683. Proxima iteracion 5684. NO APLICAR TODAVIA.** Go 1.23.2 offline. 5581-5672 NO aplicados, preservar TODOS los cambios desde 5581. SQLite integral, race general y E2E prolongados diferidos por acuerdo.

## Cronologia verificable de iteraciones

- **5673:** RED de elegibilidad Wallet que anuncia elegible tras cuota por address agotada; GREEN con snapshot de eventos de address/token bajo read lock y reloj unico; `rate_limited` + `next_eligible_time`, sin cambiar contrato JSON.
- **5674:** RED de aliases IPv6/IPv4-mapeada; GREEN `net.ParseIP().String()` en `rateLimitKey` compartido. Identidad de proxy sigue a cargo de iputil; no se amplia confianza de headers.
- **5675:** prueba HTTP con ambas rutas Wallet/status y cuota por direccion agotada PASS.
- **5676:** SQLite durable real con IP equivalente denegada e IP diferente permitida PASS.
- **5677:** rollover de cooldown y retroceso de reloj para elegibilidad PASS.
- **5678:** RED demuestra 240 entradas historicas de cuotas aun tras expirar ventanas.
- **5679:** GREEN recolector de cuotas por identificador con ventana propia, amortizado cada 32 commits; rollback de reloj conserva eventos futuros. Primer GREEN FAIL por error de test (reutilizaba clave idempotente del claim existente), corregido test a clave nueva; GREEN x3.
- **5680:** regresion focal JSON en Faucet, HTTP y SQLite, 122 ejecuciones principales y 42 subpruebas PASS, 0 FAIL. Go vet amplio de 8 paquetes no concluyo por timeout.
- **5681:** vet focal faucet+httpapi PASS, build focal faucet/httpapi/sqlite PASS, build Faucet completo PASS.
- **5682:** append-only auditoria, contrato api.md y tres documentos de continuidad. Documental, no codigo productivo.
- **5683:** comprobacion diferencial vs 5580, integridad CRC/SHA256, contenido del acumulativo 5672 y preservacion de prefijo historico. Empaquetado, no codigo productivo.

## Archivos de codigo y regresiones

- Modificados: `cmd/scavium-faucet/internal/faucet/service.go` (snapshot elegibilidad y campos de cuota); `persistent_service.go` (normalizacion de IP para limitador compartido); `memory_ratelimit_iter5661.go` (vencimiento y limpieza de claves).
- Nuevos tests: `faucet/eligibility_rate_limit_iter5673_test.go`, `faucet/rate_window_gc_iter5678_test.go`, `httpapi/wallet_rate_limit_status_iter5675_test.go`.
- Documentacion: `docs/scavium-faucet/api.md`, auditoria estatica append-only, 3 archivos de corte 5683, log y manifiesto.


## Hitos, porcentajes y bloqueos

- PX1: pendientes snapshots historicos reales y aceptacion original.
- PX5.1: pendientes operacion real proxy/firewall/XFF/roles; solo pruebas de entorno local no bastan.
- PX5.2: contratos backend reforzados en memoria/SQLite/HTTP; faltan integracion Flutter Wallet completa, captcha, riesgo, proof/IP, campanas y E2E.
- PX5.3: pendientes aprobacion independiente, custodia, rotacion y operacion real Ed25519.
- PX5.4 y PX6.1: pendientes RPC EVM externo, finality, reorg y aceptacion.
- PX5.5: pendientes SQLite integral concluyente, race general y E2E historicos; ejecuta el usuario localmente cuando corresponda aplicar un cierre suficiente.
- Global historico 82% implementado / 18% pendiente, +0 puntos porcentuales respecto 5672. X.5, porcentajes por hito y % funcional independiente sin ponderacion historica reproducible. **Ningun hito general nuevo cerrado; tres bloques internos concluidos focalmente.**
- Riesgos heredados: siete hashes del manifiesto 5580 distintos de su ZIP y log externo recuperado; NO sustituir tests sin evidencia. No alterar fallback de seguridad ni habilitar revocacion ordinaria verificada.

## Politica de pruebas y entorno

- Go 1.23.2 linux/amd64, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, cache de dependencias offline.
- RED observados: status address rate limit e IP alias (`red5673.log`); retencion de claves expiradas (`red5678.log`).
- GREEN y regresiones focales: `green5673.log` x3; `green5677.log` x2; `green5679.log` x3; seleccion cruzada JSON 122 pruebas principales PASS + 42 subpruebas PASS (-count=2), 3 paquetes.
- `go vet -tests=false` solo faucet y httpapi PASS. Comando amplio de ocho paquetes SIN concluir por timeout, no afirmar PASS.
- Build focal faucet/httpapi/sqlite y `go build ./cmd/scavium-faucet/...` PASS.
- SQLite integral, race general y E2E prolongados diferidos; despliegue proxy, Flutter Wallet completo y RPC EVM externos no verificados.

## Siguiente trabajo recomendado

Revisar de forma transversal la admision de claims y reconciliacion con SQLite real: atomicidad de presupuesto/Wallet challenge/idempotencia y escenarios de concurrencia puntuales, sin E2E prolongados. Buscar la integracion Wallet/backend que puede completarse sin Flutter ni RPC externos. Proteger fallback, snapshot de evidencia, firmantes y modos operativos. Diferir bloqueos externos y seguir con otros pendientes.

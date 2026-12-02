# SCAVIUM Faucet - Impl26 - PROXIMA TAREA corte 5683

**Ultima base efectivamente APLICADA 5580. Ultima iteracion GENERADA 5683. ZIP PENDIENTE acumulativo 5581-5683. Proxima iteracion 5684. NO APLICAR TODAVIA.** Go 1.23.2 offline. 5581-5672 NO aplicados, preservar TODOS los cambios desde 5581. SQLite integral, race general y E2E prolongados diferidos por acuerdo.

## Prioridades inmediatas de implementacion

1. Revisar claims/reconciliacion SQLite y evidencia de aprobacion/commit; identificar casos limites y cerrarlos con pruebas RED/GREEN puntuales, sin desestabilizar la compatibilidad historica.
2. Revisar paridad de contratos HTTP y admision Wallet: IP confiable, cuota, pruebas Wallet de un solo uso, idempotencia y cambios runtime. Elegibilidad es un preflight informativo; escritor SQLite sigue siendo autoridad.
3. Auditar que la nueva limpieza de cuotas en memoria conserva casos de retroceso de reloj y ventanas; verificar siempre con pruebas focales y no suponer proteccion multiproceso.
4. Buscar cierres funcionales mas amplios que no dependan del nodo EVM, Flutter Wallet ni topologia desplegada; no detenerse en una sola prueba marginal.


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

## Empaquetado siguiente

Comparar estado final directamente con ZIP base aplicada 5580 y construir ZIP `scavium-netgen-phaseX.impl26.iter5581-N.zip`. Incluir TODAS las diferencias no aplicadas desde 5581, los tres documentos de continuidad exactos con sufijo N, nueva auditoria append-only, log, manifiesto SHA256 y SHA256 externo del ZIP. Comprobar CRC, reconstruccion, prefijo byte a byte, eliminaciones/renombramientos y conservar historicos previos. **NO APLICAR TODAVIA**, salvo que un cierre funcional de mayor alcance y pruebas correspondientes justifiquen nueva decision.

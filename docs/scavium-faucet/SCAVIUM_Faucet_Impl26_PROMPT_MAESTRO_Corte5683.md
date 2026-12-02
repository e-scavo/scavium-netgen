# SCAVIUM Faucet - Impl26 - PROMPT MAESTRO corte 5683

**Ultima base efectivamente APLICADA 5580. Ultima iteracion GENERADA 5683. ZIP PENDIENTE acumulativo 5581-5683. Proxima iteracion 5684. NO APLICAR TODAVIA.** Go 1.23.2 offline. 5581-5672 NO aplicados, preservar TODOS los cambios desde 5581. SQLite integral, race general y E2E prolongados diferidos por acuerdo.

## Corte generado 5673-5683

Tres bloques funcionales internos corregidos: (1) AddressStatus Wallet en memoria refleja rate limit por direccion/token y fecha de recuperacion; (2) claves canonicas de IP IPv4/IPv6/mapeadas para rate limiting de memoria y SQLite, sin alterar confianza proxy; (3) limpieza amortizada de eventos vencidos de cuotas aceptadas para evitar crecimiento sin fin de claves de rate limit en memoria. Pruebas RED/GREEN y HTTP/SQLite focal realmente ejecutadas; detalle en HANDOFF y log. Cambio intencional solo en servicio in-memory, helper de cuota, rateLimitKey compartido, pruebas, api.md y auditoria.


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

## Reglas vinculantes de continuidad

- **Base aplicada 5580**. El siguiente ZIP sera `scavium-netgen-phaseX.impl26.iter5581-N.zip` con `N >= 5684`, no solo modificaciones posteriores al 5672.
- Auditoria historica append-only: no cambiar ni reordenar prefijo previo a 5673. Preservar todos los documentos y manifiestos de cortes 5591,5605,5620,5630,5645,5656,5672.
- Incluir tres documentos de continuidad exactos `SCAVIUM_Faucet_Impl26_{PROMPT_MAESTRO,HANDOFF,PROXIMA_TAREA}_CorteN.md` dentro de `docs/scavium-faucet/`, log, manifiesto SHA256, comprobar CRC y SHA del ZIP.
- Hacer ciclos reales de codigo, pruebas focales, revisiones y correcciones. No contar documentacion ni empaquetado como implementacion funcional. No alterar go.mod ni go.sum sin necesidad.

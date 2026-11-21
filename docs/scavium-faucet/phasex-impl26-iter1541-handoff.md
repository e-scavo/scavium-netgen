# SCAVIUM Faucet — implementacion 26, corte acumulativo 1541

- Base real del usuario: repositorio completo iter1471; incremental diferencial acumulativo desde 1471 hasta iter1541. **No aplicar aun** por instruccion del usuario.
- Iter1472-1479: testigos offline individuales 20/46; no certificados integralmente. Iter1480-1537: endurecimiento de IP/proxy, CORS, paginacion y cancelacion en flujos de faucet; consultar auditoria estatica historica.
- Iter1538-1541: controles de cancelacion en blocklist, rate limiter y campanas, con cuatro regresiones nuevas. Suite focalizada y race focalizado PASS; aceptacion 1396 sobre 1541 pendiente.
- Estimacion historica de avance 82%, pendiente 18%; no recalculada. Los 26 contratos sin testigo individual y los 46 sin certificacion integral no son porcentajes de implementacion.
- Proximos focos: escenarios posteriores al COMMIT, idempotencia y recuperacion de cola; integracion Wallet/navegador y EVM/finality/reorg; completar aceptacion X.1-X.7. No debilitar transacciones existentes ni cambiar `go.mod`/`go.sum`.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Localizar primero `scavium-go123-dependencies-impl26-v2.zip` en fuentes compartidas, comprobar bytes y extraccion. Contiene 166 modulos y metadatos `.mod` historicos. Restaurar cache/proxy local de modulos y ejecutar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; no actualizar versiones innecesariamente. Si los bytes no son accesibles, solicitar adjuntar el ZIP. Mantenerlo separado de los incrementales y distinguir PASS, FAIL y pendientes.

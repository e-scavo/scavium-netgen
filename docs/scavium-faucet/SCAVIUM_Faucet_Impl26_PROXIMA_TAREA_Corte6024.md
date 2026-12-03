# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 6024

**Base aplicada confirmada 5994; ZIP acumulativo generado 5995-6024, sin confirmacion de aplicacion. Proxima iteracion 6025.** Si usuario confirma aplicacion 6024, siguiente delta 6025-N desde 6024; si no confirma, continuar 5995-N desde 5994. No reiniciar Impl26/PhaseX ni reescribir auditoria append-only.

## Proximos pendientes autonomos

1. Auditar replays administrativos restantes con RED real (campaign keyed, token_disable, invitations, owner, registration y timestamps). Distinguir registros pre-migraciones de nuevos y no inventar hashes o prueba de autentificacion antigua.
2. Profundizar escenarios de migracion 074 concurrente bajo cancelacion de contextos, locks externos e inicio/restauracion fallida, con pruebas SQLite focales; verificar que marker/DDL siguen atomicos y que no existe otro consumidor que interprete marker provisional. No ejecutar SQLite integral unilateralmente.
3. Comparar planes de consulta de abuso y blocklist con IPv6 sintetico amplio vs IPv4 legacy, sin alterar registros historicos ni confiar en XFF no autenticado.
4. Focalizar fallos tipados RPC canonical receipt/finality/reorg con clientes simulados y controles post-observacion, sin atribuirles validacion EVM real.
5. Revisar prueba/codigo historico contra auditoria append-only, analizar fixtures desalineadas antes de modificar produccion; consolidar regressiones focales contra el repositorio reconstruido desde ZIP.

## Aceptacion externa y suites diferidas

PX1 migraciones 069-074 en BD REAL con backup/restauracion; PX5.1 proxy/firewall/XFF/roles desplegados; PX5.2 Wallet Flutter Web/Android y proof-IP/captcha/riesgo E2E; PX5.3 custodios Ed25519 realmente independientes y rotacion; PX5.4/PX6.1 RPC real finality/reorg; PX5.5 SQLite integral concluyente, `go test -race` general y E2E prolongados **DIFERIDOS POR ACUERDO**, los ejecuta usuario cuando toque validar hito general. Falta prueba productiva end-to-end con hardware real.

Global historico 82%/18%, variacion +0pp. X.5 y porcentaje funcional granular no cuantificables con pesos heredados. Ningun hito general cerrado 100%. **APLICAR** 5995-6024 sobre 5994 si se conserva backup de SQLite y se revisa el paquete. No pedir suite integral por ahora.

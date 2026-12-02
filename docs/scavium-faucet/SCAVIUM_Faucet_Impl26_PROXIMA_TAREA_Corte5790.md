# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5790

**Ultima APLICADA 5580, ultima GENERADA NO aplicada 5790. Siguiente iteracion 5791. NO APLICAR TODAVIA.** Continuar con ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5581-N.zip` relativo a 5580, auditoria append-only, tres documentos, log, manifiesto CRC/SHA256 y SHA externo.

## Pendientes tecnicamente abordables

1. Priorizar cierre funcional de la interaccion **owner Wallet proof + campanas**: hoy se preserva el proof ante incapacidad determinista del backend, pero una falla real despues de `VerifyWalletProof` consume challenge antes de confirmar create/update/disable. Analizar una interfaz transaccional que una prueba con escritura/audit y mutacion owner, o contrato de retry seguro; no cambiar unilateralmente el protocolo de firma Wallet sin pruebas compatibles. Buscar RED con fallo durable y recuperacion, implementar solo si se puede respetar authorization y auditoria.
2. Revisar claims/reconciliacion y acceptance focal Wallet/backend, incluyendo idempotencia de postcommit y permisos owner, para cerrar bloques interconectados en vez de continuar solo correcciones aisladas. Integrar memoria/SQLite/HTTP, pruebas RED/GREEN.
3. Mantener revocacion ordinaria verificada prohibida, fallback estatico, reglas de confianza XFF/proxy, constraints transaccionales, no modificar go.mod/go.sum ni migrations sin necesidad.
4. Pendientes externos: PX1 snapshots originales/aceptacion; PX5.1 topologia proxy/firewall/XFF/roles; PX5.2 Flutter Wallet final/captcha/riesgo/campanas/proof-IP/E2E; PX5.3 custodia/rotacion/aprobacion Ed25519; PX5.4/PX6.1 RPC EVM finality/reorg; PX5.5 SQLite integral concluyente, race general y E2E historicos locales del usuario, SIEMPRE DIFERIDOS.
5. Migracion 069 NOCASE incluida desde 5705 requiere upgrade sobre datos reales al aplicar. Campaign1178 fallo preexistente reproducido en 5705, no tocar revocacion; siete discrepancias de hashes de 5580 sin restauracion ficticia. Go 1.23.2 offline deps v2.

## Ultimo resultado

Ciclos 5781-5790: RED/GREEN owner keyed disable y owner fallback key/CAS; preflight capacidades opcionales en HTTP/admin. E2E real de firma Ethereum y SQLite comprueba challenge preservado tras 503, creacion durable unica y proof de un solo uso. Focal final **164 principales + 152 subpruebas PASS**, `go vet` ocho paquetes y `go build` PASS. SQLite integral/race/E2E largos diferidos. **82% global/18% pendiente (+0 pp), X.5 sin ponderacion, cero hitos generales nuevos cerrados. NO APLICAR TODAVIA.**

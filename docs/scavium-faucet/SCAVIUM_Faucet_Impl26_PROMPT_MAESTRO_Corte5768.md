# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5768

**Base APLICADA: 5580. Ultimo corte GENERADO NO aplicado: 5768. Diferencial acumulativo pendiente 5581-5768. Proxima iteracion 5769. NO APLICAR TODAVIA.** Nombre exacto del siguiente ZIP: `scavium-netgen-phaseX.impl26.iter5581-N.zip` con N >=5769. Comparar SIEMPRE contra 5580, nunca solo contra 5755 o 5768. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` append-only (prefijo de 5755 preservado byte por byte). Tres documentos de continuidad con nombres y ubicacion historicos, log, manifiesto SHA256, verificacion CRC, SHA256 externo y diferencial contra la base.

## Avances reales 5756-5768

- 5756 RED: adaptador de lectura de catalogo dinamico + escritor combinado generico aceptaba claim dinamico aunque el token se deshabilitara antes de su commit; fallo confirmado (un primer timeout fue preparacion Go offline y no se conto como RED).
- 5757 GREEN: para tokens dinamicos, `createClaim` exige escritor transaccional catalog-aware; se preserva compatibilidad de tokens estaticos e idempotencia generica. PASS x3.
- 5758-5759 RED: memoria aceptaba challenges Wallet con CreatedAt futuro tras retroceso de reloj. GREEN: chequeo comun de vigencia temporal para lectura/verificacion/consumo, PASS x3.
- 5760-5761 RED: dos ventanas entre verificacion de firma y commit permitian consumir un challenge antes de emision: claim e inscripcion ERC20. GREEN: doble comprobacion al commit de claim y al callback de registro, PASS x3, sin reservas ni consumo parcial; reintentos validos PASS.
- 5762 barrido selectivo de Faucet, SQLite, HTTP: 186 ejecuciones principales y 74 subpruebas PASS, incluyendo repeticiones -count=2. 5763 build Faucet PASS. 5764 `go vet -tests=false` PASS para ocho paquetes repartidos en dos grupos. El `vet` combinado inicial no concluyo por timeout.
- 5765 revision; 5766-5768 auditoria, continuidad, log, manifiesto y ZIP. Estas etapas documentales no son iteraciones funcionales adicionales.

## Restricciones obligatorias

No correr SQLite integral, race general o E2E prolongados (usuario los ejecuta localmente). No tocar revocacion ordinaria de tokens verificados, fallback estatico, proxy/XFF ni go.mod/go.sum sin motivo. Conservar migracion 069 y validar al desplegar. La falla Campaign1178 existia en 5705. Siete hashes historicos de manifiesto 5580 no coincidentes; no restaurar sin material genuino. Backend Go 1.23.2 offline con deps v2.

PX1 snapshots/aceptacion; PX5.1 topologia real de proxy/firewall/roles; PX5.2 integracion Flutter Wallet/captcha/riesgo/proof-IP/campanas/E2E; PX5.3 Ed25519 custodia y aprobacion independiente; PX5.4/PX6.1 EVM externo finality/reorg; PX5.5 SQLite integral/race/E2E historicos pendientes. **Cero hitos generales nuevos cerrados; tres bloques funcionales focales corregidos. Global historico 82%/18% (+0 pp), X.5 sin ponderacion y porcentajes de hitos no inventados. NO APLICAR TODAVIA.**

# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5755

**Ultima APLICADA 5580. Ultima GENERADA 5755 (NO aplicada). Siguiente 5756. NO APLICAR TODAVIA.** Conservar esquema `scavium-netgen-phaseX.impl26.iter5581-N.zip`, diferencial acumulativo respecto de 5580, y los tres documentos de continuidad con nombres exactos. Auditoria append-only, pruebas focales, log, manifiesto SHA256, CRC y SHA externo.

## Siguientes cierres funcionales prioritarios

1. Revisar consumidores y compatibilidad real de los escritores genericos de claims sin catalogo, sin asumir que deben comportarse igual que los catalog-aware. Enfocar cierres de claims/reconciliacion y contratos Wallet/backend, con pruebas RED/GREEN de escenarios productivos completos, no solo utilitarios perifericos.
2. Verificar los contratos de firma Wallet, cuotas y cooldown en otros caminos de aprobacion/registro con datos historicos y concurrencia. Casing EVM valido: los seis checks SQL atomicos de claims y registro ahora hacen `COLLATE NOCASE`, pero siguen exigiendo ID, firma validada, identidad y consumo unico. No transformar comparaciones generales de direcciones sin pruebas de aislamiento.
3. Mantener el rechazo de evidencia temporal de cuota fuera del bucket en `Store.Allow`, y exigir clase SQLite TEXT en `RateLimitExceededAt`. No alterar arbitrariamente la tolerancia de desfase 1 segundo ya probada.
4. PX1 snapshots historicos originales y aceptacion, PX5.1 topologia proxy/firewall/XFF/roles desplegada, PX5.2 Flutter Wallet final/captcha/riesgo/proof-IP/campanas/E2E, PX5.3 custodia y rotacion Ed25519 con aprobacion independiente, PX5.4/PX6.1 RPC EVM externo con finality/reorg, PX5.5 SQLite integral/race/E2E historicos diferidos por acuerdo. Migracion 069 incluida desde 5705 requiere validacion local de upgrade. Bloqueos externos no impiden continuar otras tareas.
5. Mantener reglas de revocacion verificada: falla Campaign1178 preexistente reproducida en 5705, no ocultar debilitando la politica. Siete hashes historicos de manifiesto 5580 discrepantes; no reparar sin material original. No modificar fallback, red proxy/XFF ni go.mod/go.sum sin motivo tecnico documentado.

## Ultimo resultado

Corte 5741-5755: tres bloques internos focales corregidos con RED/GREEN; prueba SQLite dos handles PASS x5; seleccion cruzada 76 ejecuciones principales y 102 subpruebas PASS, `go vet` ocho paquetes PASS, `go build` PASS. SQLite integral concluyente, race general y E2E prolongados NO ejecutados por acuerdo. Sin hito general nuevo cerrado. Global historico **82% implementado / 18% pendiente**, variacion +0 pp, X.5 sin ponderacion reproducible. **NO APLICAR TODAVIA.**

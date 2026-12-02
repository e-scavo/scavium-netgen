# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5705

**Ultima base efectivamente APLICADA: 5580. Ultima iteracion GENERADA: 5705. Acumulativo PENDIENTE: 5581-5705. Siguiente 5706. NO APLICAR TODAVIA.** No confundir 5693 con base aplicada: fue un corte previo no instalado.

## Reglas obligatorias

- Siempre continuar a partir de ZIP acumulativo 5581-5705 sobre base aplicada 5580. Proximo nombre `scavium-netgen-phaseX.impl26.iter5581-N.zip` con todos los cambios desde 5581; no reiniciar numeracion y no entregar diferencia aislada desde 5693.
- Ciclos internos REALES de codigo/pruebas/correcciones. Mantener auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` **append-only sin cambiar el prefijo historico**, tres archivos `SCAVIUM_Faucet_Impl26_{PROMPT_MAESTRO,HANDOFF,PROXIMA_TAREA}_CorteN.md` bajo docs/scavium-faucet, log, manifiesto SHA256 y checksum externo ZIP.
- Usar Go 1.23.2 offline y zip `scavium-go123-dependencies-impl26-v2.zip`. Tests focales y compilacion/vet; SQLite integral/race general/E2E prolongados DIFERIDOS localmente para el usuario. No afirmar pruebas no ejecutadas.
- Conservar fallback de seguridad, XFF restringido, prohibicion de revocacion ordinaria de activos verificados. No alterar go.mod/go.sum sin necesidad. Cambios de migracion requieren justificacion y pruebas focales.

## Cambios funcionales 5694-5705

1. SQLite: `LastCooldownApprovalAt`, `LastClaimByAddress[AndToken]` y `ListClaimsByAddressPage` ahora reconocen una misma direccion EVM sin depender del casing EIP-55 de datos historicos, usando `COLLATE NOCASE`. La nueva migracion **069_claim_address_nocase_index.sql** conserva el acceso indexado; upgrade e idempotencia de migracion probados. Writer `BEGIN IMMEDIATE` rechaza duplicacion de cooldown con evidencia historica y no reserva idempotencia. HTTP/historial/reapertura SQLite PASS.
2. Wallet/backend: constructor directo con ERC20 `Decimals=256` antes publicaba elegibilidad y admitia claim pese a Config.Validate; ahora helper compartido valida metadata del token en escritor y estado de memoria/SQLite. Límite valido 255 aceptado y HTTP status ambas rutas PASS.
3. RED reproducidos (5694,5696,5699) y GREEN. Regresion cruzada focal: 66 ejecuciones principales, 48 subpruebas PASS, 0 FAIL (incluye -count=2). Migraciones focales PASS; go vet -tests=false ocho paquetes PASS y go build Faucet completo PASS.

## Pendientes y avance

PX1 snapshots historicos reales y aceptacion; PX5.1 proxy/firewall/XFF/roles desplegados; PX5.2 Flutter Wallet completo/captcha/riesgo/proof/IP/campanas/E2E; PX5.3 custodia, rotacion y aprobacion independiente Ed25519; PX5.4/PX6.1 EVM externo/finality/reorg; PX5.5 SQLite integral/race general/E2E historicos del usuario (diferidos). Ningun hito general nuevo cerrado. Global historico 82%/18% (+0 pp), X.5 e hitos individuales sin ponderacion verificable. NO APLICAR TODAVIA.

Anomalia historica heredada: 7 SHA del manifiesto 5580 discordantes con los tests del ZIP 5580 y log 5580 separado, ya recuperado. Conservar evidencia historica sin restauracion especulativa. Manifiestos 5591..5693 son historicos; usar manifest 5705 para estado final. La nueva migracion 069 requiere validacion local antes de aplicacion en produccion.

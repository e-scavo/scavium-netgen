# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5705

**Ultima base realmente aplicada: 5580. Ultimo corte generado: 5705. Acumulativo pendiente NO aplicado: 5581-5705. Proxima iteracion: 5706. NO APLICAR TODAVIA.** Usar Go 1.23.2 offline (dependencias v2), pruebas focales. No correr SQLite integral/race general/E2E prolongados (diferidos para usuario).

## Prioridades funcionales

1. Continuar claims/reconciliacion y contratos Wallet/backend con pruebas RED/GREEN verificables, preferentemente cierres de integracion y no utilitarios marginales. Comprobar aceptacion de metadata/catalogos bajo cambios runtime y condiciones de error, sin alterar fallback ni revocacion ordinaria verificada.
2. Nueva migracion 069 agrega indice NOCASE para direcciones EVM historicas y cambia queries de cooldown e historial. Se verifico upgrade SQLite focal e idempotencia, NO historia masiva ni benchmark ni migracion productiva; planear validacion local de upgrade e historial cuando aplique el usuario.
3. Revisar atomicidad durable, idempotencia, prueba Wallet y politicas runtime al integrar cambios, ademas de casos limite de catalogos multi-token.
4. PX1 snapshots originales/aceptacion; PX5.1 despliegue proxy/firewall/XFF/roles; PX5.3 custodia/rotacion/aprobacion independiente Ed25519; PX5.4/PX6.1 RPC EVM/finality/reorg externo; PX5.2 integracion Flutter Wallet y E2E: documentar como bloqueados externamente y continuar con tareas internas.
5. PX5.5 pruebas SQLite integral concluyente, race general y E2E historicos diferidos para el usuario, no ejecutarlos en intervenciones internas.

## Validaciones presentes

RED real en casing EVM (5694), regresion plan indice (5696), metadata token invalida (5699); GREEN focal/reapertura HTTP/upgrade y frontera ERC20 255. Barrido focal final 66 ejecuciones principales y 48 subpruebas PASS; vet ocho paquetes PASS; build Faucet PASS. Sin fallas finales. No cambiar go.mod/go.sum.

Histórico global 82% implementado/18% pendiente (+0 pp), X.5 sin ponderacion verificable. Mantener tres documentos exactos, log, manifiesto SHA256, ZIP CRC, SHA256 externo, auditoria append-only. Siguiente ZIP `scavium-netgen-phaseX.impl26.iter5581-N.zip`, diferencial acumulativo completo contra la base aplicada 5580; conservar todos los cortes 5581-5705. Siete hashes historicos del manifiesto 5580 difieren del ZIP original: preservar evidencia sin inventar reemplazos.

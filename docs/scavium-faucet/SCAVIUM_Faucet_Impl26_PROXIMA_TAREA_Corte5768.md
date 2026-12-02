# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5768

**APLICADA 5580; GENERADA NO aplicada 5768. Proxima 5769. NO APLICAR TODAVIA.** ZIP siguiente `scavium-netgen-phaseX.impl26.iter5581-N.zip`, diferencial acumulativo completo desde 5580. Tres docs exactos, auditoria append-only, manifiesto, log, CRC y SHA externo.

## Prioridades reales para continuar

1. Revisar rutas persistentes y genericas de claims/reconciliacion que todavia carecen de verificaciones atomicas equivalentes, evitando cambiar los contratos de adaptadores estaticos; probar RED/GREEN contra pagos, idempotencia y carreras reales. La ruta dinamica sin fence se niega desde 5757: no volver a habilitar el fallback inseguro.
2. Validar consistencia entre tiempos de emision/consumo de challenges Wallet en otros caminos de registro y lectura. El servicio en memoria ahora comprueba fecha efectiva tanto en verificacion como en commits. Preservar firma Ethereum real, TTL, unicidad y consumo unico.
3. Buscar cierres funcionales amplios PX5.2/claims/reconciliacion con tests focales de integracion HTTP y SQLite, no una sucesion de endurecimientos marginales. Mantener la politica de revocacion verificada.
4. Pendientes externos: PX1 snapshots originales y aceptacion; PX5.1 proxy/firewall/XFF/roles desplegados; PX5.2 Flutter Wallet final/captcha/riesgo/proof-IP/campanas/E2E; PX5.3 custodia y rotacion Ed25519/aprobacion independiente real; PX5.4/PX6.1 EVM externo reorg/finality; PX5.5 SQLite integral/race/E2E historicos del usuario. Migracion 069 con upgrade SQLite real al aplicar.
5. Campaign1178 FAIL preexistente en 5705; no maquillar ni romper revocacion. Siete hashes manifest 5580 historicamente inconsistentes; no inventar material. No modificar fallback, proxy/XFF, go.mod ni go.sum sin necesidad. Seguir Go1.23.2 offline deps v2.

## Resultado ultimo corte

5756-5768: cinco pruebas RED reproducidas, todas GREEN; 186 ejecuciones principales +74 subpruebas PASS entre Faucet/SQLite/HTTP; vet ocho paquetes PASS en dos lotes; build Faucet PASS. Timeout inicial de preparacion y `go vet` combinado NO concluyentes. SQLite integral, race general y E2E prolongados DIFERIDOS por acuerdo. Tres bloques internos cerrados, ningun hito general completo nuevo. **82% implementado/18% pendiente (+0 pp); X.5 sin ponderacion. NO APLICAR TODAVIA.**

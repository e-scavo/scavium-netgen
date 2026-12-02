# SCAVIUM Faucet - Impl26 - PROXIMA TAREA corte 5672

**Ultima base efectivamente aplicada: 5580.** **Ultima iteracion generada: 5672; ZIP acumulativo PENDIENTE 5581-5672.** Base anterior incremental generado 5581-5645, corte intermedio completo 5581-5656 NO APLICADOS. Proxima iteracion **5673**. **NO APLICAR TODAVIA.** Go 1.23.2 offline. Conservar numeracion, formato de entrega y TODOS los cambios desde 5581. SQLite integral, race general y E2E prolongados diferidos por acuerdo.

**Siguiente iteracion 5673.** Identificar y cerrar otro bloque sustantivo de claims/reconciliacion (especialmente exactitud transaccional y errores de persistencia); seguir con contratos Wallet/campaign si surgen tareas independientes. Mantener el writer SQLite como autoridad: no asumir que la cuota de aceptaciones del adaptador memoria equivale a limitacion durable de intentos o que funciona multiproceso. No anunciar nuevos cierres generales sin prueba de aceptacion real.

**Avances cerrados:** (1) un unico reloj UTC por respuesta de elegibilidad Wallet para presupuesto/cooldown en memoria y SQLite; (2) cuotas de aceptaciones por IP/huella/direccion token-scoped y atomicas en adaptador memoria, con idempotencia, rollback de reloj y 429 HTTP probados. RED/GREEN y barridos focales documentados en logs de cortes 5656 y 5672.


## Hitos, porcentajes y bloqueos

- **PX1:** snapshots historicos reales y aceptacion externa pendientes.
- **PX5.1:** operacion real proxy/firewall/XFF/roles pendientes; pruebas nginx locales no sustituyen topologia desplegada.
- **PX5.2:** backend Wallet/cooldown/cuotas reforzado. Pendiente integracion Flutter Wallet completa, captcha, riesgo, proof/IP, campanas y aceptacion E2E.
- **PX5.3:** aprobacion independiente, custodia, rotacion y operacion real de firmantes Ed25519 pendientes.
- **PX5.4 y PX6.1:** RPC EVM externo, finality, reorg y aceptacion con nodo real pendientes.
- **PX5.5:** SQLite integral concluyente, race general y E2E prolongados/legados corren localmente por el usuario, aun diferidos.
- Global historico **82% implementado / 18% pendiente**; variacion formal +0pp vs 5645/5656. X.5 no ponderado, porcentajes individuales y porcentaje funcional separado sin ponderacion historica reproducible. No inventar incrementos. **Cero hitos generales nuevos cerrados**, dos bloques internos cerrados.
- Riesgos heredados: 7 pruebas del ZIP 5580 con hashes discordantes del manifiesto del corte 5580 y un log externo recuperado; NO sustituir esos archivos sin versiones verificables. Manifiestos historicos documentan sus cortes, no hashes del estado final evolucionado. La auditoria es append-only: verificar prefijo de 5645 y 5656 identico byte por byte.
- No alterar fallback de seguridad ni permitir revocacion ordinaria de activos verificados. No alterar go.mod/go.sum sin causa.

## Empaquetado siguiente

El usuario aplico solamente 5580. Generar SIEMPRE un ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5581-N.zip` y comparar el arbol final **byte por byte** contra el ZIP original 5580. Preservar archivos de todos los cortes hasta 5672 (incluidos documentos de corte y manifiestos historicos). Incluir 3 documentos exactos `SCAVIUM_Faucet_Impl26_{PROMPT_MAESTRO,HANDOFF,PROXIMA_TAREA}_CorteN.md` dentro de `docs/scavium-faucet/`, log, manifest, auditoria append-only. Verificar CRC, hashes de cada payload, prefijo de auditoria y SHA256 externo del ZIP. No pedir aplicar hasta cierre funcional general suficiente.

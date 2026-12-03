# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5906

**ULTIMA BASE APLICADA 5822. Ultima GENERADA 5906 NO aplicada. Proxima 5907.** Acumulativo `5823-N` respecto de 5822; continuar desde el codigo final de 5906, no desde el 5892 sin estos cambios.

## Prioridades desbloqueadas

1. Revisar otra vez integraciones de seguridad/claims, especialmente limites de proof-IP y blocklist con adaptadores/proxy opacos sin ampliar unilateralmente el trust model. La IP blocklist ya normaliza aliases; la compatibilidad con filas antiguas se resuelve en lectura y removal. Medir su costo focalmente si es posible, antes de optimizarla sin datos.
2. Claims/reconciliacion: buscar RED reproducible de receipt, cancelacion, version y reorg/finality simulados; efectuar implementacion y regresion focal sin suite integral.
3. Verificar los contratos historicos keyed de admin/Wallet bajo reapertura de SQLite, sin perder audit ni challenge.
4. Pendientes EXTERNOS: PX1 snapshots/migracion 069 sobre datos reales; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter Wallet/captcha/riesgo/proof-IP/E2E; PX5.3 Ed25519 independiente; PX5.4/PX6.1 RPC real finality/reorg; PX5.5 SQLite integral/race/E2E prolongados DIFERIDOS.

## Verificaciones y reglas

RED 5893/5895/5896/5898/5902 guardados, GREEN correspondientes; integracion real servicio claims SQLite x2 PASS; regresion SQLite x3, claims x2, abuse/iputil x2 PASS; vet seis paquetes, build y gofmt PASS. No existe cierre integral ni validacion desplegada. Documentos actuales HANDOFF/PROMPT/PROXIMA_TAREA Corte5906 y auditoria append-only; incluirlos en siguiente ZIP y reconstruir desde 5822. Historial de logs/hashes 5822 preservado. Global 82%, X.5 no ponderado, NO APLICAR TODAVIA.

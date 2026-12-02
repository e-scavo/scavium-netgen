# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5822

**Ultima base aplicada 5580. Ultimo acumulativo generado 5581-5822, NO APLICADO. Siguiente iteracion 5823.** Mantener nomenclatura `scavium-netgen-phaseX.impl26.iter5581-N.zip` y toda la diferencia desde 5580, no solo el ultimo corte. Iterar realmente codigo/pruebas/correcciones y preservar auditoria append-only + tres archivos de continuidad.

**Corregido en este corte:** pruebas historicas 1175/1178/1183/1184/1186/1187 alineadas con proteccion ordinaria de tokens verificados y firma extraordinaria Ed25519. El cambio es SOLO TEST, sin tocar logica productiva. PASS focal x4, 1187 x3, vet parcial, build total. No repetir el error historico de esperar `DisableTokenWithAudit` exitoso sobre token verificado. No debilitar autoridad ordinaria.

**Prioridades:** (1) contracto de reintento Owner Wallet luego de COMMIT y perdida de HTTP con recibos durable keyed/CAS; (2) casos concretos de claims/reconciliacion y finality focal sin infraestructura externa; (3) integracion Flutter Wallet cuando esten disponibles fuentes/entorno; (4) aceptacion real y custodia independiente de Ed25519, proxy/firewall, RPC EVM externo. Bloqueos externos no impiden continuar con independientes.

**Diferir siempre** SQLite integral concluyente, `go test -race` general y E2E prolongados (ejecucion local del usuario). Mantener fallback, politica de proxy, revocacion de tokens verificados, go.mod y go.sum. Migracion 069 requiere validacion local con datos reales. Global historico 82%/18%, X.5 sin formula; no inventar incrementos. Siete discrepancias historicas del manifiesto 5580 permanecen registradas. NO APLICAR TODAVIA salvo cierre funcional suficiente en siguientes cortes.

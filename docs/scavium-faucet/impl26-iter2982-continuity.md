# SCAVIUM Faucet — continuidad implementación 26, corte 2982

- Base aplicada por el usuario: **2822**. Diferencial acumulativo sin aplicar: **2823–2982**.
- Hitos 2980–2982: firma → journal duradero de prueba → `eth_sendRawTransaction` HTTP real; corrección del adaptador RPC que antes ignoraba el hash devuelto; rechaza hash diferente o `null`, conserva intento firmado y bloquea segundo envío.
- Pruebas focalizadas x3, suite completa `chain` y `go vet chain`: PASS en entorno Go 1.23.2 offline.
- Estado histórico estimado **82% implementado / 18% pendiente**, sin nueva calibración. **0/46 E2E certificados**.
- Pendiente: integración de journal SQLite y ACK de worker extremo a extremo; reorg/finality en nodo EVM controlado; PX1.3; PX6.1 y 46 E2E; pruebas generales/race antes de cierre.
- **No solicitar aplicar todavía**: continuar iteraciones amplias sobre el acumulativo, documentar resultados reales y no atribuir certificación externa a simulaciones.

# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5720

**Base efectivamente APLICADA 5580; ZIP acumulativo PENDIENTE 5581-5720; ultima generada 5720; proxima 5721; NO APLICAR TODAVIA.** Reconstruir usando ZIP 5580 + 5581-5720; siguiente salida `scavium-netgen-phaseX.impl26.iter5581-N.zip` y auditoria append-only. Go 1.23.2 offline, deps v2. Mantener SQLite integral/race general/E2E largos diferidos para usuario.

## Prioridades siguientes

1. Proseguir contratos Wallet/backend y claims/reconciliacion con cierres funcionales verificables. El escritor moderno revisa snapshot de metadata/amount dinamico bajo bloqueo SQLite. Auditar/adaptar cuidadosamente **entrypoints legacy** y sus consumidores sin romper compatibilidad, pruebas antiguas ni fallback. Preservar replays historicos, idempotencia y una sola consumicion de prueba Wallet.
2. Elegibilidad SQLite lee ahora cuota durable por direccion sin consumirla; IP/fingerprint no evaluables en status sin metadatos de solicitud. Verificar efectos de politicas runtime, multiples tokens y rechazos ante registros corruptos; nunca divulgar un estado autorizado como compromiso de pago garantizado. SQLite writer sigue autoritativo.
3. Fallo `TestCampaign1178VerifiedActivationClaimAndRevocation` por `token disable authority conflict` es **preexistente** en corte 5705 (prueba de control reproducida). No modificar reglas de revocacion ordinaria de tokens verificados ni inventar correccion. Investigar separadamente si hay aprobacion arquitectonica futura.
4. Migracion 069 NOCASE incluida desde 5705 requiere validacion local de upgrade e historial con datos propios al aplicar. PX1 snapshots originales/aceptacion, PX5.1 proxy/firewall/XFF/roles desplegados, PX5.2 Flutter Wallet final/E2E, PX5.3 Ed25519 custodia/rotacion/aprobacion independiente, PX5.4/PX6.1 nodo EVM externo/finality/reorg y PX5.5 suites largas del usuario continúan abiertos.

**Resultados 5706-5720:** RED de metadata dinamica y cuota SQLite; GREEN y pruebas focales con Go -count=2: 174 ejecuciones principales y 82 subpruebas PASS. `go vet -tests=false` ocho paquetes y `go build ./cmd/scavium-faucet/...` PASS. SQLite integral/race general/E2E prolongados diferidos. Porcentaje global historico 82%/18% sin cambio (+0 pp); X.5 no ponderado, sin porcentajes inventados.

Conservar los tres documentos de corte, log de validaciones y manifiesto SHA256, comprobar CRC+SHA del ZIP, diferencial completo vs 5580, prefix de auditoria y SHA externo. Siete hashes historicos del manifiesto 5580 discrepantes sin restauracion especulativa. Solo recomendar aplicar si se alcanza cierre funcional suficientemente general.

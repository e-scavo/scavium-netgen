# Handoff — Faucet Implementación 26, corte 6563

## Estado de referencia

- DEV input: ZIP operador completo `scavium-netgen-phaseX.impl26.iter6562.1.implementado.zip`.
- TESTNET sigue en binario funcional 6562, SHA256 `56c1793477814d4100582fcb2b5224895375453df700b868e839ab9b8f97ceda`, PID observado 698846 al desplegar; no inferir que PID continúe sin leer VPS.
- Token SCTEST1 ID `sctest1`, contrato `0xE8169c2f1285302629a0a99cb852a9f9829047e9`, owner `0x22d35d752a4204cc58e3fa93e944a8cced35c310`, campaña real `sctest1-pilot-1` disabled, BudgetWei 2000000000000000000.
- GET financiero firmado: un HTTP 503 5.020s con request_id `412b306bfcdc398188edac8d91b5d4f5`, luego HTTP 200 `unfunded` 0 SCTEST1 y 0 SCV; incidentemente no se conoce SQLite extended code del 503.

## Cambio 6563

- Go `campaign_funding_6562.go`: pasar logger del router a `verifyWalletOwnerProof` GET; POST CheckWalletProof registra infra 503 y adapter ausente con metadata sanitizada. No registra rechazos criptográficos, ni cambia respuestas públicas.
- Tests Go: inyección de SQLITE_BUSY_SNAPSHOT 517, LOCKED 262, BUSY 5, otros, rechazo de firma, secreto/redacción, correlación request_id, propietario distinto HTTP404 y lectura autorizada intacta.
- Inspector readonly para saldo y chain ID en VPS, con expected SHA256 del proceso; consulta exclusivamente `GET /admin/wallet` local, `eth_chainId`, `eth_gasPrice`, `eth_getBalance` y `eth_call balanceOf`. No ejecuta transferencias.
- Historial 6562.1 preservado mediante tres preimágenes y shadow cross-FS. QA y entrega indicados en log 6563. No se hizo operación remota.

## Bloqueos y próximo paso

1. Aplicación 6563 en DEV y focal PASS de operador.
2. Decidir despliegue supervisado 6563 en TESTNET con backup y SHA actual; no despliegue desde esta tarea.
3. Repetir solo consulta financiera firmada Wallet (challenge nuevo). Si falla, correlacionar el nuevo `request_id` con `wallet proof storage diagnostic 6560` e identificar SQLite code. No repetir prueba indefinidamente.
4. Permiso owner negativo real por cuenta alternativa, lectura GET solamente; no exponer firmas o query URL.
5. Antes de financiación, consulta independiente chain ID 1987374788, distribuidor, SCTEST1/SCV on-chain y solvencia de campaña. Solicitar autorización expresa, separado para tokens y gas. No ejecutar POST depósitos ni activar ni reclamar por ahora.

Histórico 82% / 18% sin recalcular; priorizar cierre funcional.

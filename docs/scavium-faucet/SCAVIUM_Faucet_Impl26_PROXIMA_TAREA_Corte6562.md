# PRÓXIMA TAREA — Impl26 PhaseX DEV 6562

1. Operador aplica incremental 6562 encima del último 6561.1 completo. Ejecución DEV: `bash scripts/check-impl26-functional-6562.sh` y `python3 scripts/impl26/verify_impl26_delivery_6562.py --check-cut-6562`, registrar salida final 0. No volver a editar fuentes selladas con gofmt/VSCode después del manifiesto.
2. Anunciar al chat SCAVIUM Wallet Phase 10 impl16.3 contrato `SCAVIUM_Faucet_Impl26_FUNDING_WALLET_API_Corte6562.md`. Implementar pantalla financiera y uso de firma nueva por operación en repositorio Flutter, separadamente: budget, acreditado token, pending/confirmed, saldo token atribuible, gas SCV acreditado, gastado, pendiente, disponibles, `affordable_claims` y mensajes de fondos insuficientes. No exponer token admin.
3. TESTNET sigue binario 6561. Cuando operador autorice despliegue de 6562, primero compilar amd64, plan Phase30, comprobar rollback/backup/config sin cambios, ejecutar una vez, smoke, comprobar migraciones 112/113 y que `sctest1-pilot-1` no cambió ni se habilitó.
4. **Sin transferir fondos**, realizar GET financiero owner firmado en TESTNET: token acreditado 0, gas atribuido 0, budget 2e18, solvent y disponibilidad coherentes; verificar rechazo de otro owner, 401 proof replay, 409 tx double credit en fixture aislado, no contra fondos reales.
5. Solicitar **autorización explícita independiente** para depósito SCTEST1 (máximo 2 unidades) y SCV gas con cuota actualizada. Al aprobarse, efectuar desde Wallet dueño solo un transfer ERC20 directo, registrar hash validado y confirmado; luego SCV directo, registrar; validar identidad, saldos exactos, ninguna doble acreditación; snapshot financieramente solvente.
6. Solicitar autorización expresa adicional para `enabled=true`; activar via PUT firmado owner, reclamar 1 SCTEST1 por vez con `campaign_id=sctest1-pilot-1`, conciliar on-chain Transfer, gas real y restante. Verificar que cuenta ajena no administre ni consuma reservas. No repetir POST incierto de transferencia o reclamo sin inspección de estado.

## Alertas

Toda reserva es offchain sobre un firmante compartido: movimientos del firmante fuera del sender pueden crear insolvencia; el guard bloquea nuevas salidas. Quote gas = 3 × 100000 × precio sugerido; no garantía futura. Sin sponsor/refund/escrow físico, reorg-monitor de depósitos previos ni Web/Flutter UI en este ZIP. No Mainnet.

**Estado de salida 6562:** cortar en DEV; TESTNET todavía 6561; primer reclamo ERC20 y financiación real pendientes de autorización. 82%/18% histórico sin recalcular.

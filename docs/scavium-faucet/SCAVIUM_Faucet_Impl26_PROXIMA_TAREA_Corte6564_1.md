# Próxima tarea — SCAVIUM Faucet 6564.1
1. Validar en DEV: `GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6564-1.sh`.
2. Comprobar `python3 scripts/impl26/verify_impl26_delivery_6564_1.py --check-cut-6564-1`.
3. Aceptar 6564.1 solo si pasan ambos y no aparecen alteraciones del ZIP completo.
4. Luego preparar despliegue Phase30 de **binario funcional 6564** a TESTNET (hoy 6563), con plan, backup y smoke; ningún depósito/activación/reclamo.
5. Sincronizar contrato `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_IMPL19_API_Corte6564.md` con Wallet impl19 tras despliegue.
6. Evitar nuevos incrementales si no existe defecto funcional demostrado.

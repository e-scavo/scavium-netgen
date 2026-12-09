# NEXT - Impl26 PhaseX Corte 6561.1

1. Aplicar 6561.1 en DEV sobre el ZIP completo 6561 del operador. Ejecutar `bash scripts/check-impl26-functional-6561-1.sh` y `python3 scripts/impl26/verify_impl26_delivery_6561_1.py --check-cut-6561-1`: salida 0, SHA256 y cadena append-only PASS. El runner anterior 6561 también debe pasar en su sección documental con el nuevo corte. Código Go productivo de 6561 permanece idéntico; no repetir suite pesada.
2. Antes de otro POST Wallet: transferir únicamente `scripts/impl26/inspect_owner_campaign_6561_readonly.py` y ejecutar en VPS como root contra `/var/lib/scavium-faucet/scavium-faucet.db` con `--pid "$(systemctl show scavium-faucet -p MainPID --value)" --campaign-id sctest1-pilot-01 --token-id sctest1`. Confirmar identidad de DB, ausencia o presencia real, auditoría y recibos; si INCONCLUSIVE o existente, detener repetición.
3. Con ausencia confirmada y DEV PASS, planificar y ejecutar despliegue supervisado binario 6561 en TESTNET con migrador Phase30, verificación de build/binario SHA, respaldo consistente SQLite y rollback. TESTNET hoy en binario 6560 hasta operación aprobada.
4. Solo entonces POST propietario una vez: `sctest1-pilot-01`, `sctest1`, `public`, `2000000000000000000` base units, `enabled=false`, sin fechas. Verificar HTTP201 + GET con challenge fresco; verificar aislamiento de otra cuenta, auditoría/recibo, sin activar/financiar.
5. Si vuelve 503: recolectar request_id y `owner campaign storage diagnostic 6561` (sin proof, signatures ni URL). No repetir a ciegas; diagnosticar etapa y SQLite exacto.

Hito real aún pendiente. 82%/18% histórico sin cambio. No redeploy ERC20, registro ni aprobación SCTEST1.

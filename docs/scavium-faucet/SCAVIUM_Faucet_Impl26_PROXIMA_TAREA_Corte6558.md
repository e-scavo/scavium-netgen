# SCAVIUM Faucet — PRÓXIMA TAREA, corte 6558

## 1) Aplicación única en DEV sobre ZIP COMPLETO 6555

El operador ya confirmó **6555 APLICADO** con 66 PASS, SHA16/16, resultado 0. Extraer UNA VEZ el diferencial `6556–6558` desde el padre de `scavium-netgen/` y ejecutar:

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
 set -e
 bash scripts/check-impl26-functional-6556-6558.sh
 python3 scripts/impl26/verify_impl26_delivery_6558.py --check-cut-6558
) 2>&1 | tee /tmp/scavium-impl26-6556-6558-dev.log
echo "Resultado final: ${PIPESTATUS[0]}"
```

Resultado esperado: tests focales **dos pasadas PASS** + manifiesto SHA y auditoría histórica PASS, resultado 0. No suite integral/race ni build/deploy de Faucet. Si falla, enviar log sin secretos y corregir como `6558.1` antes de seguir.

## 2) Aceptación real PX1 y PX6.1, solo por decisión operativa

- PX1: la migración legacy no aplica para esta primera instalación si no existió otra base anterior. La nueva herramienta `rehearse_px1_first_install_restore_6556.py` permite una **restauración aislada y reversible en /tmp** de backup offline existente, `--plan` sin DB y `--execute` únicamente con confirmación y copia privada. Leer `SCAVIUM_Faucet_Impl26_PX1_RESTORE_Corte6556.md` antes de emplear datos reales. No pedir DB en chat; backup/restauración real del servidor todavía por aceptar.
- PX6.1: leer `SCAVIUM_Faucet_Impl26_PX61_PROCEDIMIENTO_Corte6557.md`. El wrapper 6557 reúne la captura 6549 y ECDSA 6550 en una sola aceptación supervisada, exige root y prueba criptográfica de ambos RPC. Se usa **solo después de plan operativo y autorización expresa**; no correrlo automáticamente tras extraer el ZIP en DEV. No repetir pagos, roles, reinicios ni cuarentenas. Independencia administrativa/finality formal siguen pendientes incluso con PASS ECDSA.
- No subir evidencias JSON, `env`, SQLite, credenciales ni wallets a chat.

## 3) Flutter y pendientes generales

**Wallet Flutter Testnet MVP en paralelo, NO después de un supuesto 100% del Faucet.** Para comenzar cambios reales de Dart traer el ZIP del proyecto Flutter actual **sin secretos ni claves**, como repo aparte; el ZIP `scavium-netgen` no incluye `pubspec.yaml`. El contrato público y preflight de Faucet 6553 ya están preparados. Priorizar creación/restauración segura de wallet, saldo SCAV, envío/recepción, configuración Chain ID, consulta Faucet progresiva y sus pruebas focales. No alterar contratos productivos o pagos sin coordinación.

PX5.1 custodia segregada, PX5.3 hardware, PX5.4 segunda VPS **Faucet** antes de Mainnet, PX5.5 integral/race diferidas, PX1 snapshot auténtico y PX6.1 credenciales/finality. Global 82%/18% histórico, X.5 no calculado. Próximo 6559 después de confirmación DEV del operador.

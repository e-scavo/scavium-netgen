# Próxima tarea — SCAVIUM Faucet Impl26, después de 6565

Fecha: 2026-12-10. El depósito original ya existe on-chain; el trabajo pendiente consiste en reconocerlo mediante el flujo normal tras desplegar la corrección.

## 1. Validación DEV

Aplicar una sola vez el incremental acumulativo 6565 sobre la base completa aplicada 6564.1. Desde la raíz del repositorio:

```bash
set -o pipefail
(
  set -e
  GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6565.sh
  python3 scripts/impl26/verify_impl26_delivery_6565.py --check-cut-6565
) 2>&1 | tee /tmp/scavium-impl26-6565-dev.log
resultado=${PIPESTATUS[0]}
echo "Resultado final: $resultado"
```

Si el entorno requiere más tiempo, usar `GO_TEST_TIMEOUT=240s` sin modificar el runner. No sellar de nuevo hashes para ocultar diferencias. El diagnóstico de integridad identifica la ruta relativa y los SHA discrepantes.

## 2. Despliegue posterior, cuando el operador lo autorice

Usar exclusivamente `scripts/migrate-scavium-faucet-phase30.sh`, su plan y protocolo existentes. Compilar el binario desde DEV validado; guardar SHA256; realizar backup SQLite comprobado; revisar rollback; desplegar supervisadamente y verificar binario ejecutado, Health, Ready, API pública y autorización administrativa. No sustituir ni recrear la base. 6565 no incorpora migraciones nuevas.

La identidad de red, política de depósito y campaña se debe consultar nuevamente después del despliegue. Los valores históricos de configuración no sustituyen la respuesta de la instancia activa.

## 3. Aceptación controlada de acreditación, con autorización específica

1. Mantener deshabilitada `sctest1-pilot-1`.
2. Consultar funding con firma de propietario y challenge nuevo. Obtener `deposit_policy` vigente; cotejar chain ID 1987374788, contrato SCTEST1 y destinatario de la transferencia existente.
3. Confirmar que Wallet conserva el journal del depósito original de 2 SCTEST1. TX: `0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122`.
4. Tras autorización de **acreditación**, obtener otro challenge y registrar ese mismo hash por `POST /api/v1/wallet/campaigns/sctest1-pilot-1/funding/deposits`, `asset=erc20`, con proof nuevo y política actual. No retransmitir el token.
5. Con HTTP 201, refrescar funding con otro challenge. Si el resultado es `credited_chain_snapshot_pending`, el crédito ya es durable: recuperar el snapshot y no volver a enviar fondos.
6. Si llega 409 por duplicado, comprobar el crédito existente; no tratarlo como necesidad de transferir. Si llega 422/503, conservar request ID, UTC y código para correlación con el diagnóstico interno. No corregir SQLite a mano.
7. Comprobar crédito ERC-20 exacto `2000000000000000000` atribuible a la campaña una sola vez y campaña todavía deshabilitada. El presupuesto lógico y el saldo global del distribuidor son conceptos distintos de ese crédito.

## 4. Hito posterior

Una vez aceptada la acreditación ERC-20, acordar separadamente financiación SCV para gas, su acreditación, activación y primer reclamo real. No usar la aceptación del depósito como autorización para esos pasos. El saldo nativo global del distribuidor tampoco acredita automáticamente gas a esta campaña.

Actualizar auditoría y X.5 con evidencia efectiva. Mantener pendiente la aceptación real hasta observarla; no crear una nueva iteración Faucet si no aparece un defecto demostrado. No modificar Wallet si la API existente impl21.2 permite completar el flujo normal corregido.

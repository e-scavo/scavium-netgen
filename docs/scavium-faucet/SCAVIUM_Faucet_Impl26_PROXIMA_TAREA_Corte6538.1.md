# SCAVIUM Faucet — Próxima tarea tras correctivo 6538.1

## Acción inmediata DEV
1. Aplicar `scavium-netgen-phaseX.impl26.iter6538.1.correctivo.zip` sobre el ZIP completo **6538** que el operador ya aplicó.
2. Desde raíz del repositorio ejecutar:

```bash
set -o pipefail
bash scripts/check-impl26-px61-6538.1.sh 2>&1 | tee /tmp/scavium-impl26-6538.1-dev.log
echo "Resultado final: ${PIPESTATUS[0]}"
```

3. Si PASS, también se puede volver a verificar los dos runners originales `check-impl26-functional-6529-6533.sh` y `check-impl26-functional-6534-6538.sh` (ambos contienen dos pasadas) si se desea validar cobertura original. No hacer `sudo`, no hacer `go test ./...` ni race.
4. Enviar el log y ZIP completo actualizado tras aplicar la corrección. No hay motivo para volver a desplegar binario 6524 TESTNET.

## Por qué
Cuatro errores en tests PX6.1 se debían a fixture canónico sin `eth_getTransactionByHash`; el fixture de reorg también estaba desactualizado. Nuevo runner verifica ambos comportamientos. No se modificó el código funcional de Faucet ni la allowlist RPC.

## Después de validar
Continuar iteraciones principales **6539+** sobre base efectiva confirmada, avanzando PX1/PX5.4/PX6.1 según evidencias reales disponibles y otros hitos independientes. Mantener suite integral y race diferidas, y no generar pagos nuevos.

**Estado histórico:** 82% global, 18% pendiente; 0 hitos generales nuevos cerrados, PX X.5 sin cambio auditable.

# SCAVIUM Faucet — Próxima tarea tras Corte 6545

## 1. Aplicación DEV del diferencial 6542–6545

Sobre el ZIP completo confirmado **6541**. Sin sudo, sin red externa:

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
bash scripts/check-impl26-functional-6542-6545.sh 2>&1 | tee /tmp/scavium-impl26-6542-6545-dev.log
echo "Resultado final: ${PIPESTATUS[0]}"
```

Compartir log, no es necesario `make build` ni `go test ./...` por estos scripts; suite integral y race diferidas.

## 2. PX6.1 — primera aceptación real con dos RPC configurados

Leer `SCAVIUM_Faucet_Impl26_ACEPTACION_PX61_PX1_Corte6545.md` para comandos exactos. Copiar el verificador 6500 y puente 6542, instalar ambos root-only y ejecutar `--plan`. El plan nunca contacta RPC ni revela URLs. Sólo si el plan es PASS, revisar necesidad de `--allow-http-rpc` (únicamente privados) y después ejecutar observación real con `--execute --confirm OBSERVE_PX61_6542 --evidence-file ...` en ruta **nueva**, directorio 0700 root-only. No enviar archivo JSON privado ni URLs/secretos al chat. Enviar resultado estructurado no sensible para la aceptación.

## 3. PX1 y otros cierres independientes

Buscar una SQLite legada verdaderamente histórica y consistente en backup seguro; usar `inspect_px1_legacy_source_6544.py` sobre la COPIA offline (mode 0600), no producción. Si es candidata de un prefijo anterior, aplicar el rehearsal CLI Go `accept-impl26-px1-legacy-upgrade-6491.py` sin tocar la DB viva. Si no hay fuente genuina, continuar con PX6.1 y los demás hitos; no inventar muestra legada.

## Límites pendientes

PX5.4: failover distribuido espera segunda **VPS Faucet** (no falta segundo RPC); los dos reclamos pausados ya fueron investigados históricamente y su conservación en cuarentena está aceptada. PX5.1 constancia de bóveda, PX5.2 alta de MetaMask en red SCAVIUM, PX5.3 hardware/custodios, PX5.5 integrales/race diferidas. No nuevos pagos, reinicios, escrituras SQLite, ni POST administrativos para la aceptación. Próxima iteración principal **6546**. Global histórico **82%** / pendiente **18%**; X.5 no ponderado.

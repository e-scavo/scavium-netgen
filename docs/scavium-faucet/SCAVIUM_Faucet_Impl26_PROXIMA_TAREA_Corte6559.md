# SCAVIUM Faucet — PRÓXIMA TAREA — Corte 6559

## Aplicar en DEV y validar

Base: ZIP completo DEV 6558 aplicado y validado (54/54 focales, SHA 15/15 PASS, exit 0). Aplicar solo el ZIP diferencial acumulativo 6559 desde el directorio padre de `scavium-netgen/` una única vez. En DEV:

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
  set -e
  bash scripts/check-impl26-functional-6559.sh
  python3 scripts/impl26/verify_impl26_delivery_6559.py --check-cut-6559
) 2>&1 | tee /tmp/scavium-impl26-6559-dev.log
printf 'Resultado final: %s\n' "${PIPESTATUS[0]}"
```

No ejecutar suite global/race ahora. Si FAIL, no desplegar ni iniciar 6560; corregir en subiteración 6559.1. Si PASS, reportar salida y ZIP completo DEV 6559. El 6559 modifica código Go productivo, **requiere build y despliegue supervisado para surtir efecto en la VPS TESTNET**; aplicar en DEV no cura el binario desplegado.

## Aceptación real

Tras DEV PASS y aprobación explícita para desplegar: preparar plan con respaldo SQLite consistente, binario actual/versión, build y rollback, ventana de systemd y health/ready. No reiniciar ni alterar TESTNET automáticamente. Validación con la misma Wallet Desktop y desafío NUEVO firmado por cada consulta; varios intentos GET deben dar 200 y lista vacía si no hay campañas. Si vuelve a fallar, usar `request_id` para revisar errores del store sin exponer challenge, firma, query ni secretos. Causa `SQLITE_BUSY_SNAPSHOT` probable pero todavía no probada.

No repetir registro/claim/approve de SCTEST1 (publicado), ni crear campañas para diagnosticar el GET. La creación real de campaña y financiación requieren gates propios. Continuar Flutter Phase 10 en chat paralelo y mantener aceptación PX1/PX6.1 independiente.

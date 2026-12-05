# Testing: diagnostico no sensible del flujo de claim (6488.13)

## Evidencia operativa de entrada

- 2026-12-05T00:21:06Z: POST `/api/v1/claim`, HTTP 500 `claim_unavailable`, 10.002 s; `request_id=68a9d95f10b24ab2ca56c80cdfff56ba`, captcha_token_present=true, idempotency_key=true. Ninguna fila observada en `requests` o `abuse_signals` para wallet descartable.
- Turnstile visible y challenge completado en el navegador; esto NO acredita verificacion positiva en backend.
- Desde usuario de servicio, Cloudflare responde al POST invalido en 53ms con curl y en 32-75ms con Go. **No** hay prueba de causa exacta de timeout.
- 2026-12-05T00:30:46Z: worker falla con `release reconciliation fence: context deadline exceeded`; systemd reinicia. Incidente independiente no resuelto.

## Salida nueva (solo servidor)

Un rechazo o aceptacion de claim registra, junto al request_id existente:

- `diagnostic_stage`: nombre fijo de primera etapa principal con error (ej. `captcha_verify`, `risk`, `persistence`, `enqueue`), o ultima etapa observada / `read_service` cuando no es posible aislarla.
- `diagnostic_outcome`: `ok`, `not_found`, `error`, `deadline`, `timeout`, `canceled` o `unknown` (clasificaciones; **no** contienen texto del error interno).
- `diagnostic_stage_ms`: objeto de duraciones de etapas instrumentadas, sin valores de request.
- `diagnostic_total_ms`: duracion de CreateClaim en HTTP (no incluye latencia del proxy externo).
- `diagnostic_aux_write_failed`: true si fallaron registros auxiliares de abuse_signals; no modifica la decision del claim.

Para un contexto cancelado se registra `claim outcome unconfirmed`: **no** significa que la escritura durable se haya revertido. Antes de reintentar verificar en SQLite y mediante idempotencia bajo un operador autorizado.

Ejemplo de filtro sin mostrar secretos (en VPS):

```bash
journalctl -u scavium-faucet.service --since '2026-12-05 00:00:00 UTC' -o cat --no-pager |   grep -E '"message":"claim (rejected|accepted|outcome unconfirmed)"' | tail -n 25
```

No introducir errores brutos, challenge/response CAPTCHA, claves privadas, idempotency key ni valor de secretos en logs o tickets. No ejecutar `Send Funds` para diagnosticar sin verificar primero la estabilidad de worker/fences y el estado durable. El log de un incidente previo al despliegue **no tendrá estas trazas**.

## Aceptacion focal local

Con GOMODCACHE disponible:

```bash
go test -count=2 -run 'TestClaim(StageDiagnostics|Diagnostics)6488|TestCreateClaimLogsAcceptedClaimFlowWithCorrelationID' ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
go test -count=2 ./cmd/scavium-faucet/internal/captcha
go vet ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/captcha
go build -o bin/scavium-faucet ./cmd/scavium-faucet
```

No equivale a pruebas SQLite integrales, EVM real, race general, aceptación de pagos ni finality.

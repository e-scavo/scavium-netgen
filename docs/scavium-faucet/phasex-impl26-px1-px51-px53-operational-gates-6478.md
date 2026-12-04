# SCAVIUM Faucet Impl26 — Puertas operativas PX1, PX5.1/PX5.2 y PX5.3 — Corte6478

**Base aplicada:** 6428. **Generado:** acumulativo 6429–6478, NO confirmado aplicado. Política permanente: terminar hitos funcionales e integraciones primero; hardening marginal después, sin perder seguridad crítica.

## PX5.1 / PX5.2 — RPC público anunciado a la wallet

El preflight de despliegue existente incluye ahora `--probe-wallet-rpc`, un diagnóstico **opt-in** por dos consultas JSON-RPC de solo lectura al endpoint HTTPS explícito de `SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL`: `eth_chainId` y `eth_getBlockByNumber(0x0,false)`. Se comprueba que la cadena coincida con `SCAVIUM_FAUCET_CHAIN_ID` y que se pueda observar génesis. Con `--expect-wallet-genesis 0x<64_hex>` se exige también el hash de génesis previsto (fuente independiente). Redirecciones, errores de red, respuestas inválidas o discrepancias dan FAIL. No se imprimen URLs, secretos ni cuerpos RPC.

Ejemplo operativo (sustituir el hash por el verificado por custodios de infraestructura; nunca inventarlo):

```sh
python3 scripts/scavium-faucet-deployment-preflight.py \
  --env /etc/scavium-faucet/scavium-faucet.env \
  --nginx /etc/nginx/sites-enabled/scavium-faucet \
  --service /etc/systemd/system/scavium-faucet.service \
  --probe-wallet-rpc --expect-wallet-genesis "0xHASH_CANONICO_64_HEX"
```

La llamada usa TLS estándar y no deshabilita CA, ni hace firmas, envíos o failover del sender. Si no se conoce el génesis esperado, el comando puede observarlo sin pin; **no** considerar esa observación sola como aceptación de red confiable. No demuestra disponibilidad para la extensión wallet, CORS/browser, consenso vivo ni infraestructura real; esos puntos siguen pendientes de prueba con el usuario.

## PX5.3 — Fases de despliegue de claves públicas Ed25519

Ahora el preflight puede verificar explícitamente la topología de claves en el EnvironmentFile: `--rollover-phase current|overlap|promoted`. `overlap` exige principal y standby diferentes; `current` y `promoted` exigen solo principal. Para `promoted`, también requiere `--expected-active-key-sha256` y `--retired-key-sha256`, ambos hashes SHA256 de los **32 bytes de claves públicas** (no de su texto hexadecimal). Rechaza una clave vieja presente como primaria o standby y no declara promoción si la nueva no coincide con el pin esperado. Las firmas criptográficas se comprueban por separado mediante `approver-rollover` del corte 6437.

Ejemplo de corte promocionado (valores ficticios, no autorizaciones ni claves reales):

```sh
python3 scripts/scavium-faucet-deployment-preflight.py \
  --env /etc/scavium-faucet/scavium-faucet.env \
  --nginx /etc/nginx/sites-enabled/scavium-faucet \
  --service /etc/systemd/system/scavium-faucet.service \
  --rollover-phase promoted \
  --expected-active-key-sha256 "HASH_NUEVA_PUBLICA_64_HEX" \
  --retired-key-sha256 "HASH_VIEJA_PUBLICA_64_HEX"
```

**IMPORTANTE:** el preflight es una validación de configuración, no la prueba de que el servicio esté cargando esos valores, que las revocaciones sean correctas, que los custodios sean independientes o que exista aprobación para ejecutar un cambio. Promoción, custodia, hardware, rechazo en HTTPAPI real y rastro durable deben validarse externamente.

## PX1 — Inventario sin mutación de copia SQLite histórica

El CLI `sqlite-upgrade-rehearsal` incorpora `--inspect-only`, exclusivo de `--output-dir` y `--verify-bundle`. Acepta `--database` y opcionalmente `--expect-before-migrations 68`, comprueba `integrity_check`, marcadores de migración/prefijo exacto y cantidades agregadas de las tablas de reclamos/pagos; devuelve JSON sin datos personales ni material firmado. Rechaza entrada vacía, symlink, marcador fuera del prefijo o falta de SQLite válida. **No ejecuta VACUUM, crea directorios, corre migraciones ni certifica una restauración.**

```sh
go run ./cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal \
  --database /ruta/COPIA-consistente-legada.sqlite \
  --inspect-only --expect-before-migrations 68
```

Tras el inventario PASS, ejecutar de manera separada el ensayo `--database ... --output-dir ... --expect-before-migrations 68` y luego `--verify-bundle ...`. Ningún PASS sintético reemplaza datos legados representativos y restauración en la infraestructura del usuario.

## Evidencia y límites

Focales Python 20 tests (incluidos errores de RPC, pin de génesis y promoción), PX1 Go x2 y regresiones SQLite de migración/restore x2, PX5.3/PX5.4 focal x2, wallet Node, `go vet` y builds PASS. Ver `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6478.log`. No se ejecutaron SQLite integral, `go test ./...`, race general, E2E prolongado, wallet/browser, RPC público real, EVM real, custodios/hardware ni despliegue productivo.

**Estado:** integraciones locales adicionales cerradas; PX1/PX5.1/PX5.2/PX5.3 generales NO están cerrados sin aceptación externa. Global histórico 82% / pendiente 18% sin recálculo auditado; PX5/X.5 no ponderado.

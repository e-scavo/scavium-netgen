# SCAVIUM Faucet — Aceptación dirigida en testing — Corte 6488

**Base aplicada:** 6428. **Incremental nuevo:** 6429–6488 (acumulativo; generado, no confirmado aplicado). **Enfoque obligatorio:** cerrar hitos funcionales antes de hardening marginal, sin relajar barreras de pago, ACK, fences, IP de proxy ni reglas CAPTCHA. Norma: `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`.

## Decisión operativa

**Sí conviene desplegar este corte en un entorno de testing aislado.** Ya existen recorridos sintéticos verificados, pero algunos hitos generales están bloqueados por falta de evidencia real. La siguiente acción útil es probar TLS/nginx/HTTPAPI, browser/wallet, CAPTCHA, EVM, sender, receipts y SQL legada en ambientes del usuario. **NO desplegar directamente a producción ni utilizar sus claves, balances, SQLite o custodios.** No ejecutar suites prolongadas hasta acuerdo específico.

## Herramienta nueva: staging-acceptance (Go, sin nuevas dependencias)

Ruta: `cmd/scavium-faucet/maintenance/staging-acceptance`.

### Paso 1 — Público, estrictamente sin mutaciones

Ejecutar desde una estación que pueda alcanzar el HTTPS de testing; sustituir host y cadena por los *reales*:

```bash
go run ./cmd/scavium-faucet/maintenance/staging-acceptance \
  --base-url https://faucet-testing.TU_DOMINIO \
  --expect-host faucet-testing.TU_DOMINIO \
  --expect-chain-id CHAIN_ID_REAL
```

Verifica `/health`, `/ready`, `/api/v1/status`, `/api/v1/config`, `/api/v1/tokens` y `/static/faucet.js` mediante TLS verificado. Exige coincidencia del `chain_id`. Bloquea redirects, URL con credenciales, host diferente y HTTP externo; emite JSON sin secretos. No solicita desafío ni crea reclamos. Un PASS **no certifica** nginx, firewall, XFF, RPC EVM, CAPTCHA ni navegador. Completar en paralelo el `scavium-faucet-deployment-preflight.py` del corte 6478 con `--probe-wallet-rpc --expect-wallet-genesis` y verificación real de listeners, roles, CORS y firewall.

### Paso 2 — Cuenta descartable de testing (opcional; clave exclusivamente local)

Preferir una wallet nueva y sin permisos de administración. Crear un directorio restringido y la wallet; el comando muestra **solo la dirección pública**:

```bash
mkdir -p -m 700 "$HOME/.config/scavium-faucet-tests"
go run ./cmd/scavium-faucet/maintenance/staging-acceptance \
  --generate-test-wallet "$HOME/.config/scavium-faucet-tests/recipient.key"
```

La clave queda en un archivo nuevo con modo `0600`; el comando jamás la muestra ni sobreescribe una ya existente. Se puede usar una cuenta de prueba propia en lugar de generarla, guardando su clave EVM hexadecimal de 32 bytes en un archivo regular `0600`, **sin introducirla en flags, Git, ZIP, logs, emails ni el chat**. Nunca usar el wallet del sender, el de administración ni el de custodios. La dirección pública sí puede compartirse.

### Paso 3 — Un reclamo firmado opt-in

**Solo después de aplicar el corte en testing, confirmar cadena, modo `dry_run`, CAPTCHA y token, y autorizar expresamente consumir cuota/fondos de prueba.** El token CAPTCHA procede de un desafío legítimo en testing (o de un mecanismo oficial de claves de prueba del proveedor, si el entorno lo ofrece). La herramienta **no resuelve ni elude CAPTCHA**. Colocar un token fresco en un archivo `0600` y no incorporarlo al repositorio.

```bash
go run ./cmd/scavium-faucet/maintenance/staging-acceptance \
  --base-url https://faucet-testing.TU_DOMINIO \
  --expect-host faucet-testing.TU_DOMINIO \
  --expect-chain-id CHAIN_ID_REAL \
  --submit-test-claim --confirm-test-funds YES_TEST_FUNDS \
  --wallet-key-file "$HOME/.config/scavium-faucet-tests/recipient.key" \
  --expect-wallet-address 0xDIRECCION_PUBLICA_DE_PRUEBA \
  --captcha-token-file "$HOME/.config/scavium-faucet-tests/captcha.token" \
  --expect-captcha-provider turnstile \
  --expect-dry-run false \
  --token-id native
```

**Ajustar** `--expect-captcha-provider` (`turnstile`, `hcaptcha` o `recaptcha`) y `--expect-dry-run` al estado real de testing. Si `dry_run=true`, comprueba el reclamo sin prometer transferencia en EVM. Si `dry_run=false` y el worker está activo, un reclamo puede terminar generando una **transferencia real de testnet**. Nunca copiar y pegar el ejemplo sin comprobarlo. Para HTTP en `127.0.0.1` exclusivamente, existe `--allow-loopback-http`, reservado a ensayos locales.

La herramienta compara el host, chain ID, CAPTCHA, modo y dirección derivada; valida formato exacto del mensaje `personal_sign` y expiración; **firma exclusivamente el challenge del faucet**, sin llamar a `eth_sendRawTransaction`. Presenta un reclamo con idempotencia, repite el POST con la misma clave, y consulta el mismo claim ID. No registra claves, firmas ni tokens CAPTCHA. Si un paso posterior al `202 Accepted` falla, muestra el claim ID para permitir investigación manual. **No repetir todo el comando tras un fallo ambiguo sin investigar el ID y el estado del destinatario**: una segunda ejecución crea otro challenge y otra clave de idempotencia.

La prueba no automatiza el CAPTCHA real ni acredita confirmación/finality del pago. Para ello se necesitan observaciones del watcher/worker, el recibo EVM y `recovery-inspect` con las reglas de autoridad humana ya existentes. Si el CAPTCHA tiene atadura temporal/IP a la sesión del navegador, usar un procedimiento de testing autorizado por el proveedor y correr el cliente desde la red adecuada.

## Ensayo focal interno incluido, sin infraestructura externa

Los tests Go nuevos `TestAcceptance6479*` a `TestAcceptance6485*` comprueban JSON/HTTPAPI + SQLite reales de laboratorio, generación de wallet descartable, firma de challenge, rechazo de CAPTCHA simulado, idempotencia, rechazo de host/HTTP remoto, estado `dry_run`, claves vulnerables y challenge alterado. `go vet` y compilaciones dirigidas también se ejecutaron. Consultar `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6488.log`. No hubo pruebas en testing real ni `go test ./...`, carrera general, SQLite integral o E2E largos.

## Evidencia solicitada al operador para cerrar hitos

Guardar únicamente **reportes JSON sin secretos** y referencias de transacción públicas. Para PX5.1/PX5.2: resultado del preflight, salida del CLI en modo read-only y modo firmado (si autorizado), navegador+wallet/CAPTCHA reales, estado/idempotencia. Para PX1: copia consistente legado, `--inspect-only`, ensayo y `--verify-bundle` en clon. Para PX5.3: custodios reales y evidencia de promoción sin claves privadas. Para PX5.4/PX6.1: chain/génesis, receipt+bloque canónico, finality, estado de fences/ACK y decisiones humanas. Para transversal/PX5.5: pruebas prolongadas todavía diferidas hasta fase acordada.

**Criterio de honestidad:** sin evidencia en infraestructura real, los hitos generales continúan abiertos. Global histórico 82% / pendiente 18%, sin recálculo ponderado ni porcentajes individuales inventados. Con este corte se recomienda **APLICAR exclusivamente en testing** para iniciar aceptación real; confirmarlo explícitamente antes de cambiar la base incremental de 6428.

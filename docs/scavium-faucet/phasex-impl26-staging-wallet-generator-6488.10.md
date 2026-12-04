# SCAVIUM Faucet - testing wallet generator, Corte6488.10

## Motivo

La herramienta staging-acceptance buscaba `--generate-test-wallet` en `os.Args[0]`, que contiene la ruta del ejecutable. Esta rama era inaccesible desde CLI aun cuando la funcion interna ya tenia pruebas. Esta correccion identifica el primer argumento real y valida que haya exactamente una ruta destino.

## Uso en el repositorio de desarrollo

```bash
make bin/staging-acceptance
mkdir -p -m 700 "$HOME/.config/scavium-faucet-tests"
bin/staging-acceptance --generate-test-wallet "$HOME/.config/scavium-faucet-tests/recipient.key"
```

La clave privada permanece SOLO en `recipient.key` (0600), creada sin sobrescritura, y la herramienta imprime la direccion publica de la wallet descartable. No guardar en Git/ZIP, compartir por chat ni usar la wallet del sender, custodios o administracion. No hace falta copiar la clave a la VPS. Este comando no consulta endpoints ni genera reclamos.

## Siguiente aceptacion con red real

La aceptacion HTTPS sin escrituras ya obtuvo dos PASS en la VPS testing del operador (host faucet.testnet.scavium.network, chain 1987374788). Los endpoints administrativos sin token retornaron HTTP 401. El proveedor CAPTCHA remoto sigue configurado como `disabled`; NO ejecutar `--submit-test-claim` mientras siga asi.

Antes de la prueba de reclamo real: elegir un proveedor efectivo (turnstile/hcaptcha/recaptcha), confirmar que sitekey y secret son reales, registrar el hostname en el proveedor, preparar el token de un uso de forma legitima, revisar politica anti-abuso y fondos de prueba. Configurar de forma controlada y reiniciar servicio bajo el procedimiento existente. No asumir validez de claves solo porque esten presentes. No habilitar `dev` en el HTTPS publico.

Para reclamo real, seguir `phasex-impl26-staging-acceptance-6488.md`, comprobar `--expect-dry-run` y `--token-id`, y obtener autorizacion de fondos antes de emitir. Capturar ID durable y verificar watcher/worker/receipt en pasos separados. Ningun test de esta correccion envio transferencias ni accedio a la VPS.

## Validaciones focalizadas

- `go test -count=2 -timeout=90s ./cmd/scavium-faucet/maintenance/staging-acceptance`: PASS.
- `go vet ./cmd/scavium-faucet/maintenance/staging-acceptance`: PASS.
- `go build -o ... ./cmd/scavium-faucet/maintenance/staging-acceptance`: PASS.
- Ejecucion del binario con generacion de wallet 0600, rechazo de sobrescritura y ruta vacia: PASS.
- Integrales generales, race, SQLite integral y E2E prolongados: NO ejecutados.

No cambia el binario del servidor, los scripts del migrador, go.mod/go.sum, ni SQL 001-101. El despliegue existente de 6488.9 se conserva. Cierre global historico: 82% / pendiente 18%, sin recuento individual de PX5/X.5. Hitos generales completos: 0.

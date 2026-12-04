# Implementacion 26 - PX5.2 - Wallet Web opcional (Corte6365)

## Capacidad implementada

El frontend publico embebido acepta una wallet EIP-1193 (por ejemplo, una extension compatible), **sin claves privadas y sin transacciones desde la pagina**. Se mantiene la solicitud manual por direccion; conectar una wallet o firmar es opcional. Se anadio `wallet-adapter.js` y controles accesibles en `index.html`.

1. Conectar wallet con `eth_requestAccounts`. La direccion aparece en el campo del claim; puede usarse "Use Manual Address" para desvincularla localmente.
2. Para enviar una solicitud con prueba de propiedad, activar "Sign a one-time wallet ownership challenge".
3. Antes de solicitar el desafio, comparar `eth_chainId` del proveedor con `chain_id` recibido de `/api/v1/config`; en caso de discrepancia, rechazar la firma **sin cambiar automaticamente la red**.
4. Solicitar `POST /api/v1/wallet/challenge` con `address` y exigir `id`, `message` y direccion coincidente; firmar `message` mediante `personal_sign`.
5. Enviar `wallet_challenge_id` y `wallet_signature` al `POST /api/v1/claim` existente, sin cambiar el contrato ni el mecanismo de idempotencia. Una firma fallida o un cambio de cuenta evita el POST, no rebaja silenciosamente la solicitud a modalidad sin firma.
6. Se conserva captcha opcional, listado de tokens, elegibilidad, historial y consulta de estado existentes. No se guardan firmas, desafio ni informacion sensible en localStorage.

## Pruebas realmente ejecutadas

- `node scripts/impl26/test-wallet-adapter-6352.cjs`: PASS: conexion, rechazo de direcciones invalidas, invalidacion de firmas ante cambio de cuenta, cancelacion local, arranque sin proveedor e inicializacion de evento `accountsChanged` durante primera autorizacion.
- `node scripts/impl26/test-public-wallet-flow-6356.cjs`: PASS: E2E sintetico de configuracion/claim/challenge, post con firma, ruta manual, discrepancia chain ID, cambio de cuenta durante firma y desafio dirigido a otra direccion.
- `go test -count=2 ./cmd/scavium-faucet/internal/frontend`: PASS; `go test` de API publica seleccionada y build: PASS.

## Limites no certificados

No equivale a Flutter Web/Android ni a validacion sobre una wallet de hardware/movil o proveedor captcha real. No se hizo prueba de navegador autentico ni E2E prolongado. No se modifica la confianza de XFF/proxy ni se autoriza el envio de transacciones. El endpoint de wallet challenge y la verificacion criptografica en backend ya existian y continuan siendo la autoridad de la firma.

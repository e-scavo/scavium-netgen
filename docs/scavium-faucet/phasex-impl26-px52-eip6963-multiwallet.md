# Implementacion 26 - PX5.2 - Seleccion multibilletera EIP-6963 (Corte6376)

## Capacidad implementada

La Web embebida permite descubrir las wallets EIP-6963 anunciadas por extensiones/navegadores y elegir explicitamente un proveedor; conserva `window.ethereum` como fallback cuando no aparece entre los anunciados. No depende de una extension en particular. **No implementa WalletConnect ni una aplicacion Flutter**; esas integraciones requieren sus respectivos SDK/dispositivos y validacion real.

1. `wallet-discovery.js` escucha `eip6963:announceProvider` y solicita anuncios con `eip6963:requestProvider` al cargar la pagina. Deduplica UUID, limita resultados y solo muestra el nombre mediante `textContent` (ignora iconos y HTML de los metadatos externos).
2. El selector `wallet-provider` aparece cuando hay proveedores y determina cual se autoriza con `eth_requestAccounts`. La conexion manual y la prueba de propiedad opcional existentes siguen intactas.
3. Cambiar de proveedor destruye el adaptador viejo y su conexion; la firma en curso deja de ser valida. La nueva wallet debe conectarse explicitamente. Nunca se almacenan secretos ni se cambia la red sin accion del usuario.
4. El backend sigue verificando la firma del desafio con la misma autoridad y contrato HTTP previos. Una seleccion de wallet no aumenta privilegios en el servidor.

## Evidencia focal real

- `node scripts/impl26/test-wallet-discovery-6366.cjs`: PASS (anuncios, duplicados, UUID invalido, lifecycle y fallback legado).
- `node scripts/impl26/test-public-wallet-6963-6368.cjs`: PASS (dos wallets sin `window.ethereum`, cambio de proveedor, prevencion de reutilizar la firma antigua, firma desde el nuevo proveedor).
- Regresiones Node 6352/6356 y pruebas Go de frontend: PASS.
- `TestWebWallet6372SignedClaimHTTPAndSQLiteRestart` - `go test -count=2`: PASS. Usa HTTP local verdadero y archivo SQLite temporal; desafio y firma ECDSA EVM, claim aceptado, repeticion con misma idempotencia, rechazo de replay y persistencia tras reapertura.

## Pendientes para cerrar PX5.2

Integracion Flutter Web/Android no presente en este repositorio, compatibilidad real de extension/movil y proveedor captcha, proof-IP con proxy real, E2E operativo y validacion en el entorno del usuario. Estos ensayos locales NO prueban un navegador real ni Flutter.

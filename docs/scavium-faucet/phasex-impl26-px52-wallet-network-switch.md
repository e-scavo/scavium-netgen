# Implementacion 26 - PX5.2 - Cambio explicito de red Web (Corte6387)

La Web publica conserva EIP-6963, `window.ethereum`, direccion manual y prueba de wallet opcional. Al conectar una wallet en otra red, aparece la accion **Switch to Faucet Network**. Solo el usuario la activa; el sitio llama `wallet_switchEthereumChain` con `chainId` hexadecimal tomado de `/api/v1/config` y confirma mediante `eth_chainId` antes de permitir la firma. No llama `wallet_addEthereumChain` ni accede a claves privadas.

La biblioteca EIP-1193 invalida cualquier firma pendiente en un evento `chainChanged`; una cuenta desconectada o un proveedor cambiado no se reutiliza. Cuando una wallet no reconoce la red, no se registra automaticamente: el operador o usuario debe agregarla manualmente en la wallet con datos contrastados. Un rechazo del proveedor conserva el ingreso manual.

Pruebas: `node scripts/impl26/test-wallet-network-switch-6377.cjs`, `node scripts/impl26/test-public-wallet-network-switch-6382.cjs` y las pruebas existentes de adapter, EIP-6963 y formulario: PASS. Son pruebas DOM/RPC sinteticas, no navegador ni wallet real. Pendiente: Flutter Web/Android no esta en este repositorio, captcha/proof-IP en red real y E2E operativo.

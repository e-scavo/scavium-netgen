# SCAVIUM Faucet Impl26 — Cierre de integración local PX1/PX5.1/PX5.2 — Corte6470

**Base aplicada:** 6428. **Último incremental acumulado generado:** 6429–6470 (no confirmado aplicado). Política normativa `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: primero terminar integración funcional, después hardening marginal; conservar barreras de pagos, no inferir aceptación operativa externa.

## PX5.2 — Wallet que todavía no conoce la red (6463–6465)

- La API pública `/api/v1/config` y su alias ahora ofrecen **sólo si está configurado explícitamente** `wallet_public_rpc_url`. Ningún servicio toma como sustituto `SCAVIUM_FAUCET_RPC_URL`: podría ser privado, contener secretos o no estar autorizado para conexiones públicas.
- Para habilitar la incorporación de red, configurar **opcionalmente** `SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL=https://rpc-publico.example/` en el EnvironmentFile. Go valida HTTPS, ausencia de credenciales, query o fragmento y evita hosts IP privados y localhost. Es un endpoint destinado a la wallet del navegador, NO para el sender. El operador debe verificar disponibilidad, CORS y cadena/genesis reales antes de publicar.
- El botón existente **Switch to Faucet Network** primero llama `wallet_switchEthereumChain`. Sólo si la wallet devuelve cadena desconocida (`4902`) y existe RPC público explícito, solicita `wallet_addEthereumChain` con chain ID, nombre y símbolo anunciados por la API, moneda nativa de 18 decimales (contrato actual de SCAV). La wallet pide consentimiento al usuario; la Web no almacena claves ni firma transacciones de pago. Después vuelve a solicitar el cambio y verifica `eth_chainId`.
- Si el usuario rechaza el cambio o el alta, o no se configuró el RPC público, no se intenta un alta no autorizada; la dirección manual sigue disponible. El reclamo con ownership proof sólo se envía tras challenge/signature con cuenta/red compatibles. El proceso de selección de RPC del worker y el firewall no cambian.
- Validación focal: `node scripts/impl26/test-wallet-add-network-6464.cjs`, `node scripts/impl26/test-public-wallet-add-network-6465.cjs`, regresiones wallet 6356/6377/6382 y tests Go `TestWalletPublicRPCCfg6464`, `TestWalletPublicRPCResponse6464`, `TestWalletNetworkPublicContract6467` — PASS. No navegador/wallet ni RPC público real probados.

## PX5.1 — Despliegue público

`python3 scripts/scavium-faucet-deployment-preflight.py --env /etc/scavium-faucet/scavium-faucet.env --nginx /ruta/nginx.conf --service /ruta/scavium-faucet.service` ahora informa si falta el RPC de onboarding (warning, porque es opt-in) y rechaza configuraciones obviamente privadas/inseguras cuando se proporcionan. No imprime secretos. `--probe-listeners` y `--probe-live` siguen opt-in; el preflight estático no demuestra exposición/firewall, CORS del proveedor ni confianza en proxy XFF reales. Confirmar con operadores antes de publicar.

## PX1 — Aceptación dirigida de la migración histórica 069–101

El comando existente soporta una **restricción opcional de origen**:

```sh
go run ./cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal \
  --database /ruta/COPIA-consistente-del-sqlite-legado.sqlite \
  --output-dir /ruta/NUEVO-directorio-ensayo \
  --expect-before-migrations 68

go run ./cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal \
  --verify-bundle /ruta/NUEVO-directorio-ensayo \
  --expect-before-migrations 68
```

La condición `68` exige que la base de origen tenga **exactamente** las primeras migraciones embebidas 001–068, sin marcadores futuros ni huecos. Si no corresponde a ese estado, el comando falla antes de migrar el clon y no deja un bundle de resultado engañoso. El bundle verifica de nuevo esa condición en las copias *pre-upgrade* y *restore-verified*, además de comparar hashes y el inventario existente. Sin el flag se conserva el comportamiento histórico para ensayar otros cortes de migración.

**IMPORTANTE:** el ensayo usa `VACUUM INTO` hacia directorio nuevo y migra únicamente el clon, nunca la entrada. El usuario debe facilitar/seleccionar una **copia consistente representativa**, verificar respaldo/WAL y ejecutar el ensayo sin acceso a la base productiva escritora. Un PASS en datos sintéticos no cierra PX1; tampoco autoriza aplicar sobre producción. Migraciones SQL 001–101 no fueron modificadas.

## Estado y dependencias externas

PX1: código/ensayo focal local completo; sigue pendiente copia legada real, rollback y restauración en infraestructura del usuario. PX5.1: preflight estático/TLS-nginx local, pendiente validación de firewall, XFF y servicio desplegado. PX5.2: alta de red opt-in, CAPTCHA, proof, idempotencia y reclamo local; pendiente wallet/browser/CAPTCHA reales, endpoint público y Flutter Web/Android externo a este repo. PX5.3: rotación/doble firma local, custodios y hardware reales pendientes. PX5.4: inspector RPC read-only y worker reconciliador local, pendiente evidencia EVM/worker real. PX5.5: integrales diferidas. PX6.1: reorg/finality real pendiente. Transversal: contención real e hardening posterior.

**Global histórico 82% / restante 18% (sin recálculo ponderado); ningún hito general 100% cerrado.**

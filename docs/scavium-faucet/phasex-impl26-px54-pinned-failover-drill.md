# Implementacion 26 - PX5.4/PX6.1 - Ensayo de failover RPC con anclaje (Corte6387)

Este ensayo es **solo lectura**. NO cambia la conexion del sender, no rota endpoints de pagos en ejecucion, no reintenta `eth_sendRawTransaction`, ni demuestra finality/consenso EVM. El runtime del faucet YA disponia de seleccion de RPC secundario durante el arranque; el nuevo test `TestRPCStartupHTTPFailover6383` verifica esa seleccion mediante HTTP real local y primario con error 503.

## Procedimiento de operador

1. Con ambos nodos sanos e independientes, obtener y revisar genesis, chain ID, altura y bloque canonico suficientemente profundo utilizando el ensayo RPC anterior. Registrar manualmente **dos hashes confiables**, genesis y un bloque historico con altura conocida; no usar valores de prueba para operaciones reales.
2. Ejecutar el nuevo drill usando los pins previamente aprobados:

```bash
go run ./cmd/scavium-faucet/maintenance/rpc-rehearsal \
  --failover-drill \
  --primary 'https://primary.example.invalid' \
  --secondary 'https://secondary.example.invalid' \
  --chain-id 123 --confirmations 12 \
  --expected-genesis '0x<hash_genesis_64_hex>' \
  --anchor-height 1000 \
  --anchor-hash '0x<hash_bloque_1000_64_hex>' \
  --timeout 20s
```

3. Con primario sano, el drill comprueba **tambien** el standby contra ambos pins; con primario inaccesible por transporte, comprueba el secundario y devuelve `selected=secondary`. Un primario con cadena incorrecta, respuesta malformada o bloque incompatible provoca error y **no** disparara una conmutacion silenciosa. El resultado informa si se verifico el standby y si el primario estuvo caido, sin incluir URLs ni credenciales.
4. Separadamente, probar una ventana de mantenimiento con el faucet local y endpoints de testnet autorizados. No provocar indisponibilidad sobre produccion ni asumir que el ensayo permite reiniciar o retransmitir pagos ambiguos.

Tests reales ejecutados: `go test -count=2 ./cmd/scavium-faucet/maintenance/rpc-rehearsal` y `go test -count=2 -run '^TestRPCStartupHTTPFailover6383$' ./cmd/scavium-faucet/internal/chain`: PASS en servidores HTTP simulados. Falta prueba de RPC EVM real, failover operativo del watcher/sender y finality/reorg de cadena real. Un anchor fijado no certifica que nunca ocurra un reorg posterior.

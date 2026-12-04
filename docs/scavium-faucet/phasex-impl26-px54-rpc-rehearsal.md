# Implementacion 26 - PX5.4 / PX6.1 - Ensayo JSON-RPC sin mutacion (Corte6365)

## Capacidad implementada

Nuevo CLI `cmd/scavium-faucet/maintenance/rpc-rehearsal`, aislado del sender y del watcher. Solo utiliza metodos de consulta JSON-RPC: `eth_chainId`, `eth_blockNumber`, `eth_getBlockByNumber` y, de forma opcional, `eth_getTransactionReceipt`. **Nunca firma ni transmite transacciones.**

Ejemplo SIN credenciales reales (ejecutar sobre tu propia infraestructura cuando corresponda):

```bash
go run ./cmd/scavium-faucet/maintenance/rpc-rehearsal \
  --primary 'https://rpc-primary.example.invalid' \
  --secondary 'https://rpc-secondary.example.invalid' \
  --chain-id 123 --confirmations 12 --timeout 15s
```

Para ensayar un recibo minado real, agregar `--tx-hash '0x...64_hex...'`. El CLI devuelve un JSON con identidades, altura comun, hash observado y comprobacion cruzada. Omite URLs y credenciales del reporte. La ausencia de `--secondary` significa **sin verificacion independiente**. Se permite HTTP para entornos privados de desarrollo, aunque HTTPS es preferible en redes no confiables.

Comprobaciones: chain ID esperado en ambos nodos, hash de genesis, altura minima suficiente, doble lectura del bloque con `min(head1,head2)-confirmations`, igualdad de hash entre endpoints; en el modo recibo, firma de transaccion NO requerida (solo hash), status `0x1`, profundidad, bloque canonico correspondiente y estabilidad del recibo al releerlo. Rechaza redirecciones HTTP y respuestas JSON-RPC malformadas.

## Pruebas realmente ejecutadas

- `go test -count=2 ./cmd/scavium-faucet/maintenance/rpc-rehearsal`: PASS (servidores HTTP de prueba); cadena distinta, genesis/fork, RPC malformado, head insuficiente, cambio del bloque, recibo pending/revertido, receipt bloque distinto, reenvio HTTP 307 rechazado.
- `go vet` y compilacion del CLI: PASS. Entrada RPC invalida verificada por salida no cero.

## Limites y proximos pasos

**No es prueba criptografica de consenso, finality ni EVM real**, ni valida el mecanismo de seleccion automatica de endpoints en produccion. Dos endpoints administrados por el mismo tercero no constituyen independencia. El muestreo en un instante no garantiza ausencia de un reorg posterior. Probar posteriormente dos RPC independientes de la testnet real con fallos de transporte e historiales de reorg controlados; comprobar confirmaciones/recibos de transacciones reales antes de cerrar PX5.4 y PX6.1 generales.

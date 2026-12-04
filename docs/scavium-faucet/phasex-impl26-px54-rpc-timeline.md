# Implementacion 26 - PX5.4/PX6.1 - Ensayo temporal RPC (Corte6376)

## Capacidad

El `maintenance/rpc-rehearsal` mantiene el modo original de una unica observacion y agrega `--samples N --interval 2s` para realizar 2..100 observaciones seriales de dos RPC (el segundo endpoint sigue siendo opcional). Cada muestra verifica identidad de cadena, genesis, altura y bloque canonico, y opcionalmente un recibo minado y exitoso. En muestras posteriores relee **la altura de anclaje inicial** en todos los endpoints y rechaza diferencias; ademas contrasta que un recibo opcional no cambie entre muestras. La salida del modo temporal contiene las muestras y el anclaje sin exponer URLs.

Ejemplo SIN credenciales reales:

```bash
go run ./cmd/scavium-faucet/maintenance/rpc-rehearsal \
  --primary 'https://rpc-a.example.invalid' --secondary 'https://rpc-b.example.invalid' \
  --chain-id 123 --confirmations 12 --samples 3 --interval 5s --timeout 60s
```

Con `--tx-hash 0x...` (hash hexadecimal valido de 32 bytes) se verifica el mismo recibo en todas las observaciones. No se envian transacciones ni se cargan claves. `--timeout` limita la ejecucion completa; un timeout o una discrepancia producen salida no cero. El uso de `--samples 1` conserva el JSON historico de una sola muestra.

## Validaciones focales

- Test RED por funcion temporal inexistente, luego GREEN: `TestTimeline6369StableAndSimulatedReorg` (detecta bifurcacion entre dos muestras que individualmente parecian validas).
- Test RED conductual `TestRPC6373ReceiptMustRemainStableBetweenSamples`, luego GREEN: recibo cambiado entre dos muestras estables; `TestTimeline6370CancellationAndLimits` confirma limites de muestras y cancelacion.
- `go test -count=2 ./cmd/scavium-faucet/maintenance/rpc-rehearsal`, vet y build: PASS.

## Limites y cierre pendiente

Dos nodos RPC pueden mentir o estar administrados por la misma entidad; un anclaje estable observado durante pocos segundos **no demuestra consenso, finality ni imposibilidad de reorg posterior**. Sigue pendiente probar EVM real, failover operativo del sender/watcher, caidas de transporte reales y reorg/finality real en la ventana futura del usuario. Las suites integrales y race general permanecen diferidas.

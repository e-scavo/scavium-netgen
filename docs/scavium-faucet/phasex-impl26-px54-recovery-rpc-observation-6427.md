# PX5.4 - Observacion RPC del journal firmado (Corte6427)

## Proposito

`recovery-inspect` ahora puede enriquecer un inventario SQLite **de solo lectura** con evidencia observada mediante uno o dos RPC HTTP(S). Este diagnostico ayuda al operador durante una caida del RPC principal, sin conceder permiso para liberar fences, resolver journals, recuperar nonces ni reenviar pagos.

## Uso seguro (con una COPIA consistente de SQLite)

```sh
go run ./cmd/scavium-faucet/maintenance/recovery-inspect \
  --database /ruta/copia-faucet.db --chain-id 31337

go run ./cmd/scavium-faucet/maintenance/recovery-inspect \
  --database /ruta/copia-faucet.db --chain-id 31337 \
  --rpc-url https://rpc-primario.example \
  --corroborate-rpc-url https://rpc-independiente.example \
  --min-confirmations 12
```

La llamada RPC solo se realiza si la copia presenta una barrera RPC pendiente **y** el journal firmado verifica cadena e identidad. Una copia sin barrera no desencadena llamadas RPC. El retorno con barrera pendiente es distinto de cero, **incluso si ambas RPC confirman la inclusion**. Nunca usar un resultado del CLI como permiso para enviar fondos.

## Campos de respuesta

- `status` y `marker_present`: estado local SQLite; `verified_pending_barrier` siempre requiere revision.
- `rpc.status`: `receipt_not_found`, `noncanonical_receipt`, `failed_receipt_observed`, `canonical_receipt_observed`, `rpc_disagreement`, `rpc_unverified` o `durable_evidence_changed`.
- `rpc.confirmations` y `rpc.meets_confirmations`: profundidad observada; NO son una prueba absoluta de finality.
- `rpc.corroborated`: solo true cuando dos RPC distintos coinciden en genesis, recibo canonico y umbral de confirmaciones. No certifica independencia institucional de los proveedores.
- `rpc.secondary_status`: clasificacion de la segunda observacion.

Se exige coincidencia con el chain ID de la evidencia firmada; el inspector de SQLite relee la identidad persistida tras las consultas de red para detectar cambios concurrentes. Cada observacion canonica positiva reconsulta recibo, header y altura. La corroboracion compara tambien el hash de genesis, el bloque del recibo, el resultado y el umbral. El CLI solo tiene metodos RPC de lectura y **no implementa `SendTransaction` en la interfaz del inspector**.

## Limitaciones y accion siguiente

El codigo no cambia el RPC de sender, nonce manager ni preflight de permiso de envio. Un `receipt_not_found` NO demuestra que la transaccion fue rechazada por la red. Una coincidencia de dos nodos NO representa finality por consenso ni garantiza que no ocurra un reorg posterior. No hay verificaciones sobre RPC EVM real del usuario ni prueba integral/race general. Falta un ensayo operativo en una copia real, comparar fuentes RPC independientes, revisar cada discrepancia y decidir manualmente cualquier accion de reconciliacion con el procedimiento de fences existente. Flutter/proof-IP no se implementan en esta intervencion.

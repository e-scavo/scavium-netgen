# SCAVIUM Faucet Impl26 — PX5.3 — Prueba de dos custodios antes de promoción (6437)

## Nuevo contrato del CLI

`maintenance/approver-rollover` permite `--standby-signature` junto a `--signature`, ambas sobre **el mismo** `approval.json` y digest `revocationauthority.Digest`. Este modo verifica simultáneamente que la firma principal pertenezca a la clave pública actual y que la segunda firma pertenezca a la clave pública standby, y que el documento no haya vencido. Rechaza firmas intercambiadas, ajenas, vencidas o documentos cambiados, y no permite `--expect-phase` simultáneamente (el modo de doble prueba comprueba todas las fases).

```sh
go run ./cmd/scavium-faucet/maintenance/approver-rollover \
  --approval /ruta/approval.json \
  --signature 'FIRMA_PRIMARIA_CANONICA_128_HEX' \
  --standby-signature 'FIRMA_STANDBY_CANONICA_128_HEX' \
  --primary-public-key 'CLAVE_PUBLICA_PRIMARIA_64_HEX' \
  --next-public-key 'CLAVE_PUBLICA_STANDBY_64_HEX' \
  --expect-chain-id 31337 --expect-token-id 'TOKEN_VERIFICADO'
```

La salida `dual_proof_verified=true` significa que **ambas firmas son criptográficamente válidas para las claves declaradas** sobre el mismo payload. La salida incluye explícitamente `deployment_authorized=false` y `revocation_authorized=false`: no autoriza promoción ni revocación en servidor. La identidad/independencia real de cada custodio y la custodia del hardware se verifican externamente. No guardar claves privadas ni secretos en servidor, shell history o ZIP; las firmas tampoco se deben publicar indiscriminadamente.

## Procedimiento de aceptación pendiente

1. Dos custodios independientes acuerdan un `approval.json` temporal y su digest por canal autenticado. Cada custodio firma localmente el digest en su equipo sin trasladar la clave privada.
2. En un equipo de inspección con las dos claves públicas, ejecutar la prueba dual y corroborar token, chain ID, vigencia y fingerprints con un canal independiente.
3. Antes de promover, desplegar configuración de coexistencia de claves públicas y ejecutar el preflight PX5.1; conservar evidencia de aprobación formal del cambio, backups y un plan de reversión seguro.
4. Promover **sólo mediante cambio autorizado de la configuración**: clave nueva como primaria, eliminar standby; comprobar en E2E real aceptación de nueva firma y rechazo de firma antigua. Verificar nonce único, versión de token y auditoría durable.
5. No reutilizar un `approval.json` de ensayo para revocar realmente. Una prueba criptográfica es independiente de la habilitación administrativa y de la seguridad del estado persistente.

Las pruebas Go focales cubren firmas válidas, cambiadas, expiradas y mezcladas. **No se han usado custodios ni hardware reales.** PX5.3 general sigue pendiente de promoción y validación real.

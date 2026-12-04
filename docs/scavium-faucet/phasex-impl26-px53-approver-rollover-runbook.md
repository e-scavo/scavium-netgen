# Implementacion 26 - PX5.3: procedimiento de rotacion Ed25519

**Estado:** capacidad de ensayo y verificacion offline implementada; rotacion sobre custodios reales pendiente. No cerrar PX5.3 general con un ensayo sintetico.

## Responsabilidades

- La clave PRIVADA Ed25519 vive solamente en una estacion o custodio independiente. Nunca subirla a la maquina del faucet, ni introducirla en variables de entorno, comandos de despliegue, Git o ZIP de incrementales.
- El faucet solo recibe las claves PUBLICAS hex canonicas: `SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY` (principal) y `SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY` (standby temporal).
- La autorizacion JSON se firma por el custodio usando el digest del contrato `revocationauthority.Digest` existente, no el JSON byte-a-byte. Ver `cmd/scavium-faucet/approve` para inspeccion de digest y firma.
- El comando nuevo `maintenance/approver-rollover` verifica la firma y simula las fases SIN mutar SQLite, enviar HTTP, almacenar claves privadas ni emitir credenciales.

## Ensayo previo con autorizacion independiente (en equipo de revision)

```sh
go run ./cmd/scavium-faucet/maintenance/approver-rollover \
  --approval /ruta/approval.json \
  --signature 'FIRMA_ED25519_128_HEX' \
  --primary-public-key 'CLAVE_PUBLICA_ACTUAL_64_HEX' \
  --next-public-key 'CLAVE_PUBLICA_NUEVA_64_HEX' \
  --expect-chain-id 31337 --expect-token-id 'TOKEN_VERIFICADO' \
  --expect-phase overlap
```

La firma y la autorizacion deben ser reales y actuales; los valores de ejemplo NO son credenciales. Guardar la evidencia de fingerprint y hash, nunca clave privada. El resultado `current=true/false`, `overlap=true/false`, `promoted=true/false` describe SOLO aceptacion criptografica en cada fase; **no** confirma que la revocacion deba ejecutarse, que exista el token, ni que el nonce este libre.

## Fases de despliegue seguro

1. **PREPARAR:** custodios distintos acuerdan las claves publicas y sus hashes. Verificar identidad y version del token con fuente separada. Obtener una autorizacion temporal de prueba valida para la estacion de revision.
2. **COEXISTENCIA:** cargar ambas claves PUBLICAS en la configuracion, validar con el CLI del ensayo y el preflight PX5.1 con `--require-rollover`. Controlar que los operadores sigan necesitando roles administrativos y que el endpoint real consuma nonce/version en SQLite.
3. **PROMOCION:** configurar la clave nueva como primaria y vaciar standby. Comprobar con `--expect-phase promoted` que la firma nueva pasa y que la antigua falla. Reiniciar siguiendo procedimiento de cambio autorizado; ejecutar E2E real solamente cuando el equipo determine la ventana.
4. **ROLLBACK:** antes de revocar por fuerza mayor una clave comprometida, seguir el protocolo de incidente; nunca reactivar una clave comprometida. En un cambio no comprometido, conservar el plan de retroceso y la trazabilidad de aprobaciones ya consumidas.

**No agregar claves privadas al faucet.** `approve`, `approver-rollover` y el preflight PX5.1 son herramientas de inspeccion, no software de firma.

## Pendiente operativo de cierre PX5.3

Custodios realmente independientes, firma externa verificable, promocion con operador autorizado, confirmacion de revocacion de una clave retirada, consumos/replay auditados y procedimiento documentado en el entorno real. Las pruebas internas de HTTP/SQLite existentes de la rotacion constituyen evidencia sintetica, no certificacion de produccion.

# SCAVIUM Faucet — Implementación 26 — Revocación extraordinaria: procedimiento seguro (corte 5360)

**Estado:** implementación técnica disponible en el incremental 5226–5362, NO habilitar en producción sin aceptación operativa. Este procedimiento no crea ni autoriza aprobaciones por sí mismo.

## Separación de responsabilidades

La persona administradora del Faucet dispone de credenciales de rol `admin`. Una persona o dispositivo **independiente** controla la clave privada Ed25519 y aprueba únicamente revocaciones extraordinarias justificadas. Una credencial administrativa no puede sustituir la firma independiente. La clave privada **nunca** se copia a la máquina del Faucet, su configuración, repositorio, logs o backups.

## Preparación y activación controlada

1. Crear la pareja Ed25519 en un equipo o dispositivo separado con un mecanismo de generación segura, custodia, copia de recuperación protegida y control de acceso documentados. Registrar quién controla la aprobación y la política de doble revisión. No usar la clave de firma de transacciones EVM ni claves de usuario como aprobador.
2. Configurar **solo la clave pública** de 32 bytes, hex minúsculo, mediante `SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY` y reiniciar de manera controlada después de validar la configuración. Si está vacía, el endpoint devuelve 503 y la función queda deshabilitada.
3. Antes de autorizar, revisar desde SQLite/administración el token, cadena configurada, versión `updated_at`, autoridad (owner), registro verificado aprobado, campañas dependientes y motivo documentado. La aprobación firma exactamente `token_id`, `chain_id`, `expected_version`, `current_authority`, `actor`, `reason`, `nonce`, `issued_at` y `expires_at` según `revocationauthority.Digest` (hash SHA-256 con separación de dominio y campos enmarcados). **No improvisar un algoritmo de serialización JSON para la firma:** el JSON HTTP es solo el sobre de transporte; la firma es sobre el digest definido por el código Go.
4. Cada aprobación debe tener nonce único, duración máxima de 15 minutos, actor y motivo verificables. El endpoint `POST /api/v1/admin/verified-revocation` exige bearer admin, `application/json`, `approval` y firma Ed25519 codificada en hex minúsculo. La firma se verifica otra vez antes del commit SQLite.
5. Ejecutar primero sobre copia de ensayo con journal realista. Verificar que se deshabilita el token y su cascada de campañas, que queda un solo evento `token_disable_extraordinary`, que `admin_extraordinary_token_revocations` contiene el recibo durable y que un replay devuelve 409 incluso tras reiniciar. En fallos, verificar rollback completo.

## Incidentes, rotación y revocación del aprobador

- Ante pérdida o sospecha de compromiso, deshabilitar inmediatamente borrando el valor de la clave pública y reiniciando; verificar que el endpoint devuelve 503. Conservar evidencia y revisar auditorías/recibos para decidir respuesta.
- Para rotar, generar una nueva pareja **fuera del servidor**, cambiar solo la clave pública por despliegue controlado, y validar nuevamente que la clave vieja es rechazada. La versión actual admite **una sola clave pública activa**; no ofrece solapamiento de claves ni anulación individual de aprobaciones ya emitidas. El cambio puede afectar solicitudes en curso y debe coordinarse con las operaciones.
- La rotación no borra el ledger de nonces consumidos; no reusar nunca un nonce histórico. Archivar evidencias firmadas y procedimientos fuera de banda de acuerdo con la política de auditoría.
- No ejecutar revocaciones extraordinarias por automatismos ni por un fallback en memoria. La operación es solo SQLite, habilitada expresamente y con rol admin más firma independiente.

## Límites aún pendientes

Falta aceptación desplegada, custodia/rotación probada por operadores reales, control de aprobación fuera de banda y revisión completa de permisos/proxies. SQLite integral y race general siguen diferidos al usuario; EVM externo también. El presente documento **no declara PX5.3 cerrado**.


## Corte 5368 — Inspector offline de autorizaciones

El comando de uso independiente `go run ./cmd/scavium-faucet/approve --approval /ruta/authorization.json` calcula y muestra el SHA256 canónico mediante `revocationauthority.Digest` e imprime `signature=NOT_VERIFIED`. Para comprobar la firma: `go run ./cmd/scavium-faucet/approve --approval /ruta/authorization.json --public-key <clave-publica-hex> --signature <firma-ed25519-hex>`. Emite `signature=VERIFIED` solo con firma válida y autorización dentro de vigencia. No realiza transacciones, llamadas RPC ni firmas; **no lee claves privadas**. El inspector debe correr fuera del host Faucet en estación de revisión independiente. El digest aislado NO es aprobación ni habilita revocación.

El detalle de auditoría extraordinaria se conserva mediante `approval_sha256` y ahora almacena `nonce_hex` y `reason_hex`: convertir ambos valores desde hexadecimal UTF-8 para lectura humana. No interpretar texto arbitrario del motivo como delimitadores `;clave=valor`. El ledger durable sigue almacenando nonce y campos originales, dentro de la misma transacción.


## Corte 5373 — Identificación durable de la clave de aprobación y rotación

La migración 067 añade `approver_key_sha256` al ledger inmutable `admin_extraordinary_token_revocations`. Cada nueva revocación registra el SHA-256 de los **32 bytes de la clave pública Ed25519** que verificó su firma, tanto en el recibo durable como en el evento `token_disable_extraordinary`. No se guarda clave privada. Los recibos emitidos antes de 067 conservan cadena vacía; no atribuirles retroactivamente identidad criptográfica inexistente.

La herramienta offline `approve` muestra `approver_key_sha256` **solamente después de verificar satisfactoriamente la firma** suministrada. La comparación entre la huella offline, el recibo durable y la auditoría sirve para identificar qué clave aprobó un evento tras rotación. No constituye por sí misma prueba independiente del contenido íntegro de una aprobación histórica: archivar por fuera del Faucet el JSON firmado, la firma y la clave pública, y comprobar el digest original. La continuidad del nonce y la inmutabilidad del recibo no sustituyen esa custodia.

**Rotación operativa:** desactivar acceso durante el cambio, respaldar SQLite, cambiar la **única** clave pública configurada, reiniciar, verificar que una firma de la clave antigua es rechazada y una firma nueva es aceptada sobre un token de ensayo diferente; comprobar que `approver_key_sha256` de recibos históricos sigue igual y que no se reutilizan nonces. El sistema no permite claves simultáneas ni revocación retroactiva de aprobaciones ya consumidas. La validación en producción y la custodia fuera de banda aún requieren aceptación humana.


## Corte 5381 — Comparación contra evidencia esperada sin operar SQLite

El comando de inspección `cmd/scavium-faucet/approve` admite `--expect-digest HEX` y `--expect-key-sha256 HEX` para comparar una aprobación con el digest acordado fuera de banda y con la huella registrada en el recibo durable. Los valores hexadecimales deben ser minúsculos y canónicos (64 caracteres). La comparación de huella requiere `--public-key` y `--signature`; no se considera comprobada identidad de aprobador si solamente se calcula un digest sin firma.

También admite `--expect-chain-id N` (decimal positivo sin ceros iniciales) y `--expect-token-id ID`. Si los valores difieren, la herramienta termina con error **sin emitir un resultado parcial**. Rechaza opciones duplicadas para impedir cambios silenciosos de archivo, clave o expectativas. Ejemplo orientativo para un operador que recibió una aprobación firmada:

```bash
go run ./cmd/scavium-faucet/approve \
  --approval /ruta/segura/approval.json \
  --public-key <ED25519_PUBLIC_KEY_HEX> \
  --signature <ED25519_SIGNATURE_HEX> \
  --expect-digest <APPROVAL_DIGEST_SHA256_HEX> \
  --expect-key-sha256 <APPROVER_KEY_SHA256_HEX> \
  --expect-chain-id 31337 --expect-token-id <TOKEN_ID>
```

Los valores de ejemplo son marcadores, no credenciales. Nunca incorporar la clave privada al servidor ni al comando. El revisor debe obtener el digest y la huella esperados por un canal independiente y conservar el JSON firmado. Si no se suministra firma, la salida indica explícitamente `NOT_VERIFIED`: la comparación sola **no** constituye una aprobación Ed25519 verificada. La aceptación en producción sigue pendiente.

El endpoint HTTP de revocación extraordinaria ahora envía `Cache-Control: no-store` para evitar almacenamiento intermedio accidental de su respuesta; las autenticaciones y los controles transaccionales existentes continúan intactos.


## Corte 5387 — Cotejo de recibo SQLite posterior a la operación (solo lectura)

La herramienta `cmd/scavium-faucet/receipt` permite revisar un recibo extraordinario ya consumido contra SQLite, **sin migrar la base, modificar estado ni ejecutar revocaciones**. Exige `--db`, `--nonce`, `--expect-digest`, `--expect-key-sha256`, `--expect-token-id`, `--expect-chain-id`, todos obtenidos a través de un canal de revisión independiente. El archivo debe existir, sin enlaces simbólicos. La herramienta utiliza SQLite `mode=ro` más `query_only` y verifica la correspondencia del ledger, auditoría extraordinaria única, token deshabilitado y campañas no activas.

Comando de referencia (valores ficticios reemplazables):

```bash
go run ./cmd/scavium-faucet/receipt \
  --db /ruta/segura/faucet.db --nonce NONCE_APROBADO \
  --expect-digest DIGEST_SHA256_HEX --expect-key-sha256 HUELLA_CLAVE_SHA256_HEX \
  --expect-token-id TOKEN_ID --expect-chain-id 31337
```

Sin aprobación firmada archivada, la salida señala `receipt_consistent=true` y `signature_verified=false`. **Consistencia SQLite no significa por sí sola firma criptográfica comprobada**. Para obtener `signature_verified=true`, añadir conjuntamente `--approval /ruta/approval.json`, `--public-key PUBLIC_KEY_HEX` y `--signature SIGNATURE_HEX`. El inspector verifica firma Ed25519 sobre digest canónico, identidad del nonce y atributos firmados frente al recibo. Una firma histórica puede estar vencida hoy y seguir siendo verificable como evidencia del pasado; esto **no autoriza una nueva operación**. Todas las discrepancias producen error sin informe parcial. El inspector no afirma que el estado operativo remoto esté actualizado ni certifica nodos EVM externos.


## Corte 5393 — Comprobación estructural y del archivo de recibos

El inspector offline de recibos `receipt` exige **un único registro de auditoría extraordinaria** con detalles canónicos, no una colección de campos encontrados por subcadena. Un registro con claves repetidas, añadidas o reordenadas se rechaza. Si se presenta la autorización archivada para verificar la firma Ed25519, también debe coincidir exactamente el motivo (`reason_hex`) auditado con el motivo firmado. Sin el archivo firmado, sólo se comprueba consistencia estructural y durable; no se atribuye verificación criptográfica de la razón.

En Linux, el inspector rechaza bases con más de un enlace físico para evitar inconsistencias de archivos WAL por rutas alternativas; vuelve a verificar la identidad del archivo antes de emitir el informe. Esta defensa no sustituye un mecanismo de apertura ligado a descriptor ni convierte la inspección en una transacción de snapshot multiproceso general. El procedimiento sigue siendo exclusivamente de lectura y sin claves privadas. No habilita revocaciones ni cambia los roles HTTP.


## Corte 5399 — Rotación controlada de la clave pública aprobadora

La clave independiente se conserva fuera del Faucet. Para una rotación sin interrumpir aprobaciones válidas se puede configurar expresamente `SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY` junto con `SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY`. Ambas contienen sólo claves públicas Ed25519 codificadas en hexadecimal (32 bytes). No se permite una clave secundaria sin principal ni la misma clave dos veces. La clave privada del aprobador no debe estar en el servidor Faucet.

Secuencia controlada: (1) verificar y registrar la huella de la clave nueva fuera de banda; (2) activar durante un período deliberado la secundaria, manteniendo la primaria; (3) comprobar en entorno de ensayo tanto firmas nuevas como existentes, el ledger de nonce global y huellas SHA256 del firmante; (4) retirar la clave antigua reemplazando la principal por la nueva y dejando vacía la secundaria; (5) reiniciar/desplegar y comprobar que la firma antigua ya no autoriza nuevas revocaciones. **Mientras ambas están configuradas, las dos autorizan operaciones.** Esta modalidad no es una revocación automática, por lo que ante compromiso de la clave antigua se debe omitir la superposición y retirar la clave comprometida inmediatamente. Para un token verificado, una firma válida sigue requiriendo credencial admin distinta, estado y versión actuales, vigencia de aprobación, nonce no consumido, y commit transaccional SQLite. Nunca registrar material privado ni firmar desde el Faucet.

Este corte certifica comportamiento focal HTTP+SQLite, no una operación de despliegue real ni una custodia externa auditada. Mantener el endpoint deshabilitado cuando no existe primaria. No modificar la política ordinaria de tokens verificados ni el fallback de administración.

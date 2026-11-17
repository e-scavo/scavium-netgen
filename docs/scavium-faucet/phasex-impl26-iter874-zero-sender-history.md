# Implementacion 26 - iteracion 874 (acumulativo 865-874 sobre 864)

## Hallazgo
La prevalidacion historica de `PrepareSignedTransaction` (873) aceptaba un `sender_address` de 20 bytes cero como identidad historica bien formada. Un emisor cero no representa una firma EVM valida, por lo que se debe bloquear la preparacion de nuevos pagos si aparece como evidencia historica corrupta.

## Cambio
La comprobacion transaccional de identidad historica rechaza explicitamente el emisor cero, sin eliminar ni corregir automaticamente la evidencia. La regresion 873 incorpora el caso. Esto no sustituye la auditoria de nonce, reconciliacion RPC, crash/restart, reorg o doble payout.

## Validacion
Comprobados formato Go, sintaxis Bash e integridad ZIP. No se ejecutaron tests Go 1.24+ en el entorno de empaquetado (Go 1.23.2). La validacion acumulada debe realizarse cuando se acuerde aplicar el bloque.

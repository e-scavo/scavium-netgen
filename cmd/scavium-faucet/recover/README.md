# Operador de recuperación fenced SQLite (Implementación 26, iteraciones 5268–5272)

Comando **optativo** y separado del servidor. No está conectado al worker y
no retransmite, firma, reencola ni libera nonces. Un éxito significa que el
proceso terminó correctamente bajo su lease; no autoriza reintentos de pago.

Ejemplo ilustrativo (reemplazar todos los valores por los de la red real):

```bash
go run ./cmd/scavium-faucet/recover \
  --execute \
  --db /ruta/absoluta/faucet.sqlite \
  --rpc https://rpc.ejemplo.invalid \
  --chain-id 31337 \
  --genesis-hash 0x<64-caracteres-hexadecimales> \
  --owner operador-recovery-1 \
  --confirmations 12 \
  --max-claims 20 \
  --lease-ttl 30s \
  --timeout 2m
```

La llamada **sólo debe hacerse con respaldo previo y durante una operación
administrativa expresamente autorizada**. Las opciones requieren consentimiento
`--execute`, base preexistente, chain ID y bloque génesis correctos, identidad
del operador, profundidad de confirmaciones y tamaño de lote acotados. El
comando rechaza errores de RPC, red incorrecta y errores del journal; no
considera esos estados como resolución exitosa. El lease se renueva en
SQLite y se libera de forma controlada incluso ante error/cancelación.

**Limitaciones:** `sqlite.Open` aplica las migraciones existentes; por eso
se requiere respaldar la base antes de ejecutar. Este comando no reemplaza la
validación final en testnet/mainnet externa ni las suites integrales locales.

## Validación adicional (iteraciones 5274–5277)

Las pruebas focales del comando ahora usan una base SQLite con un claim real
` sending ` y un journal que contiene una transacción EIP-155 firmada. Comprueban
que una confirmación inmadura no se persiste, que la confirmación canónica
madura se resuelve exactamente una vez, y que reorgs, ausencia de recibo,
interrupciones RPC, chain ID y génesis incorrectos no provocan un commit.
También se comprueba recuperación posterior sin crear otro pago.

La ruta `--db` debe apuntar directamente a un archivo regular existente;
se rechaza un enlace simbólico final para reducir el riesgo de seleccionar
por error otra base. El nombre `--owner` debe contener caracteres no blancos
y tener una longitud máxima de 128 bytes. Estos controles **no sustituyen**
la revisión de los permisos de archivos, de enlaces simbólicos en directorios
padre, ni el respaldo y ensayo previos. La prueba RPC sigue utilizando un
servidor Ethereum controlado, no una testnet externa.

## Barrera de selección SQLite (iteraciones 5279–5282)

Antes de abrir la base con migraciones, el operador ahora exige un archivo SQLite
con tablas `requests` y `signed_transaction_attempts` y las columnas mínimas
necesarias para recuperar el journal. Un archivo SQLite ajeno o de esquema
incompatible se rechaza sin migrarlo; una base antigua sin el journal esperado
requiere una actualización **separada y respaldada**, no ejecutada mediante el
comando de recuperación. También se rechazan enlaces simbólicos en cualquier
directorio padre del archivo elegido. Tras validar el bloque génesis RPC, se
comprueba que el mismo archivo sigue ocupando la ruta y se repite el preflight.
Estas medidas no sustituyen una instalación con directorios de permisos
restringidos: sigue habiendo una ventana TOCTOU antes de la apertura del driver
SQLite. Nunca ejecute la herramienta si otro usuario puede escribir o
renombrar los componentes de la ruta.


## Validación de parámetros y resultado (iteraciones 5290–5294)

`--owner` requiere un identificador ASCII estable de 1–128 bytes que empiece
por letra o dígito y sólo contenga letras, dígitos, punto, guion, subrayado
o dos puntos. No se admiten espacios, caracteres de control o Unicode ambiguo.

`--rpc` exige URL con host y transporte `http`, `https`, `ws` o `wss`;
se rechazan IPC, credenciales embebidas y fragmentos. La query puede incluir
parámetros necesarios para el proveedor RPC; proteger su exposición en argumentos
de proceso y registros. Preferir un endpoint HTTPS de acceso restringido.

Si la escritura del resumen falla **después** de reconciliar, el mensaje
`recovery completed; summary output failed` señala una salida de consola fallida,
no una reversión del commit SQLite. Antes de reejecutar, comprobar el estado
durable y la auditoría. El comando requiere un destino de salida no nulo.

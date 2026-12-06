# Aceptación propuesta — reclamo histórico web / QBFT dual — Corte 6524

**Ámbito**: criterios que pueden aceptarse una vez desplegado 6524 bajo control del operador. Ninguna comprobación de este documento ha sido ejecutada en TESTNET por este chat. No solicita un reclamo nuevo.

## PX5.2 — navegador real (sin nuevo pago)

1. Confirmar previamente desde DEV que `check-impl26-functional-6521-6524.sh` y build han pasado. No introducir el delta en TESTNET hasta que exista plan de Phase30, backup, rollback y autorización de despliegue. Confirmar SHA binario y JS público tras deploy, HTTPS y salud de servicio.
2. Desde un navegador limpio abrir `https://faucet.testnet.scavium.network`. Ir a **Check Existing Claim**, ingresar `claim_e982cdf56e6c1377e70b66174e33d115`, pulsar **Check Claim Status**. Esperado: resultado histórico **confirmed**, TX `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`. Registrar estado, hora, URL y el hecho de que solo se realizó `GET /api/v1/claim/...`.
3. Ingresar dirección pública histórica `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB` y pulsar **View Address History**. En la entrada del reclamo histórico usar **Check this claim**. Esperado: mismo ID/estado/tx sin un nuevo POST. Verificar no renderización cruzada con cambios de ID/dirección.
4. Verificar funcionamiento manual, conexión de wallet, selección de red y comportamiento de CAPTCHA **sin confirmar una nueva solicitud de pago**. Una prueba end-to-end con nueva transacción requiere acuerdo explícito aparte; no declarar como PASS lo no ejercitado.
5. Mantener separación entre evidencia API previa del pago histórico y esta futura evidencia interactiva del navegador: no inferir una aceptación remota de un PASS de fixture local.

## PX6.1 — dos operadores RPC reales (solo observación)

Se exige fijar dos endpoints con operadores **independientes** a través de `FAUCET_ACCEPTANCE_RPC_URL` y `FAUCET_ACCEPTANCE_SECONDARY_RPC_URL` en entorno controlado del operador. Ejecutar `python3 scripts/accept-impl26-px61-qbft-6500.py` (por defecto HTTPS; HTTP solo opt-in explícito en red de confianza). El script verifica ambos chain ID, génesis, bloque histórico, cabezal común, validadores QBFT y recibo EVM histórico exitoso con TX/bloque fijo. Su tráfico de red es JSON-RPC **POST de métodos de solo lectura**. No envía transacciones, cambia configuración ni actualiza SQLite.

**Resultado necesario pero no suficiente**: observación de ambos nodos PASS, documentación independiente de su titularidad/control y evidencia del procedimiento de finalidad QBFT. Dos nodos expuestos por el mismo operador no acreditan independencia. La concordancia de recibo no prueba por sí sola el valor transferido ni sustituye la aceptación SQLite+RPC+API previa.

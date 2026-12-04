# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6286

**ULTIMA BASE APLICADA CONFIRMADA: 6143 completo (6143.1-6143.6 incluidos).** Ultimo generado: **6144-6286** acumulativo DESDE 6143; incluye intactos todos los cortes 6152, 6163, 6176, 6188, 6200, 6215, 6225, 6237, 6249, 6260 y 6273. NINGUNO de ellos confirmado aplicado. Proxima iteracion **6287**. Si usuario confirma aplicado 6286, proximo diferencial 6287-N desde 6286; si no, conservar 6144-N desde 6143. Nunca renumerar ni reescribir auditoria append-only.

## Iteraciones efectivas 6274-6286

- 6274 RED: cuatro corrupciones fisicas de reserva historica v1 con token_type TEXT vacio podian eludir controles al escanear BLOB como string. Fixture inicial para preparar v1 vacia fallo por contrato de Prepare; se corrigio para representar una fila de legado v1 con token_type vaciado tras un ACK nativo valido. RED real reproducido, 4 subcasos.
- 6275 GREEN x2: version 1 exige almacenamiento TEXT en address, amount_wei, token_type y token_address ANTES de permitir excepcion legacy de token_type vacio. v0 conserva semantica historica sin nuevo binding economico.
- 6276 RED: mantenimiento aceptaba marcador 999_future_change.sql desconocido con todos los 001-101 presentes.
- 6277 GREEN x2: preflight rechaza marcadores no embebidos; afecta solo CLI de mantenimiento (preview, verify, apply), NO Open/Migrate general.
- 6278 RED: dos marcadores con nombre/applied_at como BLOB imprimible eran aceptados.
- 6279 GREEN x2: comprueba typeof(name) y typeof(applied_at) TEXT, conserva compatibilidad de textos historicos.
- 6280 PASS: regresion focal ACK/SQLite/mantenimiento x2.
- 6281 PASS: suite CLI de mantenimiento x2, go vet tres paquetes y builds de faucet/CLI.
- 6282 RED: vista schema_migrations, tabla sin PK y nombre BLOB PRIMARY KEY suplantaban tabla de migraciones conservando las filas.
- 6283 GREEN x2: exige tabla fisica, name TEXT PK y applied_at TEXT NOT NULL; sin imponer hash literal de DDL.
- 6284 PASS: regresion final ACK/SQLite y CLI x2, go vet y compilacion faucet/CLI.
- 6285-6286: auditoria y documentos de continuidad, manifiesto, DIFF, ZIP CRC/SHA256 y reconstruccion independiente contra base 6143.

**Cuatro ciclos RED->GREEN reales y diez subcasos reproducidos (4+1+2+3).** Ocho iteraciones de codigo/pruebas (6274-6279,6282-6283), tres de validaciones (6280-6281,6284) y dos de consolidacion (6285-6286). Dos archivos productivos modificados y cuatro test nuevos. Ninguna migracion SQL 001-101 modificada. No tests de infraestructura real.

**Global historico 82% -> 82% (0pp); 18% pendiente. PX5/X.5 sin denominador ponderado auditado, cero hitos generales 100%.** Subbloques focales de reserva ACK legacy v1 y preflight de marcadores reforzados en sinteticos. Estos controles no prueban autenticidad frente a un atacante con control total de SQLite.

**APLICAR** incremental acumulativo 6144-6286 directamente sobre 6143, con backup SQLite consistente antes de arrancar. No ejecutar backfill productivo. Suite general, SQLite integral, race y E2E largos diferidos por acuerdo. Si hay marcadores de esquema no embebidos en DB real, el CLI ahora los rechaza (sin modificar datos); investigar en copia, no eliminar marcadores automaticamente.

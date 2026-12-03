# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6129

**ULTIMA BASE APLICADA CONFIRMADA: 5994.** Ultimo estado generado antes: `5995-6112`, SIN CONFIRMACION DE APLICACION. Este corte `5995-6129` es un ZIP DIFERENCIAL ACUMULATIVO DESDE 5994, no desde 6112. Siguiente iteracion 6130; si 6129 es aplicado, diferencial 6130-N desde 6129; si no, continuar 5995-N desde 5994. No reiniciar numeracion. Preservar historico append-only.

## Cambios materiales 6113-6129

Un unico archivo productivo Go intervenido: `cmd/scavium-faucet/internal/store/sqlite/store.go`; cinco archivos Go nuevos de pruebas focales, ningun SQL de migracion cambiado o nuevo (ultima migracion sigue siendo 101). Se audito el motor de upgrades y se cerraron seis grupos de fallos con RED reproducible antes de GREEN:

1. 6113-6115: parser de migraciones separaba semicolons dentro de literales, quitaba lineas `--` dentro de cadenas multiliena y aceptaba un marcador `migration:single-statement` dentro de datos SQL. El nuevo parser reconoce delimitadores/comentarios/identificadores citados; solo interpreta el marcador dentro de comentarios SQL reales. Una primera version GREEN fallo ante migracion historica 057 (DDL seguido de dos triggers); se corrigio sin editar 057 y el upgrade historico paso.
2. 6116: una base con marcadores de 096-101 pero un trigger de recuperacion de pagos faltante podia ser reabierta (seis subtests RED). `Migrate` ahora exige la presencia de los seis triggers criticos y falla de forma explicita; NO intenta recrear evidencia ni reescribir datos.
3. 6117: comentario de bloque SQL sin cerrar podia dejar una tabla instalada y el marcador aplicado. Validacion de delimitadores incompletos aborta la transaccion entera antes del DDL.
4. 6119-6120: columnas preexistentes con tipo, NOT NULL o DEFAULT incompatibles se aceptaban por la regla generica `duplicate column name`. La excepcion de upgrade parcial ahora consulta `pragma_table_info` y solo admite definiciones equivalentes en esas dimensiones. Se preserva la reparacion legitima con columna correcta.
5. 6121: script vacio o solo comentarios podia registrar un marcador aplicado sin ejecutar SQL. Ahora se rechaza y revierte sin marcador.
6. 6124: `CHECK` ausente en columna preexistente aun era aceptado por el reparador; se comprueba la clausula CHECK esperada en el SQL de la tabla antes de convalidar un duplicado. Las constraints equivalentes insertadas por el mismo DDL pasan. No se afirma un analizador semantico SQL universal.

Los 18 casos/subcasos RED comprobados son 3 del parser, 6 de triggers faltantes, 1 comentario abierto, 3 columnas incompatibles, 4 scripts vacios/comentarios y 1 CHECK ausente. Se hicieron GREEN, regresion y compilacion. Las pruebas 6125 anadieron cobertura positiva para identifiers citados, comentarios de bloque y columnas con CHECK equivalente.

## Validaciones y limites

Pruebas focales SQLite de migraciones, upgrades parcialmente aplicados, signed journal y pruebas administrativas historicas `-count=2` PASS. `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS, `go build -p 2 ./cmd/scavium-faucet/...` PASS. IP/abuso focal y RPC/watcher simulado PASS. Se ejecuta regresion focal sobre el repositorio reconstruido desde el ZIP antes de entregarlo, con log separado. NO se ejecuto SQLite integral concluyente, race general, `go test ./...` ni E2E largos por ACUERDO. No se probo copia SQLite REAL del usuario, RPC EVM real, Flutter, XFF/proxy/firewall operativo ni custodios Ed25519 reales.

Proteccion de seis triggers 096-101 es deteccion de AUSENCIA, no autenticacion contra atacante que cambie el esquema conservando nombres, ni verificacion de todo el esquema; el esquema historico no fue reescrito. Comparacion de CHECK es textual normalizada, no equivalencia de todos los posibles SQL.

## Estado de hitos generales

PX1 pendiente: migraciones 069-101, backup/restore/rollback sobre una copia de DB real, no comprobada; motor de migraciones mejorado y tests de upgrades focales PASS. PX5.1 pendiente XFF/proxy/firewall/roles real; PX5.2 pendiente Flutter Wallet/captcha/proof-IP/E2E; PX5.3 pendiente aprobadores Ed25519 independientes y rotacion; PX5.4 pendiente RPC EVM externo y fallas de transporte; PX5.5 integral SQLite/race/E2E largos DIFERIDOS; PX6.1 finality/reorg con cadena real; transversal pendiente carga multiproceso sostenida y linaje historico residual. Ningun hito general declarado 100% cerrado.

**Global historico 82% -> 82% (0pp); 18% pendiente. PX5/X.5, avance funcional granular y porcentajes por hito NO cuantificables por ausencia de ponderaciones historicas.** Recomendacion provisional: APLICAR acumulativo 5995-6129 directamente sobre 5994 (con respaldo SQLite por migraciones 074-101); no aplicar 6112 por separado. El usuario confirma la base aplicada.

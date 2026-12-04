# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6306

**ULTIMA BASE APLICADA CONFIRMADA: 6143 completo (6143.1..6143.6).** Ultimo generado: **6144-6306**, diferencial acumulativo desde 6143; incluye intactos todos los cortes 6152..6295 (ninguno confirmado aplicado). **Proxima iteracion 6307**. Si usuario confirma aplicado 6306, siguiente ZIP 6307-N desde 6306; de lo contrario continuar **6144-N desde 6143**. Mantener auditoria append-only, manifiesto SHA256, DIFF y tres documentos de continuidad.

## Iteraciones reales 6296-6306

- 6296 RED: `InspectDurableAck2749` devolvia pending sin error ante ventana RPC de otro claim con el mismo hash (`TEXT`), pese a propiedad contradictoria de la transaccion; caso BLOB agregado y fixture de limpieza corregido.
- 6297 GREEN -count=2: verifica propietario ajeno de hash de ventana RPC en el mismo snapshot, incluyendo `CAST(BLOB AS TEXT)`; ventana para hash no relacionado no invalida el estado pendiente.
- 6298 RED: cinco corrupciones de `sqlite_sequence` (`abuse_signals` sin entrada, seq=0, seq negativo, texto y BLOB) se aceptaban por el preflight aunque alteraban identidad de cursor.
- 6299 GREEN -count=2: valida metadata `sqlite_sequence` y alto ID contra valor entero positivo. Tabla vacia autentica y contador conservado tras borrados siguen permitidos.
- 6300 RED: dos variantes de nombre de secuencia con capitalizacion diferente pasaban en tabla vacia; una secuencia duplicada ya era rechazada y sigue cubierta.
- 6301 GREEN -count=2: compara nombres potencialmente equivalentes de forma case-insensitive y exige nombre exacto de tipo TEXT; rechaza duplicados.
- 6302: regresion seleccionada detecto incompatibilidad del texto de error historico de ACK confirmado con ventana RPC global; se conserva prioridad de ese error y deteccion nueva en estado pendiente. Regresion final seleccionada -count=2 PASS.
- 6303: test CLI integral acotado: `--verify-only`, `--preview` y `--apply` rechazan seq=0, dejan la IP intacta, y caso legitimo pasa; -count=2 PASS.
- 6304: CLI focal -count=2, go vet y go build de faucet y CLI, todos PASS.
- 6305-6306: documentacion, auditoria append-only, diff, manifest y empaquetado con reconstruccion contra ZIP completo 6143.

Tres ciclos RED->GREEN con **8 subcasos RED concluyentes** (1 hash RPC TEXT, 5 de secuencia y 2 alias mayusculas; nota: en el primer RED solo el caso TEXT se reprodujo aisladamente antes de reparar el fixture BLOB). La secuencia duplicada estaba bloqueada por la primera correccion, y su test es positivo. Sin nuevas migraciones SQL ni cambios a 001-101. Cambios productivos: inspector ACK, preflight mantenimiento y helper nuevo de secuencia. Pruebas nuevas: un archivo ACK, uno store mantenimiento y uno CLI.

## Hitos y limites

PX1 upgrade real 069-101, backup/rollback y drift restante; PX5.1 firewall/proxy/XFF/roles desplegados; PX5.2 backfill real en copia, Flutter/captcha/proof-IP/adapters/E2E; PX5.3 custodios Ed25519 independientes y rotacion; PX5.4 RPC EVM real/failover; PX5.5 SQLite integral/race/E2E largos diferidos; PX6.1 reorg/finality real; transversales contencion multiproceso sostenida e integridad historica residual. **Global historico 82%/18% (0pp); PX5/X.5 sin denominador ponderado; ningun hito general 100% cerrado.**

Tests reales PASS: nuevas focales x2, ACK/SQLite seleccionados x2, CLI seleccionado x2, vet y builds. Primer comando de compilacion inicial agoto timeout y no se computa PASS/FAIL; primer run de regresion ACK detecto compatibilidad fallida que se corrigio y revalido. Suites integrales y race diferidas por acuerdo; entorno real sin ejecutar. Guardas no certifican datos frente a control total del archivo SQLite ni sustituyen ventana exclusiva de mantenimiento. **APLICAR** acumulativo 6144-6306 directamente sobre 6143 con backup previo; no ejecutar backfill productivo ni suites integrales ahora.

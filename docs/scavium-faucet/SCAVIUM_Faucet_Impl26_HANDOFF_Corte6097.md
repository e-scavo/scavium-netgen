# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 6097

**ULTIMA BASE APLICADA CONFIRMADA: 5994. ULTIMO CORTE GENERADO: 5995-6097, aun NO confirmado aplicado. PROXIMA ITERACION: 6098.** El ZIP es DIFERENCIAL ACUMULATIVO desde 5994: contiene todos los cambios 5995-6097. No asumir aplicados 6011/6024/6038/6055/6068/6097 sin confirmacion del usuario. Mantener prefijo append-only de auditoria y no reiniciar numeracion.

## Trabajo efectivo desde el ultimo corte 6068

Se detectaron 16 escenarios RED de perdida de reserva de claves en recibos durables. Tres familias (token, invitacion y mutaciones administrativas de campana) permitian: (a) DELETE, (b) UPDATE de campos de clave primaria/namespace, (c) INSERT OR REPLACE que elimina implicitamente el recibo sin disparar BEFORE DELETE con recursive_triggers=OFF. Nueve RED originales reproducidos.

Migraciones aditivas **080-088**: tres triggers DELETE (080-082); tres UPDATE OF campos identidad (083-085); tres BEFORE INSERT que bloquean REPLACE sobre clave existente (086-088). Las actualizaciones de campos de resultado, solicitud y auditoria usadas por fixtures historicas siguen posibles para ejercitar deteccion de replay. Se conserva el comportamiento historico sin backfill ni mutacion de recibos.

En otras siete familias, los triggers de inmutabilidad ya existentes no impedían el REPLACE interno de SQLite: blocklist, allowlist, claim control, runtime policy, mode, registration review y verified activation. **Siete RED reproducidos**; migraciones aditivas **089-095** incorporan BEFORE INSERT que rechaza clave primaria previamente reservada. En total, 16 escenarios RED/GREEN cerrados mediante 16 nuevas migraciones SQL, sin cambios de codigo Go productivo.

Tests nuevos: `admin_receipt_namespace_guards_iter6069_test.go`, `admin_receipt_upgrade_multiprocess_iter6078_test.go`, `admin_receipt_replace_legacy_iter6080_test.go`, `admin_receipt_replace_upgrade_iter6088_test.go`. Los tests focales de upgrade retiran sinteticamente los triggers 080-088 o 089-095 en copias temporales, conservan recibos, aplican concurrentemente las migraciones desde 3 procesos, comprueban marcadores unicos, comparan todas las columnas originales y revalidan los rechazos; PASS x2.

## Pruebas y limites

RED_6069.log (9 RED), RED_6080.log (7 RED); GREEN_6077/6079/6087/6088/6092 (PASS); CROSS_6093.log (86 fuentes de SQLite, 44 archivos de tests, `-count=2`, PASS); IP_6093.log y CHAIN_6093.log (RPC simulado) PASS; VET_6094.log y BUILD_6094.log PASS. Las tres suites prolongadas, `go test ./...`, SQLite integral concluyente, `go test -race` general y E2E largos siguen **DIFERIDOS POR ACUERDO**. No hubo validacion sobre SQLite real del usuario, RPC EVM real, Flutter, proxy/XFF reales ni hardware.

Esta mitigacion cubre INSERT OR REPLACE, DELETE y UPDATE de identidad para las tres primeras familias; las otras siete ya tenian triggers contra UPDATE/DELETE y ahora protegen REPLACE. No autentica criptograficamente un ledger si un administrador puede quitar triggers/cambiar schema o rehacer toda la BD. Las limitaciones de evidence pre-075 se mantienen.

## Hitos y continuidad

PX1 pendiente: backup/restore y upgrade REAL 069-095; PX5.1 pendiente XFF/proxy/firewall/roles desplegados; PX5.2 pendiente Wallet Flutter/captcha/proof-IP/adapters y E2E; PX5.3 custodia independiente Ed25519; PX5.4 RPC EVM real y transporte; PX5.5 SQLite integral/race/E2E prolongados diferidos; PX6.1 finality/reorg real; transversal contencion multiproceso sostenida e integridad temporal de legacy. No hay un hito general completado.

Indicador global historico **82% implementado / 18% pendiente (+0pp)**. X.5 y avance funcional granular no son cuantificables con ponderacion heredada. Decision **APLICAR** acumulativo 5995-6097 sobre 5994, tras backup de SQLite debido a migraciones 074-095. No aplicar 6068 por separado. Tras confirmacion, nueva base 6097 y proximo diferencial 6098-N; si no, continuar 5995-N desde 5994.

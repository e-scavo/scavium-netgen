# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 6024

**Base aplicada confirmada: 5994.** 5995-6011 se genero SIN confirmacion de aplicacion. Nuevo paquete acumulativo `scavium-netgen-phaseX.impl26.iter5995-6024.zip`; proxima iteracion 6025. El arbol de trabajo procede de 5982 completo + 5983-5994 aplicado + 5995-6011 generado + nuevos cambios 6012-6024. Nunca cambiar la base aplicada por inferencia.

## Cambios productivos nuevos 6012-6024

Archivo modificado: `cmd/scavium-faucet/internal/store/sqlite/store.go`.

1. `applyMigration`: se elimina la ventana de carrera entre `Migrate` SELECT y la ejecucion de DDL. `INSERT ... ON CONFLICT(name) DO NOTHING` al inicio de la misma transaccion de migracion reserva la escritura y se salta DDL si otro migrador ya confirmo. Marcador provisional revierte con cualquier error SQL. Tests `migration_concurrent_iter6012_test.go` (RED real previo, GREEN x2, procesos y rollback).
2. `UpdateFaucetTokenWithAuditKey`: el replay comprueba version del receipt, auditoria original unica y que el resultado coincide con el fingerprint canonico de la solicitud. Se preserva aceptacion de hashes anteriores con campos crudos/Source si los campos efectivos coinciden. Tests `token_update_receipt_iter6016_test.go` RED de cuatro alteraciones/GREEN x2 y `token_update_legacy_iter6020_test.go` PASS x2.
3. `ReviewTokenRegistrationAtomicKey4305`: el replay no devuelve una lectura externa despues de commit sin inspeccionar el estado; revisa status/reason/version y cronologia con la auditoria unica en una sola transaccion. El audit historico usa fecha RFC3339 a segundos, aunque receipt mantiene precision completa. Test `registration_review_receipt_iter6018_test.go` RED de cuatro alteraciones/GREEN x2. Error tipado `ErrRegistrationReviewReplayStale6018`.

**Se arrastran desde el corte aun sin aplicar 5995-6011:** cambios de claim control, allowlist, blocklist y migracion 074 (marcador insert/noop), con sus cinco tests y seis documentos. No se modifican migraciones 001-074 por esta intervencion.

## Evidencia

- RED Migrate: UNIQUE schema_migrations, tabla duplicada y `Open` multiproceso. RED update: cuatro falsificaciones; RED review: cuatro falsificaciones. Todos GREEN despues de codigo. Se preservan logs RED/GREEN en trabajo local y se resumen en validaciones del corte 6024.
- Focal SQLite de 24 archivos test + 84 fuentes productivas `-count=2` PASS, despues de agregar al set test `token_disable_atomic_iter4459_test.go` que contiene fixture `seedToken4459`. El primer intento fallo de compilacion solo por test fixture omitida; se corrigio seleccion.
- `go vet` 84 fuentes PASS, `go build ./cmd/scavium-faucet/...` PASS, `go test` iputil/abuse PASS. No SQLite integral, `go test -race` general ni E2E largos por acuerdo.
- Reproducciones SQL sinteticas y procesos reales en el mismo entorno Go1.23.2 linux/amd64, modulo 1.23.2, dependencias offline. NO pruebas SQLite REAL del usuario / EVM/Flutter/proxy/hardware.

## Hitos y riesgos

PX1 pendiente: backup/restauracion y upgrade real 069-074. PX5.1 pendiente despliegue proxy/firewall/XFF. PX5.2 parcial: wallet Flutter Web/Android y captcha/riesgo/adapters/antifraude E2E. PX5.3 Ed25519 operacional independiente. PX5.4 RPC real. PX5.5 integrales deferidas. PX6.1 finality/reorg con cadena EVM real. Transversal: contencion multiproceso sostenida y regresiones historicas no cubiertas. Un hash/datos de auditoria en la misma SQLite no acreditan integridad criptografica contra reescritura de BD completa. **No se cerro hito general. 82% global historico, 18% pendiente (+0pp), X.5 sin denominador ponderado comprobable.**

**Decision APLICAR** ZIP acumulativo 5995-6024 sobre 5994 tras backup de BD (incluye 074). Una vez confirmado nuevo corte aplicado 6024, siguiente iteracion 6025 diferencial 6025-N. Si no confirma, continuar acumulando 5995-N contra 5994.

## Regla de integridad

Verificar CRC, SHA256 externo, listado de rutas, manifiesto de hashes y reconstruccion ZIP sobre 5994. La auditoria conserva EXACTOS los bytes historicos de la base aplicada y agrega solo nuevos cortes al final; 3 documentos nuevos de continuidad `*_Corte6024.md`, mas los del corte 6011 acumulado. El manifiesto omite su propia entrada para evitar recursion.

**Verificacion post-reconstruccion de codigo:** 5849 archivos exactos desde 5994, pruebas SQLite focales 25 archivos tests/84 fuentes productivas `-count=2` PASS en el arbol reconstruido, no solo en el de trabajo. No se considera suite integral.

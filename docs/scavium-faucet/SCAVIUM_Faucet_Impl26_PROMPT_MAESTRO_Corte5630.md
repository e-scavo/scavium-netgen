# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5630

**Ultima base efectivamente aplicada por el usuario: 5580. Ultima iteracion generada: 5630. Proxima iteracion: 5631.** ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5581-5630.zip` respecto a 5580, incluyendo 5581-5591, 5592-5605 y 5606-5620 NO aplicados. **NO APLICAR TODAVIA**; hito general PX5.2 abierto pese al cierre transaccional backend. Mantener numeracion y prefijo historico de auditoria.

## Trabajo real 5621-5630

- 5621 RED: insercion competidora entre preflight y escritura permite segundo claim SQLite pese a cooldown (`TestIter5621...`, falla reproducida).
- 5622 GREEN: writers SQLite nuevos con verificacion de cooldown bajo BEGIN IMMEDIATE; comprobacion token-scoped, prioridad de runtime_policy y tipo `domain.ClaimCooldownError` para RetryAfterSeconds; interfaces opcionales preservan APIs historicas.
- 5623: override runtime probado con reclamo competidor y recuperacion de clave idempotente.
- 5624: firma Wallet real, prueba one-use sobrevive rechazo por cooldown, se consume una sola vez al commit posterior.
- 5625: regresion Faucet/HTTP/SQLite PASS; barrido admin amplio no concluyo por timeout y NO se cuenta.
- 5626: admin focal, vet ocho paquetes y build Faucet PASS.
- 5627: dos conexiones SQLite reales y override alterado durante preflight; error inicial de escenario por cooldown cero, corregido y GREEN x5.
- 5628: **73 principales + 44 subpruebas PASS**, `go vet -tests=false` 8 paquetes PASS y `go build ./cmd/scavium-faucet/...` PASS.
- 5629-5630: documentacion, auditoria append-only, paquete diferencial y validacion de integridad. Estos dos cortes documentales no se computan como ciclos de implementacion de codigo.

**Archivos productivos modificados:** `internal/faucet/persistent_service.go`, `internal/store/sqlite/store.go`; nuevo `internal/domain/claim_cooldown_iter5622.go`; nuevo test focal `internal/faucet/claim_cooldown_atomic_iter5621_test.go`; `docs/scavium-faucet/api.md` y auditoria/documentos. No cambios de `go.mod`, `go.sum`, migraciones SQL, fallback de seguridad, XFF o revocacion ordinaria.

**Politica de pruebas y seguridad:** Go1.23.2 Linux amd64 offline (`GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOMODCACHE=/mnt/data/impl26-5581-work/deps` como ejemplo). Ejecutar pruebas puntuales; SQLite integral, race general y E2E prolongados corren localmente por acuerdo. No declarar validado el entorno EVM externo ni Flutter. No habilitar revocacion ordinaria de tokens verificados, ni relajar custodia Ed25519 o proxy/XFF. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` append-only (nunca insertar encabezados arriba).

## Hitos y avance global

- PX1: snapshots historicos reales y aceptacion original pendientes.
- PX5.1: falta despliegue/proxy/firewall/XFF/roles verificados externamente.
- PX5.2: backend SQLite cooldown atomico cerrado como bloque focal; pendiente integracion Flutter Wallet y aceptacion completa con captcha/risk/campanas/proof/IP.
- PX5.3: custodia, rotacion Ed25519 y aprobacion independiente bajo controles reales pendientes.
- PX5.4/PX6.1: nodo RPC EVM externo y E2E finality/reorg pendientes.
- PX5.5: SQLite integral concluyente, race general y ~46 E2E historicos del usuario diferidos.

**Porcentaje global historico 82% implementado /18% pendiente; cambio +0 pp formales.** X.5 y porcentajes por hito/funcional separado no poseen ponderacion verificable: no inventar cifras. Ningun hito general nuevo cerrado.

**Incidente heredado 5580:** el ZIP pasa CRC pero siete tests no coincidieron con los SHA del manifiesto historico y el log 5580 se recupero desde un adjunto. No se cambiaron tests especulativamente. Manifiestos anteriores son registros de sus cortes y no deben compararse con ficheros productivos evolucionados. Verificar cada nuevo ZIP con el manifiesto Corte5630, CRC y SHA256 final; el diferencial 5581-N se compara siempre contra la base aplicada 5580.

En el siguiente chat: leer los ultimos parrafos de auditoria, HANDOFF, PROXIMA_TAREA y log. Continuar desde 5631 con pruebas RED/GREEN y diferencial acumulativo 5581-N sobre base 5580 hasta confirmacion distinta.

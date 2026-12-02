# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5645

**Ultima base efectivamente aplicada: 5580. Ultimo corte generado: 5645. Proxima iteracion: 5646.** El ZIP `scavium-netgen-phaseX.impl26.iter5581-5645.zip` es acumulativo frente a 5580 y contiene los cortes NO aplicados 5591, 5605, 5620 y 5630. **NO APLICAR TODAVIA.**

## Trabajo real 5631-5645

- 5631-5632 RED: reclamo con `CreatedAt` historico permite otro durante cooldown y public eligibility devuelve true pese a aprobacion efectiva reciente.
- 5633 GREEN: nuevo reader `LastCooldownApprovalAt` con procedencia snapshot/contabilidad/creacion; writer consulta bajo el lock transaccional SQLite. No cambia cronologia visible de los claims.
- 5634: regresiones detectadas y corregidas del interleaving heredado (5621/5623/5624/5627) y del reloj congelado 600s/601s; preflight mantiene contrato previo.
- 5635-5636: orden exacto con nanosegundos y offsets; corrupcion antigua de `approved_at` no puede ocultarse tras una fila valida; RED/GREEN.
- 5637: HTTP status/eligibility para un claim durable de creacion historica PASS.
- 5638-5641: limite `domain.MaxCooldownSeconds`, previene overflow `time.Duration` en config/admin/policy/writer y memoria; RED/GREEN, rechazo sin efectos colaterales.
- 5642: 132 pruebas principales y 78 subpruebas focales PASS, cinco paquetes, -count=2; corregido reloj artificial obsoleto del test de paridad 5601, no se reescribio el comportamiento productivo para ajustar esa suposicion.
- 5643: go vet -tests=false ocho paquetes PASS y go build ./cmd/scavium-faucet/... PASS, Go 1.23.2 offline.
- 5644-5645: documentacion, auditoria append-only, ZIP acumulativo contra 5580, comparacion con 5630, manifest/hash/CRC. No se cuentan como iteraciones de implementacion de codigo.

**Archivos afectados:** sqlite store.go + nuevo helper cooldown_approval_iter5633.go, faucet/persistent_service.go, service.go, admin/admin.go, config/config.go, domain/claim_cooldown_iter5622.go, tests 5631/5632/5635/5636/5637/5639/5640/5641, correccion focal del reloj en `eligibility_parity_iter5601_test.go`, API y auditoria. No migraciones SQL, go.mod/go.sum, revocacion ordinaria de tokens verificados ni changes de proxy/XFF.

## Hitos y porcentaje

- PX1: pendiente snapshot historico original/aceptacion.
- PX5.1: pendiente despliegue real proxy/firewall/XFF/roles.
- PX5.2: backend cooldown por aprobacion, integridad y duracion corregido; pendiente Flutter Wallet completo y aceptacion end-to-end con captcha/risk/campanas/Wallet proof/IP.
- PX5.3: custodia, rotacion Ed25519 y aprobacion independiente operativas pendientes.
- PX5.4/PX6.1: nodo RPC EVM externo, finality y reorg pendientes.
- PX5.5: SQLite integral concluyente, race general y E2E prolongados locales diferidos.

**Historico global 82% implementado/18% pendiente (+0 pp respecto a 5630); X.5, por hito y % funcional independientes sin ponderacion historica defendible. Ningun hito general nuevo cerrado.**

**Politica de pruebas:** solo focales, vet sin tests y build Go 1.23.2 offline: `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOMODCACHE=/mnt/data/impl26-5581-work/deps` como referencia. Suites SQLite integral, race general y E2E largos diferidas por acuerdo, ejecutadas por usuario localmente. Sin validacion de Flutter, RPC EVM, proxy/firewall en produccion ni controles externos Ed25519. Mantener el fallback de seguridad, XFF restringido y la prohibicion de revocacion ordinaria de tokens verificados.

**Integridad heredada 5580:** siete hashes de tests en manifiesto 5580 discordantes con los bytes del ZIP original, mas un log 5580 restaurado desde adjunto valido. No sustituir pruebas historicas sin evidencia. Los manifiestos historicos 5591, 5605, 5620 y 5630 no deben compararse con ficheros productivos evolucionados; usar MANIFEST_Corte5645 para este corte. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` append-only (nunca insertar datos al principio). ZIP futuro siempre contra 5580 hasta confirmacion explicita del usuario.

En chat nuevo: comenzar con HANDOFF y PROXIMA_TAREA del corte 5645, revisar auditoria al final; siguiente 5646, hacer ciclos RED/GREEN reales, entregar diferencial acumulativo 5581-N verificado contra ultima base aplicada 5580.

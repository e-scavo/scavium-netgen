# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 6011

**Base confirmada APLICADA: 5994. Incremental 5995-6011 generado, aun NO APLICADO hasta confirmacion. Proxima iteracion 6012.** La base 5994 fue reconstruida desde ZIP completo 5982 + ZIP incremental 5983-5994, sobre la que se implementaron los cambios posteriores. El ZIP nuevo es diferencial estricto desde 5994. Se conserva auditoria historica append-only.

## Cambios realizados y regresiones

1. `claim_control_key_iter4245.go`: `AdminClaimControlWithAuditKey` en replay exige status esperado por operacion, version y receipt timestamp identicos, y creacion canonica no futura. Se detectaron 6 RED antes de GREEN; `claim_control_receipt_binding_iter5995_test.go`. Los receipts historicos pre-072 sin snapshot valido continuan reejecutandose; no se atribuyen garantias nuevas retroactivas sobre payload antiguo.
2. `allowlist_key_iter4233.go` y `migrations/074_admin_allowlist_receipt_origin_kind.sql`: nueva marca durable `receipt_kind` en altas/no-op de allowlist dentro de transaccion. Legitimos receipts pre-074 se mantienen sin backfill (`''`). RED de 2 falsificaciones de generacion -> GREEN. `allowlist_origin_generation_iter5999_test.go`, `allowlist_upgrade_iter6001_test.go`, `allowlist_multiprocess_iter6006_test.go`. SQL upgrade sintetico, reopen, tipo corrupto, generacion futura, 3 procesos con misma clave y rollback transaccional PASS.
3. `blocklist_key_iter4223.go`: valida motivo persistido contra request original, version inicial de add contra receipt/audit y marker vacio de remove. RED de 3 escenarios, GREEN y compatibilidad con IPv6 historico. Test `blocklist_receipt_content_iter6003_test.go`.

**Tres fuentes Go productivas modificadas, cinco tests nuevos, una migracion aditiva 074.** No se modifican Go modules, migraciones 001-073, autoridad on-chain, Wallet, proxy/XFF, ni red RPC. Los recibos/admin hashes no proporcionan autentificacion MAC frente a reescritura completa de la BD.

## Evidencia y limitaciones

- Go 1.23.2 linux/amd64, modulo 1.23.2, GOPROXY=off con 166 deps modulos en ZIP offline. RED: seis claim, dos allowlist y tres blocklist. GREEN: todos reproducidos y rechazados.
- Seleccion focal de 23 archivos test / 84 fuentes productivas SQLite, `-count=2` PASS, incluye pruebas de claves/autoridad/auditoria/legacy/reopen/multiproceso. Subprocesos reales de allowlist PASS. `go vet` de 84 fuentes PASS; `go build ./cmd/scavium-faucet/...` PASS. `iputil`, `abuse`, query plan/legacy blocklist e inspeccion chain RPC simulada PASS.
- **Diferido por acuerdo:** SQLite integral concluyente, race general, E2E extensos y suite general `go test ./...`.
- **No ejecutado por entorno:** migracion en SQLite real del usuario (069-074), despliegue XFF/proxy/firewall, EVM RPC real y reorg real, Wallet Web/Android y custodios Ed25519/hardware. SQLite upgrades fueron sinteticos, no reemplazan backups/restauracion real.

## Hitos y avance

PX1 pendiente (upgrade 069-074 real y rollback). PX5.1 pendiente (infra/XFF real). PX5.2 parcial reforzado (antifraude receipts, falta Flutter/captcha/proof-IP/E2E). PX5.3 pendiente (Ed25519 independiente). PX5.4 pendiente (RPC real). PX5.5 diferido (integrales user). PX6.1 pendiente (finality/reorg EVM real). Transversal multiproceso focal PASS, no carga real. **Ningun hito general al 100%. Global 82%/18% sin cambio. X.5/funcional granular sin ponderacion verificable.**

## Entrega y recuperacion

ZIP `scavium-netgen-phaseX.impl26.iter5995-6011.zip`: diferencial desde 5994 con auditoria append-only, 3 docs de corte 6011, diff, manifest SHA256 de contenidos y validaciones. No borrados ni renombrados. Comprobar `unzip -t`, verificar SHA256 externo y superponer desde directorio padre a `scavium-netgen`; backup previo al ejecutar schema 074 en DB real. El ZIP no aplica 074 por si mismo: el binario migrara al abrir la BD.

**Decision: APLICAR** para consolidar tres cierres de seguridad locales sobre base 5994; al confirmar la aplicacion, base pasa a 6011 y siguiente iteracion 6012. Si no aplica, proximo ZIP debe acumular desde 5994. No pedir integrales prematuras.

**Comprobacion de reconstruccion:** base 5994 con 5827 archivos + 16 cambios del ZIP 5995-6011 reconstruye 5839 archivos exactamente iguales por SHA256 al arbol de trabajo. Auditoria original byte-identica como prefijo, 15 hashes verificables en manifiesto (se excluye el propio manifiesto), CRC PASS y pruebas SQLite focales posteriores a la superposicion PASS. El ZIP definitivo se reempaqueta despues de agregar solo esta evidencia, y se verifica nuevamente.

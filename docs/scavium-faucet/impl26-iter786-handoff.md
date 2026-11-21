# SCAVIUM Faucet — Corte operativo impl26 / iter786

## Punto exacto

- Base completa del usuario: `scavium-netgen-phaseX.impl26.iter785.zip`, SHA256 `1c0fb4cc667a0bccdfec34ed5979c17cc177678d63b445176919d365a065641a`.
- Incremental **785 aplicado**. El usuario aportó salidas completas con **PASS** de `go test -count=1 ./... -timeout 300s` y `go test -race -count=1 ./... -timeout 300s`. SQLite normal 126.223s; race 245.519s. No se detectaron fallos en esos logs.
- **Incremental 786: documentación exclusivamente** (maestro, historia, handoff y auditoría). No altera código, tests, migraciones ni configuración.
- **Próximo incremental 787**, después de recibir ZIP completo con 786 aplicado. Implementación sigue **26**.
- Entorno local de generación: Go 1.23.2, incompatible con `go.mod` 1.24; no se ejecutó Go aquí. No inferir E2E a partir de suite verde.

## Trabajo recomendado para el siguiente chat

1. Abrir ZIP completo del usuario y contrastar estado de `worker.go`, `chain` sender/watcher, `reconciliation_batch_fenced_iter321.go`, `reconciliation_batch_renewing_iter348.go`, `reconciliation_fence_iter255.go`, `signed_reconciliation_resolution_iter83.go`, `exclusive_payout_reservation_iter95.go`, migraciones y tests.
2. Auditar integralmente camino de pago EVM y recuperación de `sending`: hashes, signed bytes, chain ID, nonce, recibos, canonicalidad/finality, reorg, expiración de leases, restart, RPC ambiguo, SQLite `SQLITE_BUSY` y varios procesos. No asumir que 785 elimina la contención productiva; solo estabilizó un fixture.
3. Identificar **un bloque funcional amplio**, implementarlo mediante múltiples iteraciones internas acumulativas, con tests adversariales reales y auditoría; no entregar un único microparche si hay más trabajo coherente posible.
4. Validar `go test -count=1 ./... -timeout 300s` y `go test -race -count=1 ./... -timeout 300s` con Go >=1.24, más EVM E2E/controlado cuando sea viable. Nunca afirmar ejecución que no ocurrió.
5. Entregar ZIP parcial 787 con diferencias de contenido contra **nuevo ZIP completo**, auditoría actualizada, lista de pendientes, porcentajes y recomendación de aplicación. No Git ni despliegue.

## Pendientes y estimaciones

- **X.5 EVM ~97% histórico:** pruebas E2E contra cadena local/RPC, finality/reorg, recuperación restart/varios procesos, signer/nonce, fallos de persistencia, observabilidad y procedimientos operativos de reconciliación manual. Seguridad fail-closed y no doble pago prioritarias.
- **PhaseX ~82% histórico:** revisar X.1–X.7, en especial admin/frontend, catálogo dinámico y paridad de stores, Wallet proof/registro, contratos OpenAPI/API, autoridad on-chain X.7, integración y aceptación general.
- Estos porcentajes son orientativos, no evidencia de aceptación de producción. PhaseX permanece activa y no se cierra con 786.

## Reglas de continuidad

El ZIP completo más reciente es la única fuente de verdad. Mantener impl26. No mezclar proyectos. ZIP incremental únicamente con archivos nuevos/intervenidos. Múltiples rondas internas sustantivas antes de entregar. No debilitar seguridad ni ocultar aserciones. No comandos Git hasta cierre de implementación 26.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.

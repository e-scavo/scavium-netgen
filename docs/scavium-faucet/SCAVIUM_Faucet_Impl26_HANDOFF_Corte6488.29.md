# SCAVIUM Faucet — Impl26 PhaseX — Corte acumulativo 6488.25–6488.29 (2026-12-06)

**ÚLTIMO ESTADO OPERATIVO CONFIRMADO POR EL USUARIO:** 6488.24 aplicado en DEV y desplegado en VPS TESTNET por Phase30. **6488.25 NO confirmado aplicado.** Este artefacto conserva todos los cambios de 6488.25 y agrega cuatro iteraciones reales 6488.26, .27, .28 y .29; se aplica directamente sobre 6488.24, sin requerir aplicar 6488.25 previamente. Ninguna versión >=6488.25 fue desplegada en VPS en este trabajo.

**Evidencia real existente, inalterada:** reclamo `claim_e982cdf56e6c1377e70b66174e33d115`, transacción `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223, recibo 1; GET individual y verificador SQLite+RPC+API pública en TESTNET PASS en 6488.24, 30946 confirmaciones entonces, 2 cuarentenas y 0 unresolved signed. Reinicio real systemd PX5.4 PASS como subhito. No reutilizar esta evidencia para afirmar que el historial público corregido en .27 o el failover real están aceptados en VPS: quedan pendientes.

**Prioridad inviolable:** cierre de hitos funcionales y transversales antes de hardening no bloqueante. Proteger fondos: jamás iniciar claim/transfer real, reinicio systemd o escritura SQLite automáticamente; preservar firma, nonces, fenced transitions, journal, cuarentenas, DDL, watcher de producción y configuración. Ejecutar múltiples ciclos internos de código+revisión+prueba focal+corrección+auditoría; suites integrales y race diferidas por acuerdo. Auditoría histórica append-only, tres documentos de continuidad, manifiesto SHA256, ZIP incremental acumulativo. Progreso histórico 82% completado / 18% pendiente; X.5 no recalculado sin denominador de aceptación.

## Estado técnico que debe heredar el próximo chat

### Cambios productivos nuevos

`cmd/scavium-faucet/internal/frontend/web/static/faucet.js` introduce tokens de generación de polling, instalación de temporizador previa al primer GET, protección de callbacks viejos, in-flight gate y finalización terminal sin temporizadores huérfanos. `cmd/scavium-faucet/internal/store/sqlite/public_claim_payment_6488_24.go` ahora usa el mismo método de validación de evidencia que el nuevo `public_claim_history_6488_27.go` (lectura page+transacciones en UNA SELECT SQLite). `cmd/scavium-faucet/internal/faucet/persistent_service.go` selecciona la capacidad opcional SOLO para lectura pública de historial; la lectura interna y recuperación siguen inalteradas. El handler no fue modificado.

### Nuevos tests/herramientas

`test-public-claim-polling-6488.26.cjs`; `public_claim_history_6488_27_test.go` en SQLite, `public_claim_history_6488_27_test.go` HTTP, gate opcional `--require-public-history` en `scripts/verify-scavium-faucet-confirmed-e2e.py`, wrapper `scripts/accept-impl26-px52-public-history-6488.28.sh`, `watcher_read_cycle_6488_29_test.go`, runner `scripts/check-impl26-px52-px54-6488.29.sh`.

### QA realmente ejecutado

- Runner focal integral DE ESTE BLOQUE PASS: seis pruebas JS incluida nueva; 24 unittest Python por pasada, dos pasadas (48 casos); SQLite, HTTPAPI y chain Go x2.
- Pruebas existentes `PersistentReadServiceAddressHistoryReturnsBoundedPage`, `AddressHistoryReturnsPaginatedClaims`, `AddressHistoryRejectsInvalidAddressAndPagination` x2 PASS.
- `go vet` focal SQLite/Faucet/HTTPAPI/Chain PASS; `go build -o .../scavium-faucet ./cmd/scavium-faucet` PASS; `bash -n` de nuevos scripts PASS.
- Fixture SQL primera ronda falló porque duplicaba `tx_hash` UNIQUE en dos casos; se asignaron hashes diferentes y segunda ronda x2 PASS. Test de watcher primera ronda usaba receipt sin `logs`, validación go-ethereum rechazó el fixture; se corrigió a `Logs: []*types.Log{}` y pruebas focales x2 PASS. Esos errores de prueba quedaron resueltos, sin implicar error de producción.
- Go cache offline en `/mnt/data/work648825/modcache` usado únicamente para pruebas internas. Sin suite Go general, sin race, sin tests VPS ni emisión de fondos.

### Seguridad y operación

No asumir aplicado .25; no asumir nuevo código en VPS. Última base real .24; incremento nuevo .25–.29 dirigido a DEV. El historial público con prueba real pendiente no justifica dar PX5.2 entero cerrado. Evitar exponer secretos RPC en shell history/artefactos; wrapper usa `FAUCET_ACCEPTANCE_RPC_URL`, y HTTP privado solamente con `FAUCET_ACCEPTANCE_TRUSTED_HTTP_RPC=yes`. No modificar las dos quarantines administrativas, no reintentar pagos ni cambiar SQLite manualmente.

### Próximos hitos

Aceptación real historial con la misma transferencia 1 SCAV; PX5.2 matriz wallet/browser con no-pago; PX5.4 failover integrado seguro; PX6.1 segundo RPC independiente y finalidad QBFT; revisar transversales. Global histórico 82%/18% y X.5 no recalculado.

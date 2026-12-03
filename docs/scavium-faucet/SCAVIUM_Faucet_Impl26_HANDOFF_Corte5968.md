# SCAVIUM Faucet - Implementación 26 - HANDOFF corte 5968

**Base confirmada APLICADA: 5956. Corte GENERADO: 5957-5968 (estado pendiente de que el usuario confirme la aplicación). Siguiente iteración: 5969.** No volver a etiquetar 5822 como última aplicada; aparece solo en los documentos históricos de 5956.

## Hechos reproducidos y cambios reales

- El ZIP base tenía un `claim_control_key_iter4245.go` viejo, sin las garantías documentadas en 5945-5956. Se restituyeron, dentro de una transacción: validación de auditoría original única, razón/next_attempt, ausencia de signed attempts y transactions, digest de snapshot `claim_snapshot_sha256` nuevo, y `updated_at` superior al previo. Recibos anteriores a 072 permanecen sin snapshot, pero conservan sus otros controles. Los tests 5919, 5924, 5945, 5947, 5950, 5952, 5953 pasan x2.
- `sending_rpc_inspection_iter235.go`: errores de transporte de RPC ChainID envueltos con `%w`, manteniendo causa original; discrepancias reales de ChainID aún se rechazan. Test 3862 y verificaciones canónicas PASS x3.
- `store.go` y `lifecycle_busy_retry_iter5963.go`: `DisableCampaign` reintenta toda la transacción CAS y `ConsumeInvitationCode` reintenta únicamente la sentencia condicional, exclusivamente ante SQLITE_BUSY con límites y cancelación. Prueba carrera 3649 x8 PASS; helper 5964 x3 PASS.
- Tests corregidos sin debilitar producción: fixture de address válido para capacidad idempotente 43; proxy XFF rightmost 5497; prueba 5792 con lector y escritor SQLite del MISMO Store para permitir preflight 400 sin gastar firma; pruebas 4912/4964/1413 usan revocación extraordinaria firmada o activación keyed sin deshabilitar token verificado; fixture 1042 usa token por defecto `native` y no inventa token `SCAV` ausente. RED de 503 por wiring incompatible conservado como política fail-closed.
- Nuevo test 5962 asegura que `updated_at` malformado rechaza sin publicar recibo/auditoría ni mutar la solicitud, y se recupera tras reparación.

## Validaciones, alcance y limitaciones

Focal amplio en cinco paquetes `-count=2`: **216 PASS (incluidas subpruebas), 0 FAIL**, log `SCAVIUM_Faucet_Impl26_REGRESSION_Corte5968.log`. Vet de 6 paquetes (`-tests=false`), build comandos y gofmt PASS. Los ensayos RED anteriores evidencian fallas que ya no están en el GREEN final; no confundir con fallos actuales. El log de `go test ./...` aportado por el usuario es previo a este corte y no se repitió por acuerdo (SQLite integral y race general diferidos). El grupo 4892, los crash tests 4065/4066/2790, parity 1635, Worker 3850 y revocación 4717 solo se validaron focalmente, **no bajo saturación integral**.

## Integridad del diferencial

No se cambia `go.mod`, `go.sum`, migración 072 ni el modelo de revocación verificada; no hay eliminaciones ni renombramientos. Comparación de bytes contra el ZIP aplicado 5956; el archivo `SCAVIUM_Faucet_Impl26_DIFF_Corte5968.tsv` identifica cada entrada modificada/nueva y `SCAVIUM_Faucet_Impl26_MANIFEST_Corte5968.sha256` permite verificar cada archivo del ZIP (excluido el propio manifiesto para evitar autocircularidad). ZIP sólo con diferencias desde 5956. El prefijo de auditoría original se conservó byte por byte y se añadió sección final 5968. Tres documentos nuevos de continuidad presentes físicamente.

## Pendientes por hito general

- PX1: migraciones 069-072 sobre datos reales, snapshots, aceptación histórica.
- PX5.1: configuración real nginx/proxy/firewall/XFF/roles y hardening de despliegue.
- PX5.2: Flutter Wallet Web/Android, captcha, controles abuso/proof-IP, adaptadores y E2E.
- PX5.3: aprobador Ed25519 independiente, custodia, rotación y operaciones firmadas reales.
- PX5.4: RPC EVM externo operativo y fallas de red reales.
- PX5.5: SQLite integral concluyente, race general y E2E prolongados diferidos por acuerdo.
- PX6.1: finality y reorg en cadena real, no solo mocks.

Global histórico 82%/18% y +0 pp, X.5 sin ponderación fiable; ningún hito general nuevo declarado completo. **Recomendación: APLICAR como corrección de seguridad de 5956 y probar localmente cuando corresponda.**

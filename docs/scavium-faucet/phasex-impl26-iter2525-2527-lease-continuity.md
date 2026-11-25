# Iteraciones 2525–2527: continuidad del lease


## Corte 2527 — corrección funcional de continuidad del lease

- Base aplicada por el usuario: 2404; overlay acumulativo previo: 2524.
- Iter2525: se reprodujo en Go 1.23.2 offline `TestRenewingBatch352SurvivesSlowReceipt` (FAIL, 4.03 s).
- Iter2525: se modificó producción en `reconciliation_batch_fenced_iter321.go` y `reconciliation_batch_renewing_iter348.go`. La ruta renovable registra continuidad de publicaciones de heartbeat, y la ruta fija conserva `pinnedRecoveryToken2228` estricto. El heartbeat rechaza publicaciones tardías y cambios de generación; las pérdidas quedan latched.
- Iter2526: tres tests adversariales añadidos para continuidad, pérdida irreversible y ABA de generación.
- Evidencia: `go test -run 'TestPinnedContinuity2526|TestRenewingBatch352|TestRenewingBatch353|TestRecovery2416|TestRecovery2417|TestRenewingBatch1010|TestRenewingPreflight423' -count=1` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- Intento `go test -race` focalizado: timeout de herramienta durante compilación/ejecución; NO declarar PASS.
- Riesgo restante: completar suites SQLite 5-31, repetir race, revisar garantías de fencing multiproceso y certificación E2E. No se realizaron pruebas reales de blockchain, Wallet o fondos.
- Estado estimado conservador: 82 % implementado / 18 % pendiente; 42 testigos offline ejecutados históricamente; 0/46 certificados E2E.
- Recomendación: no aplicar aún este acumulativo, hasta cierre de suites y validación integral.

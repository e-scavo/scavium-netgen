# PhaseX.5 — evidencia focal y brechas de aceptación (corte 3912)

Fuente normativa: `phasex-extensions-roadmap.md`, sección PhaseX.5; criterios originales `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`.

| Criterio | Testigo focal ejecutado (count=2) | Resultado | Certificación integral |
|---|---|---|---|
| PX5.1 Owner campaign APIs | httpapi/TestAdminCampaignEndpointsRequireAuth | PASS | NO |
| PX5.2 Owner proof via challenge | faucet/TestPersistentOwnerWalletProofConsumesOnceIter51 | PASS | NO |
| PX5.3 Ownership enforcement | admin/TestInMemoryOwnerCampaignRequiresOwnedToken | PASS | NO |
| PX5.4 Durable audit | admin/TestSQLiteReadAdminServiceRollsBackCampaignDisableWhenAuditFails | PASS | NO |
| PX5.5 Transactional semantics | admin/TestSQLiteReadAdminServiceRollsBackCampaignCreateWhenAuditFails | PASS | NO |

Reproducción offline: `bash scripts/verify-impl26-px5-focused-3911.sh` con GOMODCACHE y GOPROXY offline. **Cobertura focal 5/5; certificación integral 0/5**. No equiparar 5/5 pruebas focales con 100% de implementación o aceptación.

## Condiciones concretas de cierre pendientes

1. PX5.1: ciclo completo owner create/update/disable y lectura de métricas desde Wallet real, autenticación y método/estado HTTP.
2. PX5.2: desafío fresco Phase30 para cada operación, consumo único concurrente, expiración y rechazo de replay en persistencia.
3. PX5.3: propiedad/estado del token ante cambio concurrente de titularidad y rechazo de mutaciones ajenas, incluyendo SQLite y fallback.
4. PX5.4: auditoría durable y override de administrador con rollback si falla el registro; prueba de lectura y persistencia tras reinicio.
5. PX5.5: atomicidad de presupuesto, claim, idempotencia, agotamiento, creación/actualización concurrente y paridad SQLite/fallback.
6. Transversales del roadmap X.5: campañas públicas/invite/allowlist, límites antiabuso, errores sin filtración de membresía, límites globales, y E2E Wallet/backend.

El porcentaje individual de X.5 sigue **no medido**: se requiere ponderar criterios y certificar las condiciones completas. Los 46 E2E externos siguen sin certificar. No se ejecutó SQLite integral ni race general.

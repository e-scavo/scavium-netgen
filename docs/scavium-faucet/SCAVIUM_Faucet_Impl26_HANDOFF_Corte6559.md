# SCAVIUM Faucet — Implementación 26 PhaseX HANDOFF 6559 (2026-12-08)

**Base confirmada:** operador aplicó en DEV ZIP completo `scavium-netgen-phaseX.impl26.iter6556-6558.implementado.zip` y obtuvo 54/54 focales, SHA 15/15, `historical_6555_files_unchanged=true`, `historical_audit_prefix=PASS`, exit 0. No volver a la base 6555. **Incremental 6559 aún NO aplicado ni desplegado.** TESTNET puede continuar con binario anterior (6524 según última constancia); no presuponer versión actual sin verificar.

## Integración Wallet/Faucet en TESTNET

Wallet Desktop Phase 10 impl16.x desplegó contrato SCTEST1, recibió SCAV, registró, y luego un administrador aprobó/publicó `sctest1` de 18 decimales (1 por reclamo, presupuesto 10 diario). No repetir prueba de fondos, aprobación o publicación. Dos interfaces independientes: el panel general Faucet de SCAVIUM y el autoservicio de propietario en Wallet. No conceder acceso admin a Wallet.

`GET /api/v1/wallet/campaigns` presenta 503 intermitente `wallet_proof_unavailable` con 200 reales alternados. Journal: `fd93cad2a751a4e199959246fcca1a92` (503) y `9c71c9acbef02ea72201942654a0aa49` (503) el 8/12 23:03–23:04 UTC; respuestas 200 en `4080329e02041d442b586032cc6fcc4d` y `6ead54a0a5ac1601fdadf475177ed624`. Preflight SQLite local de lectura PASS; un 503 del proof no equivale a error del listado de campañas.

## Cambio 6559

Único código productivo intervenido: `cmd/scavium-faucet/internal/store/sqlite/store.go`, consumo de wallet challenge con primer statement `UPDATE ... RETURNING` y chequeos posteriores antes de commit, evitando riesgo WAL `SQLITE_BUSY_SNAPSHOT` por read-to-write. Test focal nuevo `wallet_challenge_atomic_update_iter6559_test.go`; resto documentación, SHA, script, auditoría append-only. Cambio viable y probado sintéticamente, pero no afirmar causa raíz demostrada ni resolución de la VPS sin aceptación. No read logs de challenge/query con firma ni cambios de auth.

## Criterios de producto y continuidad

Faucet DEV 6558 sigue siendo base hasta aplicación de 6559. PX1 primera instalación: legacy N/A, backup/restore genuino aún por aceptar. PX5.4 failover distribuido de segunda VPS Faucet diferido hasta Mainnet; dual RPC existente es distinto. PX6.1 dual RPC real PASS, finalidad criptográfica e independencia administrativa por aceptar. PX5.1 roles PASS/custodia pendiente; PX5.3 hardware/custodios pendientes; PX5.5 integrales/race diferidas. Wallet Flutter en chat paralelo, no esperarla al 100% del Faucet. Porcentaje global histórico **82%/18%** sin recalcular; X.5 sin denominador auditado.

No tocar TESTNET, prod SQLite, fondo, claims ni cuarentenas sin plan, backup y confirmación. Próxima iteración 6560 o subiteración 6559.N si falla DEV. Mantener diferencial acumulativo, SHA, auditoría append-only, PROMPT_MAESTRO/HANDOFF/PROXIMA_TAREA.

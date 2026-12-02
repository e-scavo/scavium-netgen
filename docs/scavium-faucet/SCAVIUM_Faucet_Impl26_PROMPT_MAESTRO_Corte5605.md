# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO Corte5605

**Ultima base realmente aplicada por el usuario: 5580. Ultima iteracion generada: 5605. Proxima iteracion: 5606.** El incremental actual es `scavium-netgen-phaseX.impl26.iter5581-5605.zip`: diferencia acumulativa a partir del contenido literal del ZIP 5580, **incluyendo 5581-5591**, que NO fue aplicado. La base 5456 que aparece en auditorias antiguas es historica y no rige para nuevas entregas.

**NO APLICAR TODAVIA**: se resolvieron bloques internos Wallet/backend pero no se ha cerrado PX5.2 Flutter ni validacion desplegada. Iterar realmente sobre codigo, test RED/GREEN, revision, validaciones focales y consolidacion; no contar meras ediciones documentales. No ejecutar SQLite integral concluyente, race general ni E2E prolongados (acordados al usuario).

## Alcance implementado y verificado

- Preflight elegibilidad: monto frente a remanente (5581-5591), modos persistentes paused/maintenance (5585), resumen global basado en token default, no en cualquier token no elegible; cooldown/nextEligible del mismo activo, presupuesto global informativo correcto (5592-5595). Fallback legacy default vacio a `native` (5603).
- In-memory Status/AddressStatus/CreateClaim respetan modo inactivo; reintentos idempotentes ya comprometidos no se cancelan por una pausa (5596-5597).
- Mapeo de rechazos atomicos del writer: invalid_claim_timestamp no es daily_budget_exceeded; cuota insuficiente sin evidencia preflight nil da rechazo generico seguro; error interno/inesperado no se hace pasar por cuota (5599-5600). HTTP demuestra 403 en vez de 429 (5602).
- Integracion HTTP Wallet con SQLite real y token default en cualquier posicion, presupuestos globales/token distintos (5598); paridad de memoria y SQLite con cooldown independiente (5601).
- Test heredado 5582 corregido al revelar un reloj futuro que SQLite rechazaba; RED previo y GREEN posterior en barrido 5604.
- Ver validaciones reales en `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte5605.log`: **90 ejecuciones principales y 72 subtests PASS**, vet 8 paquetes productivos y build PASS; no suites integrales.

## Reglas, bloqueos y pendientes

Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` estrictamente **append-only** (no prefijos nuevos delante). Incluir los 3 archivos `SCAVIUM_Faucet_Impl26_{PROMPT_MAESTRO,HANDOFF,PROXIMA_TAREA}_CorteN.md` dentro del ZIP, log, manifiesto; CRC, SHA256, comprobacion de delta completo contra 5580; no tocar `go.mod` ni `go.sum` o esquema SQL sin necesidad. Evitar tocar fallback de seguridad, proxy/XFF, revocacion ordinaria de tokens verificados. Go 1.23.2 offline `GOMODCACHE=/mnt/data/impl26-5581-work/deps`, `GOPROXY=off`, `GOSUMDB=off`.

- PX1: snapshots originales y aceptacion.
- PX5.1: topologia real proxy/firewall/XFF y roles desplegada.
- PX5.2: integracion Flutter Wallet completa y aceptacion de extremo a extremo; preflight es indicativo, no reserva de fondos ni garantias contra CAPTCHA/rate limit/campanas.
- PX5.3: custodia, rotacion y aprobacion independiente de Ed25519 reales.
- PX5.4/PX6.1: nodo EVM externo, finality/reorg y aceptacion.
- PX5.5: SQLite integral, race general y E2E historicos locales diferidos.

**Global historico 82%/18%** sin recalculo justificado; X.5 y porcentajes individuales sin ponderacion historica confiable. No inventarlos. No declarar cerrado un hito general por estas regresiones focales. Incidente historico: siete SHA distintos en manifiesto 5580 y log de ese corte restaurado desde archivo externo; no reemplazar codigo a ciegas.

**Nota de manifiestos acumulativos:** `SCAVIUM_Faucet_Impl26_MANIFEST_Corte5591.sha256` se conserva como evidencia historica del ZIP 5591. Sus hashes para archivos despues modificados durante 5592-5605 NO representan los bytes finales de 5605. Para validar el contenido actual de este ZIP usar exclusivamente `SCAVIUM_Faucet_Impl26_MANIFEST_Corte5605.sha256` (y el SHA256 externo del ZIP). No interpretar esas diferencias esperadas entre cortes como perdidas de codigo.

# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6406

**ULTIMA BASE APLICADA CONFIRMADA: 6143.** Ultimo generado 6144-6406, **no confirmado aplicado**. Proximo 6407. Mantener ZIP diferencial acumulativo desde 6143 hasta confirmacion, auditoria append-only, sin modificar migraciones 001-101.

## Implementacion 6399-6406

1. PX5.4: opt-in `SCAVIUM_FAUCET_WORKER_AUDIT_READ_FAILOVER_ENABLED=true` (requiere canonical audit, worker live y secundario) utiliza el fallback anclado para lecturas receipt/header de **auditoria canónica**. No alterna worker recovery preflight, sender ni nonce; **no** autoriza nuevos pagos si primario falla, y no reemite transacciones. Tests config, HTTP 503/fork y app PASS x2.
2. PX5.2: Web conserva temporalmente Idempotency-Key no secreta en sessionStorage de la misma pestana tras POST ambiguo, con identidad address/token/proof-mode y TTL 30 minutos, sobrevive reload; borra al resultado definitivo. No persiste captcha, firma ni desafio; no auto-reenvia. Node RED -> GREEN y regresiones PASS.
3. Validaciones: ocho scripts Node PASS; Go tests focales cinco paquetes `-count=2` PASS, go vet y build PASS. Suite general SQLite/race/E2E prolongados diferidos; EVM y Flutter real no probados. Logs y runbooks incluidos.

## Pendientes e hitos

PX1 SQLite real/rollback; PX5.1 firewall/nginx/roles/TLS reales; PX5.2 Flutter (ausente), captcha/proof-IP y E2E reales; PX5.3 custodia/promocion Ed25519 independientes; PX5.4 transporte, EVM real y preflight de worker durante caidas (no conmutado); PX5.5 integrales/race diferidos; PX6.1 reorg/finality real; transversal multiproceso/linaje. **Ningun hito general 100%. Global historico 82%/18% (+0pp), X.5 no ponderado.**

**NO APLICAR TODAVIA**: continuar acumulando cierres autonomos desde 6143; no pedir al usuario suites integrales ahora. Proxima iteracion **6407**. Releer auditoria y validaciones antes de cambiar interfaces.

# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5930

**Ultima base APLICADA 5822. Ultimo acumulativo generado 5823-5930 NO aplicado. Siguiente iteracion 5931.** Mantener todo el delta respecto de 5822.

## Pendientes sin dependencia externa

1. Revisar otros recibos keyed administrativos y reconciliacion/claims en busca de RED replicable con auditoria, autoridad o estado desactualizado. Priorizar cierre funcional y mantener semantica de idempotencia historica.
2. Explorar proof-IP y adaptadores internos sin modificar confianza del proxy, si hay pruebas focales posibles.
3. Medir rendimiento real del fallback historico IPv6 en blocklists grandes antes de considerar optimizacion sin migraciones destructivas.
4. Reforzar casos simulados de finality/reorg/canonical receipt y rollback cuando se detecten defectos, pero no sustituir aceptacion con RPC externo.

## Bloqueos y pruebas diferidas

PX1 snapshots y migraciones 069/070 en DB real; PX5.1 proxy/firewall/XFF/roles; PX5.2 Flutter Wallet Web/Android, captcha/riesgo/proof-IP/E2E; PX5.3 Ed25519 independiente; PX5.4/PX6.1 RPC EVM externo/finality/reorg. PX5.5 SQLite integral/race general/E2E prolongados SIEMPRE DIFERIDOS al usuario. Mantener auditoria append-only, nombres y corte. No inventar % individuales.

Focal 5927 54 ejecuciones PASS, vet 6 paquetes, build, gofmt PASS. Global historico 82%, restante 18%, X.5 sin ponderacion, NO APLICAR TODAVIA.

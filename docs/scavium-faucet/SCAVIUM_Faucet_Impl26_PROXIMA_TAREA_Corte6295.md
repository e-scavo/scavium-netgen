# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6295

**Ultima base aplicada confirmada 6143; ultimo generado 6144-6295 SIN confirmacion de aplicacion.** Proxima iteracion 6296. Seguir 6144-N desde 6143 salvo confirmacion explicita del usuario. Auditoria append-only, manifest, tres documentos, reconstruccion comparada.

## Pendientes autonomos a priorizar

1. Inspeccion ACK: comprobar consistencia adicional de columnas de `transactions` / `requests` / signed journal y recuperacion ante crash, con contrato historico v0/v1 intacto. Pruebas RED-GREEN sobre corrupciones de forma y linaje realmente reproducidas; evitar exigir cronologia entre distintas tablas sin contrato historico.
2. Preflight de mantenimiento: revisar drift fisico residual de marcadores/indices sin alterar `Open/Migrate` productivo; verificar ausencia de side-effects del CLI y compatibilidad de esquema equivalente.
3. Contencion SQLite multiproceso y cancellation/restart focal, sin suites largas ni race general.
4. Proof-IP/IPv6 historico, adapter, RPC inspector/canonical receipt/reorg/finality con fallos simulados; luego validaciones reales en entorno del usuario cuando corresponda.

## Bloqueos y pruebas diferidas

PX1 SQLite real backup/upgrade/restore/rollback. PX5.1 proxy/firewall/XFF/roles reales. PX5.2 Flutter/captcha/proof-IP/adapters/E2E y backfill controlado en copia. PX5.3 custodios/aprobadores Ed25519, rotacion y hardware. PX5.4/PX6.1 RPC EVM real, reorg/finality/failover. PX5.5 SQLite integral, `go test ./...`, race general, E2E largos DIFERIDOS. Global historico 82%/18%, X.5 sin ponderacion independiente. Ningun hito general cerrado 100%.

Recomendacion de Corte6295 APLICAR diferencial 6144-6295 sobre 6143 con respaldo SQLite, sin ejecutar backfill productivo; suite CLI completa no certificada por timeout, pruebas focales seleccionadas x2 PASS.

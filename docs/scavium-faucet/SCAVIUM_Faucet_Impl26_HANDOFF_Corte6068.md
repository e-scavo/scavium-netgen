# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 6068

**Base aplicada confirmada 5994; ultimo incremental generado 5995-6068; proxima iteracion 6069.** No tratar 6055 ni 6068 como aplicada sin confirmacion del usuario. Mantener ZIP acumulativo desde 5994 en ausencia de esa confirmacion. Auditoria estatica append-only, mantener todos los cortes historicos y tres documentos nuevos por corte.

## Archivos de codigo y migracion 6056-6068

- `cmd/scavium-faucet/migrations/077_owner_campaign_receipt_sealed_delete_guard.sql`: impide DELETE de receipts sellados, cerrando reuse de clave create -> disable (RED 6056).
- `cmd/scavium-faucet/migrations/078_owner_campaign_receipt_sealed_identity_guard.sql`: impide mover owner_address/request_key de receipts sellados (RED 6057).
- `cmd/scavium-faucet/migrations/079_owner_campaign_receipt_sealed_replace_guard.sql`: BEFORE INSERT bloquea INSERT OR REPLACE de claves selladas cuando SQLite no dispara DELETE triggers internos (RED 6059). Cada archivo: migration:single-statement para trigger.
- `cmd/scavium-faucet/internal/store/sqlite/owner_campaign_receipt_immutable_identity_iter6056_test.go`: RED previos y GREEN, legacy sin sello (6061).
- `cmd/scavium-faucet/internal/store/sqlite/owner_campaign_receipt_upgrade_iter6043_test.go` y `owner_campaign_migration_multiprocess_iter6049_test.go`: fixtures de pre-075 y marcadores/triggers nuevos, upgrade multiproceso con 3 procesos y comprobacion SQL real de 077-079.

Ninguna columna nueva ni cambio Go productivo. Los recibos nuevos conservan sellos 075/076 y los historicos siguen sin sellos. No modificar migraciones previas ni retroinventar hash. Limitacion: quien pueda DROP TRIGGER o reescribir todo el esquema/DB queda fuera de la defensa de estos triggers.

## Evidencia y validaciones

Los tres RED se ejecutaron sobre la base 6055 antes de 077-079 (DELETE seguido de reuse de clave devolvio nil, UPDATE owner/key se acepto, REPLACE sustituyo receipt). GREEN focal x2 en upgrades/casos nuevos, regresion cruzada de 33 tests + 86 fuentes x2 PASS, vet SQLite PASS, build faucet PASS, IP/abuse focal x2 PASS, RPC/finality/reorg simulados x2 PASS, indices SQLite sinteticos x2 PASS. No se ejecutan suites SQLite integral, `go test -race` general, `go test ./...` ni E2E prolongados (DIFERIDOS POR ACUERDO).

Para siguiente intervencion: validar SHA del ZIP actual, reconstruir desde base aplicada, leer auditoria, HANDOFF, PROMPT_MAESTRO y PROXIMA_TAREA. Nuevas migraciones 077-079 aditivas. No cambiar numeracion. Priorizar pendientes autonomos sin bloquearse por pruebas externas.

## Estado y aplicacion

PX1 pendiente upgrade real 069-079 con backup/restore; PX5.1 infraestructura XFF/proxy/firewall/roles; PX5.2 Wallet Flutter/captcha/riesgo/proof-IP/E2E; PX5.3 custodia/rotacion Ed25519; PX5.4 RPC EVM real; PX5.5 SQLite integral/race/E2E diferidos; PX6.1 finality/reorg en cadena real; transversal multiproceso sostenido e integridad historica residual. Ningun general cerrado.

Global historico 82%/18% (+0pp), X.5/funcional granular sin ponderacion fiable. **APLICAR** 5995-6068 sobre 5994 con backup SQLite porque contiene migraciones 074-079. No aplicar 6055 por separado. Proximo diferencial 6069-N solo tras confirmacion de aplicacion, si no 5995-N.

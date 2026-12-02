# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5800

**Base APLICADA 5580. Ultima GENERADA 5800 NO aplicada. Proxima 5801. ZIP acumulativo 5581-5800. NO APLICAR TODAVIA.** Continuar usando el contenido del ZIP 5800; el futuro ZIP debe conservar todo 5581-N respecto a 5580.

## Ejecucion 5791-5800

1. 5791 RED: HTTP owner memoria y SQLite consumian proof antes de descartar tokens no poseidos/inexistentes, campanas no existentes y creacion duplicada. Tests nuevos `httpapi/owner_campaign_business_preflight_iter5791_test.go`, reproduccion FAIL real.
2. 5792 GREEN: `admin/owner_business_preflight_iter5791.go` agrega `OwnerCampaignMutationPreflight` opcional en memoria y SQLite, con consultas read-only; `handler.go` lo consulta antes de consumir proof. Primera pasada revelo regresiones historicas que se corrigieron.
3. 5793 seguridad: antes de consultar estado, el backend debe autenticar sin consumir. Se agrego `CheckWalletProof` en Faucet memoria (`service.go`) y persistente (`persistent_service.go`) y se verifica que una firma invalida sigue recibiendo 401 sin revelar IDs. `httpapi/owner_campaign_signed_business_iter5793_test.go` utiliza clave/signature real y SQLite; PASS.
4. 5794 RED/GREEN: nuevo `httpapi/owner_campaign_cas_business_iter5794_test.go` confirmo que un CAS desactualizado consumia el challenge; ahora produce 409 sin consumo y admite el mismo proof con version correcta, incluida una zona UTC+02 equivalente. Keyed CAS no hace preflight de version para no interferir con el ledger de replay.
5. 5795 pruebas de propiedad de `CheckWalletProof`, memoria/persistente, firma invalida, check x3, consumo unico, reuso rechazado y contexto nil; `faucet/wallet_owner_check_iter5795_test.go` PASS.
6. 5796-5798 regresion + correccion: disable de campana con source token deshabilitado sigue permitido al propietario actual (riesgo reductivo). Matriz focal cuatro paquetes x2: HTTP 84 principales/152 subpruebas, admin 60/28, Faucet 28/28, SQLite 162/90; todos PASS. `go vet -tests=false` ocho paquetes PASS, `go build -p 2 ./cmd/scavium-faucet/...` PASS. Sin SQLite integral ni race general.
7. 5799-5800 documentacion y entrega, auditoria append-only, tres documentos de continuidad, validaciones, manifest y sha del ZIP, sin nuevos cambios de codigo.

## Alcance, riesgos y siguientes pasos

Esta entrega reduce consumo inutil de challenges por fallas deterministas owner, sin garantizar atomicidad proof+mutacion en presencia de carreras/fallos posteriores. Siguiente prioridad: resolver atomicidad owner Wallet+campaigns o recuperacion segura de error posterior a proof bajo contrato compatible (sin permitir reuso inseguro), y trabajos independientes de claims/reconciliacion. Mantener diferenciadas las pruebas focales de las suites generales. Para completar PX5.2 faltan Flutter Wallet final, captcha/riesgo/proof-IP/campanas/E2E y aceptacion cliente.

PX1 snapshots/aceptacion; PX5.1 despliegue proxy/firewall/XFF/roles; PX5.3 Ed25519 custodia/rotacion/aprobacion independiente; PX5.4/PX6.1 RPC externo/finality/reorg; PX5.5 SQLite integral/race/E2E historicos DIFERIDOS al usuario. Migracion 069 NOCASE incluida pendiente de upgrade sobre datos reales. Campaign1178 FAIL preexistente 5705 sin tocar revocacion; siete discrepancias de hashes 5580 no reconstruidas. **82% global/18% pendiente delta 0pp, X.5 no ponderado, ningun hito general nuevo cerrado. NO APLICAR TODAVIA.**

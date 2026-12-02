# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5813

**Ultima base APLICADA 5580. Ultima GENERADA 5813 NO aplicada. Proxima 5814. ZIP acumulativo 5581-5813; NO APLICAR TODAVIA.**

Mantener siempre el esquema `scavium-netgen-phaseX.impl26.iter5581-N.zip` como diferencial acumulativo respecto de 5580, incluyendo todas las etapas posteriores, nunca solo 5801-N. Preservar el prefijo historico literal de `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` (append-only), los tres documentos de corte con nombres originales en su ubicacion, log y manifiesto interno, SHA256 externo del ZIP y comprobacion CRC/contenido/hash. No contar documentacion como implementacion de codigo.

## Cortes de codigo 5801-5813

- Se reprodujo RED REAL sobre el codigo original 5800: una inyeccion SQL de fallo de auditoria quemaba el challenge Wallet aunque el POST de campana no confirmara; `wallet challenge invalid` despues de 503.
- Se implemento en SQLite `RunOwnerCampaignWalletMutation`: valida firma Ethereum real, identidad/cronologia y consume challenge en la MISMA transaccion que create/update/disable owner, auditoria y receipts keyed/CAS. Las cuatro rutas internas de owner writers aceptan el `sql.Tx` heredado solo desde un context privado, conservando su transaccion normal en llamadas directas.
- HTTP utiliza la ruta compartida solo cuando `PersistentReadService` y `SQLiteReadAdminService` apuntan a exactamente la misma instancia `*sqlite.Store`; prueba de Store distinto mismo fichero RED 201 indebido, despues GREEN 503 sin consumo. No reclamar atomicidad para memoria/terceros.
- Foco prueba: rollback audit trigger create/update/disable con mismo proof reintentable, single-use 401 tras commit, dos conexiones concurrentes maximo un commit, keyed/unkeyed, CAS, integridad de auditoria y propiedad; anterior test historico 5504 actualizado a la nueva garantia; `api.md` actualizado.
- Barrido final focal 4 paquetes: 158 ejecuciones principales y 102 subpruebas PASS (repeticiones -count=2). `go vet -tests=false` en 8 paquetes PASS; `go build -p 2 ./cmd/scavium-faucet/...` PASS. Go1.23.2 offline deps v2. Primer comando RED en frio tuvo timeout SIN resultado, posteriormente se reprodujo RED en base 5800 exacta.
- No se ejecutaron SQLite integral concluyente, `go test -race` general ni E2E prolongados: DIFERIDOS al usuario, sin bloquear otros pendientes.

**Pendientes:** PX1 snapshots y aceptacion; PX5.1 proxy/firewall/XFF/roles desplegados; PX5.2 Flutter Wallet final, captcha/riesgo/proof-IP/campanas/E2E y paridad de adaptadores no-atomicos; PX5.3 custodia, rotacion y aprobacion independiente Ed25519; PX5.4/PX6.1 EVM externo finality/reorg; PX5.5 suites integrales y E2E historicos del usuario. Aceptacion externa sin ejecutar. Migracion 069 presente y pendiente de validacion real al aplicar; Campaign1178 FAIL preexistente en 5705 (no modificar revocacion ordinaria verificada); siete hashes incongruentes 5580 sin restauracion ficticia. No modificar fallback, politicas proxy o go.mod/go.sum sin necesidad. **Global historico 82%/18% delta 0pp, X.5 sin formula historica. Ningun nuevo hito general cerrado. NO APLICAR TODAVIA.**

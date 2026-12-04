# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO Corte6351

**Base APLICADA confirmada: 6143. Ultimo generado: 6144-6351, NO ASUMIR APLICADO. Proxima iteracion: 6352.** Diferencial acumulativo 6144-N desde 6143, salvo confirmacion expresa de aplicacion. Auditoria append-only y tres documentos de continuidad con nombres exactos; ZIP manifest/SHA256/DIFF y reconstruccion independiente obligatoria.

**Prioridad del usuario:** cerrar capacidades funcionales e hitos pendientes sin quedar atrapados en hardening marginal; pruebas reales de infra/SQLite/RPC se postergan hasta que convenga y NO bloquean otros trabajos autonomos.

**6351**: nuevo CLI Go de verificacion offline para rotacion Ed25519 actual/solapada/promovida, sin claves privadas ni mutaciones. Nuevo preflight Python de nginx/env/systemd/roles/HTTPS/XFF y `--probe-live` opcional (no probado con red real). Dos procedimientos operativos. Go tests focal x2, aprobado previo x2, HTTP/SQLite rotacion x2, Python 8 tests, vet/build PASS. Un error inicial del parser de proxy_pass corregido; un test Go inicial bloqueado por GOPATH sin cache offline, reejecutado PASS. No migraciones 001-101 alteradas. Ver auditoria 6351 y validaciones.

Hitos generales: PX1 backup/upgrade/restore en copia real, PX5.1 red/proxy/roles reales, PX5.2 Flutter/captcha/proof-IP/adapters E2E, PX5.3 custodios independientes y promocion, PX5.4 RPC EVM real, PX5.5 integrales diferidas, PX6.1 finality/reorg real. Transversal contencion/drift/linaje posteriormente. **82% global historico/18% pendiente +0pp, X.5 sin ponderacion, ninguno 100%. NO APLICAR TODAVIA** recomendado; seguir avanzando en hitos independientes.

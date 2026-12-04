# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6295

**ULTIMA BASE APLICADA CONFIRMADA: 6143 completo (6143.1-6143.6).** Ultimo generado: **6144-6295** diferencial acumulativo DESDE 6143; incluye intactos todos los cortes 6152, 6163, 6176, 6188, 6200, 6215, 6225, 6237, 6249, 6260, 6273 y 6286, NINGUNO confirmado aplicado. Proxima iteracion **6296**. Si usuario confirma aplicado 6295, nuevo 6296-N desde 6295; si no, conservar 6144-N desde 6143. Auditoria append-only obligatoria.

## Implementacion efectiva 6287-6295

- 6287 RED seis variantes del lifecycle timestamp de requests (BLOB, RFC3339 malformado, inversion y futuro), aceptadas incorrectamente en `InspectDurableAck2749`.
- 6288 GREEN x2: `verifyAckClaimChronology6288` valida tipo fisico TEXT, RFC3339Nano, orden y tiempo no futuro, dentro del mismo snapshot del inspector; sin imponer orden entre tablas historicas.
- 6289 RED tres timestamps invalidos de schema_migrations, luego GREEN x2: el preflight del mantenedor verifica formato y fecha no futura (no modifica Open/Migrate ni datos).
- 6290 RED dos claves primarias `name TEXT PRIMARY KEY COLLATE NOCASE/RTRIM` aceptadas por el preflight a pesar de equivalencia de nombres distinta.
- 6291 GREEN x2: comprueba PK fisica de una columna `name`, `BINARY ASC`; recupera compatibilidad de DDL historico equivalente.
- 6292 regresion focal ACK/SQLite/CLI PASS x2; 6293 vet y build faucet/CLI PASS (primer intento vet tenia ruta inexistente, corregida).
- 6294 pruebas positivas de offsets validos, PK DESC rechazada y regresiones PASS x2. Suite CLI sin filtro agotó el timeout, no PASS; CLI seleccionada x2 PASS.
- 6295: auditoria, tres documentos de continuidad, diff y manifiesto SHA256, reconstruccion fisica y CRC del ZIP.

**Tres ciclos RED->GREEN y 11 subcasos validos (6+3+2).** Seis archivos Go nuevos, dos productivos existentes modificados, migraciones 001-101 intactas. Ultimo corte aplicado sigue siendo 6143. No certificar producto en produccion por tests sinteticos. Global historico **82% / 18%**, 0pp, X.5 sin ponderacion; cero hitos generales cerrados.

**Hitos pendientes:** PX1 upgrade real 069-101 con backup/restore; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter/captcha/proof-IP/adapters/E2E y mantenimiento IP en copia; PX5.3 custodios Ed25519 y rotacion hardware; PX5.4 RPC EVM real/failover; PX5.5 SQLite integral/race/E2E largos diferidos; PX6.1 reorg/finality real; transversales contencion multiproceso, drift y linaje historico.

**APLICAR** acumulativo 6144-6295 directamente sobre 6143 si se desea validar este bloque localmente, guardar respaldo SQLite consistente. No correr backfill productivo aun, ni suites integrales hasta validacion acordada. Continuar implementando pendientes autonomos aunque los bloqueos externos sigan abiertos.

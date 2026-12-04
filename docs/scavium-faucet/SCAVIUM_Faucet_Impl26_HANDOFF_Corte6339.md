# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6339

**ULTIMA BASE APLICADA CONFIRMADA: 6143** (incluye 6143.1..6143.6). Generados 6144-6329 pero NO confirmado aplicado. Este corte genera **6144-6339 acumulativo respecto de 6143**. Proxima iteracion **6340**. Si no se confirma aplicacion, proximo ZIP 6144-N. Auditoria append-only, tres documentos de continuidad, manifiesto SHA256, DIFF y reconstruccion independiente obligatorios.

## Cambio de prioridad acordado con el usuario

Desde 6330 priorizar **cierres funcionales concretos**, no bucles de endurecimiento marginal. Las defensas criticas y tests focales se mantienen. Una vez cerrados los hitos generales, se retomara el trabajo transversal de hardening restante. No reclamar hitos generales cerrados sin pruebas reales.

## Ejecucion 6330-6339

- 6330 RED por ausencia de CLI de ensayo de upgrade/restore SQLite; 6331 GREEN: migraciones sobre copia con VACUUM INTO, backup/restore independientes, deteccion de entradas incorrectas y cancelacion. PASS.
- 6332 revision de seguridad de entrada y validacion funcional en SQLite historica con fila persistida.
- 6333 RED: el bundle podia ser aceptado sin verificador independiente; 6334 GREEN: `--verify-bundle`, hashes de tres DB, integridad, inventario de migraciones y registros. PASS x2.
- 6335: prueba de migraciones reales **068 -> 101** mediante 68 esquemas embebidos, un claim histórico conservado y Store.Migrate; PASS x2.
- 6336 RED: output path con `?/#/%` confundia ruta SQLite con URI; 6337 GREEN: apertura literal mode=rw y mismo `Store.Migrate`, PASS x2. Prueba de migracion fallida conserva origen y no publica bundle.
- 6338: pruebas focales nuevas x2, SQLite migraciones x2, vet y builds faucet/CLI PASS.
- 6339: guia operativa PX1, auditoria, ZIP, manifests, reconstruccion fisica y SHA256.

Nuevo ejecutable `cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal`. No se modifica migracion 001-101 ni codigo productivo del servicio. El nuevo bloque funcional completo **solo en prueba sintetica** es el ensayo de upgrade/restore con verificacion independiente. No se ha operado la SQLite real del usuario.

## Pendientes

PX1: ejecutar sobre copia real SQLite 069-101, verificar datos legados y rollback/restauracion systemd real. PX5.1: desplegar firewall/proxy/XFF/roles. PX5.2: Flutter Web/Android/captcha/proof-IP/adapters y E2E; backfill IP real solo en ventana. PX5.3: custodios Ed25519 independientes y rotacion. PX5.4: RPC EVM real/transporte/failover. PX5.5: SQLite integral/race/E2E prolongados DIFERIDOS. PX6.1: reorg/finality real. Transversal: contencion, linaje/drift residuales.

**Global historico 82% -> 82% (+0pp), 18% pendiente. PX5/X.5 sin denominador ponderado auditado, ningun hito general 100% cerrado.** El ensayo de upgrade PX1 es funcional sobre fixture, no certificacion de produccion. **NO APLICAR TODAVIA** recomendado; continuar con hitos autonomos desde 6340, salvo necesidad de usar la herramienta sobre una copia real del usuario.

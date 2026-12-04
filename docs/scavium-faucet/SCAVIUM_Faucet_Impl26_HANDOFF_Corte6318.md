# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6318

**ULTIMA BASE APLICADA CONFIRMADA: 6143 (incluye 6143.1..6143.6).** Ultimo generado anteriormente: diferencial **6144-6306**, no confirmado aplicado. Este corte **6144-6318** incluye acumulativamente todo lo generado 6152..6306. **Siguiente iteracion 6319**. Si el usuario confirma aplicado 6318, siguiente paquete 6319-N; si no, continuar 6144-N desde 6143. Nunca renumerar, ni borrar auditoria append-only ni los tres documentos de continuidad.

## Iteraciones realmente realizadas 6307-6318

- **6307 RED / 6308 GREEN:** dos filas de `abuse_signals` con ID 0 o negativo eran invisibles para las paginas de mantenimiento iniciadas en `after-id=0`; preflight las aceptaba incluso con secuencia AUTOINCREMENT legitima. Ahora exige ausencia de ID no positivo. Positivo de secuencia conservada tras DELETE sigue PASS.
- **6309-6311 RED/GREEN:** dos fallos reales de almacenamiento de `requests.address` y `requests.amount_wei` como BLOB aceptados en `InspectDurableAck2749`, incluso con journal firmado. Nuevo helper `verifyAckClaimStorage6311`, en el mismo snapshot. Un caso preliminar `amount_wei=1` se descarto como RED: SQLite lo convierte a TEXT por afinidad. No reportar ese fixture como bug.
- **6312 RED / 6313 GREEN:** APIs publicas directas de preview y normalizacion omitian una fila ID 0 aunque la ruta de CLI hiciera preflight. Comprobacion SQL dentro de cada transaccion para rechazar ID no positivo antes de leer o escribir. Dos resultados RED reproducidos (preview y backfill). La pagina que se revirtio no deja cambios de evidencias.
- **6314 RED / 6315 GREEN:** preview y normalizacion directos aceptaban `afterID>throughID` como trabajo completo. Ambos rechazan ahora rango invertido; rango vacio valido con after==through sigue funcionando.
- **6316:** prueba de integracion CLI para 4 modos (`--verify-only`, `--preview`, `--check-normalized`, `--apply`) ante ID negativo, con prueba de no mutacion y repeticion x2 PASS.
- **6317:** regresiones seleccionadas ACK/recovery SIGKILL, SQLite/mantenimiento y CLI x2 PASS; `go vet` de cuatro paquetes, builds de faucet y CLI PASS.
- **6318:** auditoria, tres documentos de continuidad, manifiesto SHA256, DIFF y reconstruccion independiente desde ZIP completo 6143.

**Cuatro ciclos RED->GREEN reales y 8 subcasos concluyentes:** 2 IDs, 2 BLOB de solicitud, 2 APIs directas, 2 cursores invertidos. No nuevas migraciones; 001..101 sin modificaciones. No prometer validacion SQLite real, RPC real o E2E de infraestructura.

## Estado y pendientes

PX1: upgrade real 069-101, backup/restore/rollback. PX5.1: proxy/firewall/XFF/roles desplegados. PX5.2: backfill IP en copia con ventana exclusiva, Flutter Web/Android/captcha/proof-IP/adapters/E2E. PX5.3: custodios Ed25519 independientes, rotacion/hardware. PX5.4: RPC EVM real, transporte/failover. PX5.5: SQLite integral/race/E2E largos diferidos por acuerdo. PX6.1: reorg/finality real. Transversal: linaje/journal residual, contencion multiproceso sostenida, drift de otros esquemas y datos historicos IP.

**Global historico 82%/18% (0pp); X.5 no cuantificable sin ponderacion; ningun hito general 100% cerrado.** Subbloques sinteticos cerrados: cursores de mantenimiento e integridad fisica de identidad de solicitud durante inspeccion ACK. `--apply` sigue opt-in. Mantener respaldo consistente SQLite; no ejecutar backfill productivo ni suites integrales ahora. **APLICAR** recomendado acumulativo 6144-6318 directo sobre 6143, con backup previo.

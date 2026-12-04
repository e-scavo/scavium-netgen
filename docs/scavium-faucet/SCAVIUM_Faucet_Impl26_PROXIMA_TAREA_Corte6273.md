# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6273

**Ultima base aplicada 6143; ultimo generado 6144-6273, NO confirmado aplicado.** Proxima iteracion **6274**. Si el usuario confirma aplicado 6273, generar 6274-N desde 6273; en otro caso continuar acumulando 6144-N desde 6143. Conservar auditoria append-only, manifiesto SHA256, DIFF y tres documentos de continuidad.

## Pendientes autonomos sin intervencion del usuario

1. Revisar mas linaje ACK, reconciliacion, confirmaciones, expiraciones y posibles derivas historicas sin convertir obligaciones v0 en v1 ni rechazar estados legacy legitimamente persistidos. Probar RED-GREEN.
2. Evaluar otras tablas SQLite criticas (transactions, requests, signed journal y confirmaciones) ante drift fisico, colaciones y triggers de sustitucion, con compatibilidad SQL historica. No hash universal de DDL ni nuevas migraciones sin justificacion.
3. Contencion multiproceso y cancellation/restart focal sinteticos en ventanas de envio/ACK, sin suite general. Revisar el caso de `token_type` vacio v1: el readback conserva compatibilidad historica, y esa fila NO certifica binding economico v1.
4. Mantenimiento IP: limites de snapshot multi-pagina y modificaciones concurrentes de IDs anteriores al high-water. Mantener exclusivo opt-in, no realizar backfill al arrancar. Tests de almacenamiento BLOB de otros campos relevantes.

## Bloqueos externos

PX1: upgrade real 069-101, backup/restore/rollback con copia SQLite real. PX5.1: firewall/proxy/XFF/roles desplegados. PX5.2: backfill en copia, Flutter/captcha/proof-IP/adapters y E2E. PX5.3: Ed25519 custodios independientes/rotacion/hardware. PX5.4 y PX6.1: RPC EVM real, reorg/finality/failover. PX5.5: SQLite integral, race general y E2E prolongados diferidos por acuerdo. Porcentaje global historico 82% y 18% pendiente; X.5 no ponderado, cero hitos generales completos.

Recomendacion APLICAR acumulativo 6144-6273 sobre 6143 con copia SQLite previa. No aplicar mantenimiento en produccion todavia.

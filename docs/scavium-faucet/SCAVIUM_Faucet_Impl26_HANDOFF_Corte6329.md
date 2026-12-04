# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6329

**ULTIMA BASE APLICADA CONFIRMADA: 6143**, incluyendo 6143.1..6143.6. **Ultimo generado 6144-6318 NO confirmado aplicado**. Este corte genera **6144-6329 acumulativo respecto de 6143**, preservando todos los cortes 6152..6318. Proxima iteracion **6330**. No asumir aplicado 6329; si no se confirma, proximo ZIP 6144-N. Auditoria append-only, tres documentos de continuidad, manifiesto SHA256, DIFF y reconstruccion independiente obligatorios.

## Cambios efectivamente implementados 6319-6329

- **6319 RED / 6320 GREEN**: cuatro alteraciones a `sqlite_sequence` (fila borrada, contador cero, nombre ambiguo y secuencia BLOB) escapaban a las APIs directas preview/backfill, y el lector de high-water aceptaba ID negativo. Se reutiliza el mismo verificador de contador sobre la transaccion de cada pagina y un snapshot read-only para high-water. **5 RED reales / GREEN x2**. Se conserva el caso legitimo del contador retenido tras DELETE.
- **6321 RED / 6322 GREEN**: `kind` BLOB, `score` BLOB y `created_at` BLOB en un registro de abuso permitian que el backfill mutara su IP sin advertencia. Ahora preview y writer verifican las clases fisicas de estos campos dentro de la pagina, ademas de `remote_ip`. **3 RED reales / GREEN x2**. No se reinterpretan semanticas historicas de kind/fecha.
- **6323 RED / 6324 GREEN**: `InspectDurableAck2749` certificaba un recibo con `transactions.id=0` o negativo. Se valida la identidad INTEGER positiva de cada fila de transaccion usada en el snapshot de ACK. **2 RED reales / GREEN x2**. No se exige continuidad sin saltos ni igualdad a `sqlite_sequence`.
- **6325**: test sintetico con dos conexiones reales al mismo archivo: tras preflight correcto, una conexion altera secuencia, preview y writer la rechazan sin mutacion; despues de restaurar metadatos, ambos completan. PASS `-count=2`. Esto NO representa carga multiproceso sostenida.
- **6326**: regresion seleccionada ACK/reopen/lineage: 116 entradas `=== RUN` en el log incluyendo `-count=2`; mantenimiento/IP: 108 entradas incluyendo `-count=2`. Ambas PASS.
- **6327**: regresion final focal PASS `-count=2`; `go vet` cuatro paquetes y compilacion de faucet y CLI PASS.
- **6328-6329**: documentacion, auditoria append-only, ZIP, manifiesto, SHA256 y reconstruccion independiente sobre ZIP completo 6143.

**Tres ciclos RED->GREEN reales y 10 subcasos concluyentes.** Codigo modificado: 4 archivos Go productivos preexistentes; nuevos: 1 helper Go y 4 tests Go. Cero migraciones SQL nuevas/cambiadas (001-101 intactas). No borrados ni renombrados previstos.

## Hitos y limites

PX1: upgrade real 069-101, backup/rollback/restore. PX5.1: firewall, proxy, XFF y roles desplegados. PX5.2: validar backfill historico en copia/ventana exclusiva, Flutter Web/Android, captcha, proof-IP, adapters y E2E. PX5.3: custodios Ed25519 independientes, rotacion y hardware. PX5.4: RPC EVM real, transporte y failover. PX5.5: SQLite integral, race general y E2E largos DIFERIDOS. PX6.1: reorg/finality real. Transversal: linaje residual, multiproceso sostenido, otros esquemas y datos historicos.

**Global historico 82% / pendiente 18%, +0pp. X.5 no cuantificable sin ponderacion; ningun hito general 100% cerrado.** `go test ./...`, SQLite integral concluyente, race general y E2E largos no ejecutados por acuerdo. Tampoco se validaron SQLite real del usuario, RPC EVM real, Flutter, infraestructura ni hardware. Guardas sinteticas no certifican autenticidad criptografica de SQLite ante control completo del archivo.

**NO APLICAR TODAVIA** recomendado: continuar acumulando hasta cierre general adicional. El ZIP es verificable y aplicable desde 6143 con backup previo; no ejecutar backfill productivo. En la siguiente conversacion retomar desde 6330, conservando el diferencial 6144-N salvo nueva confirmacion explicita del usuario.

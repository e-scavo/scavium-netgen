# SCAVIUM Faucet — PX5.4 — Captura consistente y revisión de pausados (6539–6541)

**Estado operativo previo confirmado por el operador:** DEV completo 6538.1, correctivo `check-impl26-px61-6538.1.sh` PASS x2; TESTNET binario 6524, roles admin/operator/viewer autenticados. **Este corte no tocó TESTNET.**

## Objetivo del bloque

Facilitar la captura de **evidencia auténtica** para evaluar un futuro failover supervisado, no realizar el failover. Las SQLite históricas de TESTNET contienen dos reclamaciones `paused` y no deben desbloquearse automáticamente. Ninguna prueba local reemplaza la revisión humana, la comprobación RPC/sender ni la ventana operativa autorizada.

- **6539**: `scripts/impl26/capture_px54_online_backup_6539.py` obtiene una copia SQLite consistente mediante API `sqlite3.Connection.backup` desde el origen en modo lectura. Incluye datos del WAL comprometidos. **No usar `cp` sobre una base viva**. CLI solo root, `--plan` sin escritura, `--execute` exige `--confirm CAPTURE_PX54_6539`. La salida se crea en una ruta nueva de directorio privado root-only (0700), modo archivo 0600, `integrity_check`, esquema mínimo, SHA256 y sin sobrescribir. No cambia la SQLite activa. La copia contiene datos privados y debe permanecer en el VPS o bajo custodia protegida.
- **6540**: `scripts/impl26/inventory_px54_paused_6540.py` opera **solo sobre la copia offline** y genera un registro JSON nuevo 0600 con IDs de reclamo `paused` y campos `PENDING_HUMAN_DECISION`. La salida estándar contiene solamente conteos y hash de copia, nunca IDs. Código de salida **2 para REVIEW_REQUIRED**, **0 solo si no hay pausados**, **1 por fallo de herramienta**. Una revisión documental NO altera los estados.
- **6541**: runner `scripts/check-impl26-px54-6539-6541.sh` integra y verifica los dos scripts con preflight anterior 6534/evidencia 6535; contiene pruebas de no sobrescritura, permisos, WAL, integridad, fallo de esquema, enlaces simbólicos, ausencia de mutaciones y estado `paused` no aceptado. Focal PASS x2 en fixtures locales.

## Procedimiento futuro, SOLO tras plan autorizado

Ejecutar **primero el plan**, en TESTNET con el script copiado a un directorio protegido (ejemplo `/root/scavium-px54-tools`, modo 0700):

```bash
sudo python3 /root/scavium-px54-tools/capture_px54_online_backup_6539.py \
  --output /root/scavium-faucet-acceptance/px54-before-UNIQUE.sqlite --plan
```

El directorio padre debe **existir previamente**, ser root:root y modo 0700. `--plan` no realiza snapshot. La captura real necesitará ventana aceptada y autorización explícita:

```bash
sudo python3 /root/scavium-px54-tools/capture_px54_online_backup_6539.py \
  --output /root/scavium-faucet-acceptance/px54-before-UNIQUE.sqlite \
  --execute --confirm CAPTURE_PX54_6539
```

La copia resultante se mantiene en un almacenamiento seguro; **no enviarla por chat ni incluirla en ZIPs del repositorio**. Confirmar SHA256 y revisar los resultados en el VPS. Para el registro de pausados, colocar **ambos** scripts `inventory_px54_paused_6540.py` y `compare_px54_failover_copies_6532.py` en el mismo directorio protegido:

```bash
sudo python3 /root/scavium-px54-tools/inventory_px54_paused_6540.py \
  --database /root/scavium-faucet-acceptance/px54-before-UNIQUE.sqlite \
  --output /root/scavium-faucet-acceptance/px54-paused-review-UNIQUE.json
```

Salida 2 significa correctamente **REVIEW_REQUIRED** si hay pausados; el registro privado debe ser revisado por responsables operativos y cruzado con el estado de cadena, journals y sender. **No editar SQLite ni ejecutar failover únicamente porque se genere este registro**. La aceptación 6535 pre/post y toda la evidencia operativa siguen pendientes hasta una ventana supervisada.

## Límites / seguridad

- Capturar una copia puede implicar I/O sobre el VPS y debe programarse cuando corresponda; no se ejecutó aquí.
- El archivo privado puede incluir firmas, trazas y direcciones. No subirlo al proyecto ni imprimir su contenido.
- Aunque el preflight sea PASS, todavía falta revisar sender/logs, RPC/cadena, copia después del failover, backup y rollback.
- El historial del corte 6538.1 y los porcentajes no cambian por implementar estas herramientas: **82% global histórico / 18% pendiente**; X.5 no recalculado.

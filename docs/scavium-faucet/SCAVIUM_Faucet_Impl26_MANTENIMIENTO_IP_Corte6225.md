# SCAVIUM Faucet — Mantenimiento IP histórico — Corte6225

La herramienta `abuse-ip-normalize` es **opt-in** y nunca se invoca desde el arranque normal. No ejecutar en SQLite productiva sin respaldo consistente y ventana exclusiva. Ejemplos ilustrativos, NO ejecutados sobre DB del usuario:

```bash
abuse-ip-normalize --database /ruta/faucet.db --verify-only
abuse-ip-normalize --database /ruta/faucet.db --preview --page-size 256 --max-pages 20
```

La vista previa imprime `through-id`, `next-id`, `would-update` y `complete`. En una ventana **exclusiva**, registrar sus valores; después de verificar en una copia y conservar un respaldo, puede aplicarse el mismo high-water, sin incluir automáticamente altas posteriores al preview:

```bash
abuse-ip-normalize --database /ruta/faucet.db --apply --backup-confirmed --through-id VALOR_DEL_PREVIEW --page-size 256 --max-pages 1 --after-id 0
```

El valor `VALOR_DEL_PREVIEW` se reemplaza por el número **real de esa misma base/copia**; no copiar ningún valor de esta guía. La escritura muestra por página `scanned`, `updated`, `next-id`, `complete`, `through-id` y una línea agregada `apply-total-scanned`. Si `complete=false`, aún faltan páginas: conservar `next-id` **solo después de un éxito**, reanudar con `--after-id` y **el mismo `--through-id`**, y repetir hasta `complete=true`. Los lotes son transaccionales e idempotentes. Se conserva modo sin límite cuando no se especifica `--through-id`, pero para corresponder con el preview se recomienda la cota explícita. El CLI rechaza cualquier apply sin `--backup-confirmed` y `--apply`.

**Límite importante:** high-water acota IDs mayores, pero NO garantiza snapshot de UPDATE/DELETE o inserciones manuales con IDs anteriores. Proteger la base con ventana exclusiva y backup. `AUTOINCREMENT` e índices de abuso se verifican físicamente (incluye BINARY/ASC). El preflight es seleccionado, no integridad global ni evidencia criptográfica; no se ha ejecutado sobre DB real.

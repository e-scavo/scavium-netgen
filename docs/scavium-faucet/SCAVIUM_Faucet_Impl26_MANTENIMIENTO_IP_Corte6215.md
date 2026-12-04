# SCAVIUM Faucet Implementación 26 — Mantenimiento IP histórico — Corte6215

La herramienta `abuse-ip-normalize` es opt-in y **nunca** se ejecuta en arranque normal. No ejecutar sobre DB operativa sin backup SQLite consistente y ventana exclusiva. Ejemplos no ejecutados sobre DB del usuario:

```bash
abuse-ip-normalize --database /ruta/faucet.db --verify-only
abuse-ip-normalize --database /ruta/faucet.db --preview --page-size 256 --max-pages 20
```

La verificación es solo lectura y **seleccionada**: marcadores, barreras críticas de migraciones, 10 columnas requeridas de `abuse_signals` y 6 índices originales de la migración 003 (incluye llave, unicidad y parcialidad). No certifica integridad completa ni autenticidad frente a un atacante con control total de SQLite. Un marcador histórico no sustituye la estructura física.

El preview comunica `next-id`, `complete` y **`through-id`**; ese high-water se fija al inicio de cada ejecución para no contar filas nuevas agregadas mientras pagina. Para reanudar otro proceso con el mismo límite, reutilizar los valores del reporte anterior:

```bash
abuse-ip-normalize --database /ruta/faucet.db --preview --after-id 256 --through-id 4096 --page-size 256 --max-pages 20
```

Los números son ilustrativos, **no usar** esos cursores literalmente. Un `through-id` no es una fotografía completa: cambios y borrados de IDs anteriores pueden alterar conteos. Reanudar solo con la misma copia o bajo ventana exclusiva. `complete=true` al llegar exactamente al high-water no necesita una página extra. Valores inválidos/no IP permanecen sin cambios y requieren revisión forense separada. No se publican IP individuales.

Solo tras backup, validación en copia y ventana exclusiva:

```bash
abuse-ip-normalize --database /ruta/faucet.db --apply --backup-confirmed --page-size 256 --max-pages 1 --after-id 0
```

El comando de escritura es paginado y transaccional; guardar `next-id` **solo** tras éxito, reanudar hasta `complete=true`; no cambia filas fuera del alcance. `--through-id` se rechaza en modo escritura y verificación. Si hay error o interrupción, conservar último cursor confirmado y revisar antes de repetir. No se ha ejecutado sobre la DB real del usuario.

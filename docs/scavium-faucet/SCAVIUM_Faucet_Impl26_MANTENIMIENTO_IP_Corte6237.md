# SCAVIUM Faucet — Mantenimiento IP histórico — Corte6237

La herramienta `abuse-ip-normalize` es opt-in; solo una ejecución explícita `--apply --backup-confirmed` modifica datos. Primero operar en **copia consistente** bajo **ventana exclusiva** y respaldar DB, WAL y SHM de forma coherente. No ejecutar sobre SQLite real productiva aún.

Ejemplo de uso futuro, **NO ejecutado sobre DB del usuario**:

```bash
abuse-ip-normalize --database /ruta/consistente.db --verify-only
abuse-ip-normalize --database /ruta/consistente.db --preview --page-size 256 --max-pages 100
# Registrar el through-id de la vista previa y continuar con --after-id si complete=false
abuse-ip-normalize --database /ruta/consistente.db --apply --backup-confirmed --through-id VALOR_REAL --page-size 256 --max-pages 100
# Luego, desde after-id 0, comprobar el MISMO rango con el MISMO high-water:
abuse-ip-normalize --database /ruta/consistente.db --check-normalized --through-id VALOR_REAL --page-size 256 --max-pages 100
```

`--check-normalized` es lectura solamente; informa `remaining-aliases`, `invalid`, `range-after-id`, `complete` y `alias-free`. Devuelve error si encuentra alias que aún puede normalizar o si se alcanza `max-pages` sin completar el intervalo, para no informar aprobación del conjunto incompleto. Si utiliza `--after-id`, el resultado solo corresponde a ese **subrango**, NO acredita filas anteriores. IP inválidas se cuentan y no se modifican. Para rangos mayores que una ejecución, verificar cada subrango explícitamente con cursores conservados y sin escritores concurrentes.

El backfill ahora aborta/rollback si los cambios totales del Tx exceden los UPDATE previstos (por ejemplo, trigger de terceros que modifique otra evidencia). Este mecanismo y el high-water por ID NO son snapshot absoluto de UPDATE/DELETE concurrentes; requieren ventana exclusiva. El preflight SQLite valida solamente guardas seleccionadas, no reemplaza `integrity_check`, backup ni una auditoría de datos real.

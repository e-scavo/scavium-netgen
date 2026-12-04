# SCAVIUM Faucet Impl26 — Operación de normalización de IP heredadas — Corte6200

**La herramienta `abuse-ip-normalize` es opt-in y no se ejecuta al arrancar.** No ejecutar directamente sobre la DB operativa sin backup consistente y ventana exclusiva coordinada. Esta guía describe comandos; NO acredita operaciones ejecutadas sobre una base real.

## 1. Verificación de esquema (no realiza migraciones)

```bash
abuse-ip-normalize --database /ruta/faucet.db --verify-only
```

Verifica marcadores de las migraciones embebidas, guardas históricas seleccionadas y tabla/columnas críticas de `abuse_signals`. No es comprobación de integridad integral de datos ni de todos los objetos SQL. Rechaza BD incompleta sin repararla. Acepta interrupción SIGINT/SIGTERM.

## 2. Vista previa de filas heredadas (solo lectura)

```bash
abuse-ip-normalize --database /ruta/faucet.db --preview --page-size 256 --max-pages 20 --after-id 0
```

Emite página y resumen con `scanned`, `would-update` (IP válida cuya representación cambiaría), `canonical` (ya normalizada), `invalid` (no-IP/blanco, no cambia), `next-id` y `complete`. NO imprime direcciones IP individuales. Si `complete=false`, faltan páginas: conservar `next-id` y repetir con `--after-id` del último resultado. La lectura no genera una fotografía única entre páginas si existen escritores concurrentes; usar ventana de mantenimiento para comparar conteos. `--preview` NO acepta `--apply`, `--backup-confirmed` ni `--verify-only`.

## 3. Aplicación explícita, después de backup y ventana exclusiva

```bash
abuse-ip-normalize --database /ruta/faucet.db --apply --backup-confirmed --page-size 256 --max-pages 1 --after-id 0
```

Repetir con el `next-id` confirmado de la última página hasta `complete=true`, sin saltar páginas. Cada página es atómica; el cursor es válido solo tras commit exitoso. Ante cualquier fallo interrumpir, revisar logs y DB y usar el último cursor confirmado. No confundir el indicador `complete=false` por alcanzar `max-pages` con la finalización del backfill. Conservar backup y evidencia de preview antes/después, sin publicar IP identificables. El CLI exige archivo SQLite regular existente, usa `mode=rw` (no crea otro al desaparecer) y no invoca migraciones automáticas. Los `invalid` permanecen intactos para revisión forense independiente.

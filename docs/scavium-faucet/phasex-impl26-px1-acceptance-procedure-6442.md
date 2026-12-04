# SCAVIUM Faucet Impl26 — PX1 — Cierre operativo pendiente sin migrar la base productiva

## Estado del código comprobado en este corte

`maintenance/sqlite-upgrade-rehearsal` ya genera un snapshot consistente con `VACUUM INTO`, usa `Store.Migrate` sólo en una copia, valida marcadores hasta 101, integridad, inventario de registros y SHA256 de respaldo/restauración, y ofrece `--verify-bundle`. La regresión focal del cruce 068→101 y las pruebas del bundle se ejecutaron de nuevo durante el corte 6442: PASS. No fue necesario modificar migraciones SQL ni el migrador para este subcontrato.

## Procedimiento controlado para el usuario

1. **Fuera de producción** obtener una **copia consistente** de la SQLite legada (nunca copiar simplemente un `.db` abierto si usa WAL); conservar el respaldo de origen y su inventario en una ubicación protegida, con la procedencia verificada por el operador.
2. Ejecutar el ensayo sobre esa copia, no sobre la base operativa:

```sh
go build -o ./scavium-upgrade-rehearsal ./cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal
./scavium-upgrade-rehearsal --database /ruta/copia-legada.sqlite \
  --output-dir /ruta/nueva/rehearsal-unico-001
./scavium-upgrade-rehearsal --verify-bundle /ruta/nueva/rehearsal-unico-001
```

3. Inspeccionar reporte, conteos y **datos críticos registro por registro**, no sólo conteos; confirmar las migraciones efectivamente aplicadas y las funciones de negocio sobre la copia migrada.
4. En ventana autorizada, detener escritores/sender/worker, realizar backup consistente independiente, establecer criterio de restauración y aplicar el upgrade solamente siguiendo procedimiento supervisado. Ensayar rollback con stop, restauración de backup, permisos correctos, restart y smoke; no sustituir este control por copiar `restore-verified.sqlite` al servidor en caliente.
5. Registrar resultado, tiempos de parada, firma del responsable y plan de abortar/revertir. Sólo con esa evidencia declarar PX1 cerrado.

**Bloqueo externo actual:** falta una copia representativa de la base legada del usuario y ventana controlada del host real; `go test ./...`, SQLite integral y race general siguen diferidos. La prueba focal sintética no certifica el estado productivo.

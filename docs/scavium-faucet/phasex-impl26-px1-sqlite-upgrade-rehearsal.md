# SCAVIUM Faucet - PX1 - Ensayo de upgrade SQLite 069-101 (corte 6339)

## Objetivo y alcance

Un ejecutable nuevo, `cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal`, practica el upgrade **fuera de producción** usando el migrador real `Store.Migrate` y una copia transaccional `VACUUM INTO` del archivo de entrada. Nunca invoca migraciones contra la SQLite de entrada. La salida contiene tres SQLite independientes y un reporte de verificación, creado solo si todos los pasos terminaron correctamente.

Prueba focal demostrada con migraciones embebidas originales 001-068, una solicitud histórica persistida y ejecución 069-101: `TestUpgradeRehearsalBoundary068To1016335` PASS x2. Se probó también una base histórica con solicitud preservada desde migración 001 y respaldo WAL consistente. **No se ha probado aún la base real del usuario**, ni el despliegue bajo systemd.

## Uso en un directorio con permisos restringidos

Desde la raíz del repositorio:

```bash
go build -o ./scavium-upgrade-rehearsal ./cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal
./scavium-upgrade-rehearsal --database /ruta/copia-o-base-existente.sqlite --output-dir /ruta/nueva/rehearsal-01
./scavium-upgrade-rehearsal --verify-bundle /ruta/nueva/rehearsal-01
```

La primera invocación requiere que el directorio final **no exista**. Rechaza una SQLite inexistente/vacía o un enlace simbólico directo, marcadores de migración desconocidos, errores de integridad, fallas del migrador y pérdida de conteos en tablas críticas. El archivo de entrada se abre en modo lectura. La herramienta crea:

- `pre-upgrade.sqlite`: respaldo consistente previo a upgrade, incluyendo escrituras confirmadas en WAL;
- `upgraded.sqlite`: copia migrada con las migraciones embebidas disponibles;
- `restore-verified.sqlite`: copia independiente del respaldo, reabierta y cotejada;
- `report.json`: inventario de marcadores y registros, SHA256 de cada copia y estado final.

El segundo comando verifica sin escribir el informe, las copias ni el archivo de entrada: SHA256, `PRAGMA integrity_check`, marcadores de migración y conteos de filas conservados. Una copia alterada hace fallar la verificación. La herramienta elimina su directorio nuevo de salida si el ensayo no termina correctamente. No elimina carpetas preexistentes.

## Procedimiento pendiente en el entorno del usuario

1. Obtener y conservar un respaldo SQLite consistente, incluyendo el estado WAL, y detener escritores si se programa una restauración operativa.
2. Ejecutar el ensayo sobre una copia representativa de producción con el nuevo binario, revisar `report.json` y repetir `--verify-bundle` después de trasladar las evidencias.
3. Verificar los contratos funcionales y los datos críticos de esa base; los conteos de filas no prueban equivalencia semántica fila a fila.
4. Ensayar por separado el procedimiento operativo real de parada, restauración del backup, permisos, activación systemd y smoke. Esta herramienta **no** ejecuta restauraciones destructivas ni automatiza rollback productivo.
5. Registrar la evidencia y, solo entonces, decidir si el requisito operativo restante de PX1 puede cerrarse.

## Límites explícitos

El SHA256 de un bundle prueba la coherencia de los archivos con su reporte local, **no** da autenticidad frente a un atacante capaz de reescribir los archivos y el reporte. Las pruebas sobre SQLite sintética no sustituyen upgrade real, rollback real, carga multiproceso, SQLite integral ni race general (estos últimos diferidos por acuerdo). No afirmar PX1 cerrado sin pruebas del usuario.

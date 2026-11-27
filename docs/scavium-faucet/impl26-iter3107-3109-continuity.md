# SCAVIUM Faucet — Implementación 26 — continuidad 3107–3109

## Base y contrato

Base aplicada: 3020. Este trabajo se suma al incremental acumulativo 3021–3106; no debe aplicarse aisladamente. No solicitar aplicación todavía. Las pruebas integrales SQLite normal/race quedan delegadas al entorno del usuario cuando se indique expresamente aplicar.

## Iteración 3107 — revocación ante cambio concurrente de fuente

En `scripts/verify-impl26-sqlite-batches-iter2015.sh` se compara el SHA-256 agregado de todos los archivos Go de `cmd/scavium-faucet/internal` antes y después de cada ejecución exitosa. Si cambia, se rechaza el PASS y se mantiene el lote sin certificado. Esto evita asociar un resultado a una versión de código distinta de la que se estaba verificando.

Prueba real: `BATCH_SIZE=1 START_INDEX=1 END_INDEX=1 TEST_TIMEOUT=60s BATCH_LOG_DIR=/mnt/data/impl26-work/check3107 BATCH_RESUME=1 bash scripts/verify-impl26-sqlite-batches-iter2015.sh`: PASS 1/1 con Go 1.23.2 offline. No representa aprobación integral.

## Iteración 3108 — regresión adversarial

Nuevo `scripts/verify-impl26-iter3108-sqlite-source-drift-test.sh`. Construye un repositorio temporal y un ejecutable Go simulado para introducir una mutación durante la prueba, verificar rechazo sin marcador, volver a ejecutar exitosamente y comprobar la reanudación con marcador íntegro. Resultado real: PASS. No modifica el árbol de producción.

## Iteración 3109 — documentación y consolidación

Actualización de auditoría, continuidad y handoff. Empaquetado acumulativo desde 3020, con comprobación de contenido y CRC.

## Estado pendiente

PX6.1 aceptación integral normal/race; PX1.3 snapshots históricos originales; PX1.1/PX1.2 evidencia semántica; EVM finality/reorg real; contratos E2E 0/46 formalmente certificados; SQLite integral normal/race por ejecutar en entorno del usuario. Global histórico: 82% implementado / 18% pendiente, sin recalibración. X.5 sin porcentaje independiente justificable.

## Próxima tarea 3110

Priorizar contratos funcionales de PX6.1 y reconciliación multiproceso. Mantener tests focalizados y auditoría estática; no consumir la sesión intentando completar las 1653 pruebas SQLite integrales.

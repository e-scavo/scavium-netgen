# PROMPT MAESTRO - SCAVIUM Faucet Implementacion 26 / PhaseX - corte 6518

## Base y disciplina

- Ultima base aplicada y verificada por el operador en DEV: **6515.1** (correccion del fixture PX1; runners anteriores PASS x2). Delta **6516-6518** generado sobre ella, aun pendiente de aplicar. TESTNET: ultimo binario confirmado **6488.24**.
- Mantener numeracion principal ascendente 6519+, subiteracion .1 solo para correctivos del corte que falle. Los ZIP son diferenciales ACUMULATIVOS desde la ultima base aplicada confirmada. Si el operador acumula varios sin aplicar, incorporar todos en el siguiente ZIP.
- Protocolo: ciclos reales de analisis, implementacion, revision, pruebas focales, correccion, consolidacion; auditoria estatica append-only, SHA256, integridad, tres archivos de continuidad y porcentaje global / PX X.5 si auditable. Mantener integrales y race diferidas, pero no impedir implementar pendientes independientes.
- Prioridad superior: cierre funcional de hitos generales y transversales con evidencia REAL, no iterar indefinidamente sobre endurecimientos no bloqueantes o herramientas de smoke adicionales. Prohibido inferir cierre general de pruebas simuladas. Sin nuevos fondos si la aceptacion se logra read-only.

## Corte 6516-6518

- 6516: navegador PX5.2 ignora errores rechazados/deserializacion de generaciones antiguas del catalogo; falla cerrado en error actual y preserva el activo seleccionado al refrescar correctamente.
- 6517: navegador PX5.2 no interpreta HTTP 2xx con estado ausente/ajeno al ciclo de reclamaciones como aceptacion comprobada; mantiene clave para reconciliacion explicita. Sin reenvio automatico.
- 6518: Phase30 comprueba SHA256 del JS publico contra el archivo DEV embebido en binario, habilitado por defecto; discrepancia o recurso inaccesible produce rollback. Puede omitirse con `SMOKE_WEB_ASSET_CHECK=no` expresamente, pero el cierre PX5.2 queda pendiente. Validado con script remoto simulado y test Go de embedding.

## QA y estado general

- `scripts/check-impl26-functional-6516-6518.sh`: PASS ×2, con 8 tests Node, 37 Python migrador/gate, 14 PX1/PX5.1 y Go asset en cada ronda.
- `scripts/check-impl26-functional-6505-6509.sh`: PASS ×2.
- Build `scavium-faucet` focal PASS; Go vet frontend PASS; sintaxis JS/Bash PASS.
- Sin suite integral/race, sin cambios TESTNET, RPC real, SQLite productiva o pago.
- General: PX1 copia historica; PX5.1 red externa/roles/XFF; PX5.2 deploy real y navegador Wallet/CAPTCHA/historial/elegibilidad; PX5.3 custodios/hardware; PX5.4 failover real; PX5.5 integrales/race diferidas; PX6.1 RPC independiente y finalidad QBFT. Cierre general nuevo 0; progreso historico **82% / 18%**, PX X.5 sin ponderacion auditada.

## Siguiente decision

Recomendar **aplicar corte 6518 en DEV** y preparar un despliegue controlado Phase30 con backup, SHA binario + JS publico, smoke admin y pago historico de solo lectura. El operador debe aprobar la ejecucion y realizar las pruebas externas. Consultar documento `SCAVIUM_Faucet_Impl26_ACEPTACION_OPERATIVA_Corte6518.md` para los parametros y limites. No asumir que DEV o TESTNET se actualizaron automaticamente.

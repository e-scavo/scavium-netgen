# PhaseX impl26 — iter1461–1463: atestación individual offline X.7

Esta etapa no declara certificados los 46 contratos. Se ejecutan pruebas Go
identificadas explícitamente para siete contratos X.7; el verificador rechaza
`skip`, `fail`, duplicados, ausencia de `run`/`pass` y paquetes sin `pass`.

La salida `phasex-x7-offline-evidence.json` contiene los identificadores,
pruebas, paquete y SHA-256 del flujo JSON; el archivo `.jsonl` adjunto permite
verificar esa huella. `OFFLINE_TEST_PASS_LIVE_PENDING` significa únicamente
que las pruebas unitarias seleccionadas aprobaron; no acredita validación RPC
real, frontend, despliegue, ni revisión manual. `certified` permanece cero.

Ejecución: `python3 scripts/verify-impl26-iter1462-contract-evidence-test.py`
y `python3 scripts/verify-impl26-iter1461-contract-evidence.py --output /tmp/phasex-x7-offline-evidence.json`.
El procedimiento integral `verify-impl26-iter1396-full-acceptance.sh` incluye
ambos pasos antes de las suites generales. No modificar la matriz histórica
para promover pruebas unitarias a certificaciones completas.

Pendientes: atestación individual de los otros 39 requisitos, evaluación de
alcance real de los siete testigos offline, RPC autorizado en testnet,
reorg/finality y escenarios de integración completos con trazabilidad.

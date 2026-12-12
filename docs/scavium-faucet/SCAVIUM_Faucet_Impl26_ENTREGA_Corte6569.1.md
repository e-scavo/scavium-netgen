# SCAVIUM Faucet — entrega correctiva 6569.1

Base: `scavium-netgen-phaseX.impl26.iter6569.implementado.zip`.
SHA256: `dd146e109fcb8c2c7ddd326640601e143467f925352dabf91d93e04bafc14773`.

## Diagnostico
Los dos logs DEV muestran un limite acumulativo de 180s por paquete. La primera corrida vence durante migraciones SQLite (fsync) de `TestIter6566SQLiteReconcileERC20SCVAndGlobalConflicts`; este test termina PASS en la segunda. La segunda vence durante un commit de fixture de `TestIter6568HistoricalAccountingRefusesUnsafeEvidence`. Ademas, `TestIter6566SQLiteReconcileConcurrentCreditSnapshot` falla por `context deadline exceeded`: su contexto de 15s se creaba antes del fixture y challenge y se reutilizaba para la lectura final. No hay prueba de un deadlock productivo; no se reprodujo la latencia exacta del disco DEV.

## Cambios
- Runner nuevo con inventario de 63 pruebas originales (32 SQLite, 27 HTTP, 4 admin) mas las 4 pruebas del fixture durable. Compila cada paquete una vez, usa el motor de eventos y watchdog de 6568.1 intacto, prueba principal exacta y subtests en proceso independiente por pasada. Preserva directorio de trabajo, sin cache de resultados ni SKIP permitido. 180s por prueba y compilacion separada con 600s por defecto. Se agregan 8 pruebas de rate-limit: 6 historicas de integridad/cronologia y 2 nuevas (reproduccion determinista por espera de conexion y escritores concurrentes entre dos Stores).
- `reconciliationStore6566` utiliza copias independientes del esquema migrado mediante el fixture durable 6568.1; se conserva Open real, WAL, FULL y busy_timeout. El fixture contiene todas las migraciones, incluida 115.
- El plazo de concurrencia empieza luego de preparar base y challenge: 60s acotados solo para el test. La lectura final usa un contexto fresco de 15s y exige tanto `credited` como el importe exacto. No se suprimen errores de lectores/escritor, ni se cambian timeouts de produccion.
- El runner sellado anterior no cambia. La comprobacion sobre base limpia detecto un tercer problema real, no un timeout: la cronologia de rate_limits podia rechazar un escritor valido en una carrera. La correccion de produccion es exclusivamente Store.Allow: se fija la hora despues de adquirir una conexion y BEGIN IMMEDIATE; commit/rollback usan esa misma conexion. Las validaciones de timestamp, contador, limites y tipos permanecen estrictas. No se cambian migraciones, dependencias ni APIs.

## Validacion interna antes de sellar
Primer ciclo: 67/67 por pasada. La primera aplicacion limpia fallo en TestIter6567AdmissionConcurrentProofIsSingleUse con invalid rate limit bucket chronology. Una regresion nueva sobre el Store.Allow original reprodujo exactamente ese error al esperar una conexion ocupada. Tras corregir el orden de reloj y bloqueo, dos pasadas completas de 75/75 (63 originales, 4 durable, 8 rate-limit), 111 subtests por pasada, 0 FAIL/SKIP. 15 pruebas Python, guardia canonicalidad 295 archivos/48 paquetes/0 violaciones, compilacion Faucet y accounting-reconcile PASS. Go 1.23.2 offline. Se conservan en el log los fallos intermedios. El caso HTTP concurrente de Wallet Proof tambien paso 30 ejecuciones adicionales consecutivas. El log de validacion limpio externo corresponde al ZIP final. Sin suite integral ni despliegue.

## Aplicacion
Desde ~/scavium, extraer el incremental encima de 6569. Luego:
```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
  set -e
  python3 scripts/impl26/verify_impl26_delivery_6569_1.py --check-cut-6569.1
  GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6569.1.sh
  make clean
  make build
) 2>&1 | tee /tmp/scavium-impl26-6569.1-dev.log
resultado6569_1=${PIPESTATUS[0]}
echo "Resultado final 6569.1: $resultado6569_1"
```
Esperado 0. No volver a usar runner 6569 para el nuevo arbol. La referencia X.5 no cambia. TESTNET sigue 6568.1, PLAN contable PASS informado, APPLY y aceptacion financiera pendientes. Esperar PASS DEV antes de informar Wallet o desplegar el nuevo corte.

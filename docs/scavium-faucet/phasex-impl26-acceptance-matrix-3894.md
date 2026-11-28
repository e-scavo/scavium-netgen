# Implementación 26 — matriz de cierre verificable (corte 3894)

Estado: **no es certificación final**. Base aplicada por usuario: 3616. Incrementales posteriores no aplicados.

| Hito | Evidencia local disponible | Condición restante para declarar cierre general |
|---|---|---|
| PX6.1 RPC → barrera → journal → ACK | Pruebas focales SQLite reales de handoff, rollback, reinicio, ACK tardío, reorg/ChainID y fence entre conexiones, hasta iter3893 | Certificar con proveedor EVM/RPC real, reorg/finality real, competencia multiproceso con procesos separados, política operacional de desbloqueo y E2E completo |
| PX1.1 | Sin acta de aceptación integrada verificable en este corte | Enumerar criterios de producto y vincular cada uno a prueba funcional + evidencia de entorno objetivo |
| PX1.2 | Sin acta de aceptación integrada verificable en este corte | Igual: criterios concretos, prueba integrada y aprobación; no inferir cierre de regresiones de PX6.1 |
| PX1.3 | Leases y reconciliación con cobertura focal, sin campaña prolongada certificada | Soak test de leases, renovación, expiración, reinicios, toma de control y aceptación funcional |
| X.5 | No existe porcentaje individual sustentado por inventario de criterios completados | Inventariar alcance/criterios X.5 y certificar por evidencia antes de asignar porcentaje |
| E2E externos | 0 de 46 certificados externamente en este corte | Ejecutar 46 escenarios en infraestructura objetivo y conservar resultados trazables |
| Suite general | Pruebas focales y vet ejecutados en iteraciones documentadas | SQLite integral y race general en servidor del usuario, diferidos explícitamente |

## Contrato de autoridad observado en iter3892–3893

Un fence de reconciliación es una autoridad durable identificada por **owner + generation + expiry**, no por la conexión SQLite que la consulta. Otro proceso que posea legítimamente el token puede invocar operaciones fenced. Por ello, la aceptación debe comprobar: (1) imposibilidad de adquirir un segundo lease activo, (2) rechazo de token con owner ajeno, (3) rechazo de token obsoleto tras handoff, (4) una sola confirmación durable y cero rebroadcast al reintentar desde otro handle. No afirmar aislamiento por conexión, porque no forma parte del contrato.

## Criterios de liberación del incremental

Mantener sin aplicar hasta cerrar un hito funcional general y producir el paquete acumulativo, auditoría estática, prompt maestro, handoff y próxima tarea del **mismo corte**. No usar la suite integral/race como impedimento para continuar la implementación offline, pero sí como condición de certificación final.

Porcentaje global histórico estimado: **82%**, sin recálculo cuantitativo; **18%** pendiente estimado. X.5 **no medido**.

## Actualización 3897: procesos separados

La condición multiproceso focal pasa ahora en dos escenarios: sucesión normal de dos procesos hijos después de handoff y fallo ChainID en primer proceso seguido de reconciliación válida en otro proceso. `TestBroadcast389[56]` PASS -count=3. El RPC es simulado; faltan competencia verdaderamente simultánea con fallos inducidos en handoff, RPC/EVM real y finality/reorg de cadena real. No modificar la condición de certificación general.

## Actualización 3900: competencia simultánea

`TestBroadcast3898ConcurrentProcessesSingleReconciliation` usa cuatro procesos OS independientes en competencia por fence SQLite real después del handoff; PASS -count=3 junto a las regresiones 3895/3896/3892/3889/3890. Confirma una sola reconciliación y cero rebroadcast. Falta certificar fallos inducidos en procesos simultáneos, RPC/EVM real y reorg/finality real. No cambia el 82% estimado ni permite cerrar PX6.1.

### Actualización 3903: terminación abrupta tras handoff
- **Cubierto localmente:** SIGKILL de proceso OS que posee el fence después de liberar la barrera; exclusión de sucesor prematuro, expiración del lease **simulada por actualización controlada de SQLite**, sucesión, reconciliación única y replay sin duplicados. `TestBroadcast3901KillAfterHandoffSuccessorReconciles`, PASS -count=3.
- **No cubierto:** expiración con reloj real y carga prolongada, kill durante commit del reconciliador, RPC/EVM externo, finality/reorg de cadena real y suite general/race (diferidas). La prueba no cierra PX6.1 general.

### Actualización 3907 — delimitación del commit multiproceso
- La terminación abrupta **antes y después del commit** de reconciliación ya está implementada y probada desde iter2720–2722 (`TestBroadcast2720SIGKILLBeforeAndAfterConfirmationCommit`). La ruta incluye el handoff RPC, WAL SQLite, rollback precommit y terminalidad postcommit. **No es un pendiente productivo local nuevo**.
- El verificador `scripts/verify-impl26-px61-crash-boundaries.sh` agrupa esa cobertura con SIGKILL del propietario del fence, sucesión multiproceso, ChainID erróneo y competencia de cuatro procesos. PASS -count=2 en Go 1.23.2 offline, SQLite real, RPC simulado.
- **PX6.1 no cerrado:** falta RPC/EVM real, reorg/finality de red real y certificación operacional/E2E.
- **PX1.1/PX1.2:** no hay actas de aceptación integrada; se requiere inventario de requisitos originales y correspondencia requisito→prueba→resultado, no asignar porcentaje especulativo.
- **PX1.3:** la expiración controlada por SQL no sustituye un soak de reloj real, renovación y toma de control.
- **X.5:** porcentaje no calculable sin denominador de criterios acordados y evidencia de cada uno.

### Corrección 3910 — contratos originales de PhaseX.1
La fila PX1.3 de la tabla inicial describía incorrectamente el soak de leases como requisito de PX1.3. Según `phasex-extensions-roadmap.md` y matriz transversal iter1227–1229, **PX1.3 exige que la fase documental PhaseX.1 no haya cambiado runtime**. Evidencia estática de PX1.1/PX1.2 disponible mediante `scripts/verify-impl26-px1-doc-contract.py`; para PX1.3 falta diff histórico de commits, no un soak. Los ensayos de leases siguen siendo aceptación operativa de recuperación. Ver `phasex-impl26-px1-traceability-3908.md`.

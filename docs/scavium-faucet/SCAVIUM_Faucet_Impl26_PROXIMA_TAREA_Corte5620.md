# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte5620

**Base efectivamente aplicada por el usuario: 5580. Ultima iteracion generada: 5620. Proxima iteracion: 5621.** El ZIP `scavium-netgen-phaseX.impl26.iter5581-5620.zip` es acumulativo **respecto de 5580**, incluyendo **5581-5591 y 5592-5605 que NO fueron aplicados**. **NO APLICAR TODAVIA**; tres bloques internos PX5.2 cerrados, pero falta aceptacion Flutter Wallet y otros hitos generales. No volver a base 5456 o reinterpretar manifiestos historicos.

**Continuar desde la iteracion 5621** con implementaciones independientes y pruebas RED/GREEN, sin esperar al usuario para tareas no bloqueadas. Priorizar contratos Wallet/backend pendientes en claims/reconciliacion y riesgos de admision/policy; revisar side effects en fallos de writer, cambios runtime y solicitudes idempotentes bajo concurrente. Testear con SQLite focal/HTTP y reabrir DB donde aporte, evitando suites integrales. No ampliar artificialmente la cantidad de utilitarios sin cerrar funciones.

## Pendientes por hito general y estado porcentual

- **PX1:** snapshots historicos originales y aceptacion externa, abierto.
- **PX5.1:** proxy/firewall/XFF/roles desplegados, falta validacion operativa externa.
- **PX5.2:** frontend Flutter Wallet integrado, captcha/risk/campanas/proof/IP, aceptacion E2E del contrato backend; bloques backend de esta entrega cerrados internamente, hito general abierto.
- **PX5.3:** custodia, rotacion de llaves Ed25519, aprobacion independiente real, externo.
- **PX5.4 / PX6.1:** nodo EVM externo, finality/reorg y aceptacion en red real, externo.
- **PX5.5:** SQLite integral concluyente, race general y ~46 E2E historicos locales diferidos por acuerdo.

**Global historico 82% implementado / 18% pendiente; avance 0 puntos porcentuales formalmente recalculados respecto de 5605**. No existe ponderacion fiable para X.5 ni por hito ni porcentaje funcional separado; no inventar valores. Ningun hito general nuevo cerrado. No declarar pruebas integrales como aprobadas.

Reglas inalterables: Go 1.23.2 offline (`GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOMODCACHE=/mnt/data/impl26-5581-work/deps` como referencia de esta sesion); pruebas focales en el asistente; SQLite integral, race general, E2E prolongados diferidos al usuario. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` **append-only**, no reescribir encabezados historicos ni agregar contenido al inicio. Tres documentos homonimos CorteN, log, manifiesto SHA256, comprobacion ZIP CRC, reconstruccion frente a 5580. No habilitar revocacion ordinaria de tokens verificados ni relajar fallback de seguridad, XFF o custodia. No cambiar go.mod, go.sum o esquemas por conveniencia.

**Integridad heredada:** ZIP 5580 pasa CRC pero siete tests no coinciden con SHA historicos del manifiesto 5580; log 5580 faltante fue recuperado desde el adjunto con SHA correcto. Los ficheros de codigo historico no se sustituyeron por versiones especulativas. Los manifiestos 5591 y 5605 conservados sirven solo para sus cortes; el manifiesto 5620 es el valido para el estado final nuevo. No comparar hashes de versiones diferentes como si fueran perdida de codigo.

**Packaging:** generar `scavium-netgen-phaseX.impl26.iter5581-N.zip` desde los bytes fisicos de 5580, conservar los tres documentos de cada corte y el manifiesto historico, nuevo manifiesto CorteN, log y CRC + SHA256; compare todo el contenido con la base y preserve el prefijo historico de auditoria.

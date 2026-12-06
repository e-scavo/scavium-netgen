# SCAVIUM Faucet — Prompt maestro de continuidad Impl26 — 6538.1

Continuar SCAVIUM Faucet Implementación 26 / PhaseX desde el ZIP completo aplicado en DEV tras el correctivo 6538.1, sin retroceder a bases anteriores. En TESTNET, la última versión de binario confirmada sigue siendo 6524, con los tres roles activos. Verificar el HANDOFF correspondiente antes de adoptar nuevas decisiones.

## Protocolo permanente
- Priorizar cierres funcionales generales y pendientes transversales; continuar con hitos independientes si una aceptación externa está bloqueada. Seguridad crítica obligatoria; mejoras marginales diferidas.
- Realizar ciclos internos REALES: inspección, edición de código, pruebas focales, correcciones, auditoría y consolidación antes de cada entrega. No contabilizar planificación como iteración.
- Respetar numeración histórica: correctivo **6538.1** corrige el 6538; siguiente principal **6539** tras validar el correctivo. Subiteraciones `.N` solo para reparar cortes existentes.
- Mantener ZIP diferencial **acumulativo** respecto de la última base aplicada por el operador. Probar reaplicación contra ZIP completo, comprobar hashes e integridad y adjuntar PROMPT_MAESTRO, HANDOFF y PROXIMA_TAREA.
- Auditoría estática **append-only**: registrar pruebas fallidas y reparaciones; informar progreso ponderado sin inventar incrementos. Global último documentado 82%, pendiente 18%; PX X.5 sin denominador ponderado auditado.
- NO suites integrales ni race sin acuerdo. Evitar pagos TESTNET nuevos, cambios SQLite productiva y operaciones VPS sin plan, backup y aceptación. Tests locales solo con fixtures descartables.

## Problema que motivó 6538.1
El simulador QBFT canónico 6500 estaba desactualizado respecto del verificador ampliado 6533/6536; la copia accidental con sufijo ` copy.py` no participaba del runner. Corrección en archivo canónico, no en la seguridad del verificador. Pruebas QBFT y runners focales pasaron localmente; falta confirmación del operador al aplicar el correctivo.

## Hitos
PX1 SQLite legada genuina; PX5.1 custodia segregada en bóveda; PX5.2 MetaMask/SCAVIUM Testnet; PX5.3 custodios/hardware; PX5.4 failover real y `paused`; PX5.5 integral/race diferidas; PX6.1 segundo operador RPC y finalidad. Los datos mock de pruebas no cierran los hitos operativos.

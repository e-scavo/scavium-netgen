# SCAVIUM Faucet — HANDOFF Impl26 PhaseX — Correctivo 6538.1 (2026-12-06)

## Base, alcance y decisión
- **Base DEV confirmada por el operador:** ZIP completo `scavium-netgen-phaseX.impl26.iter6529-6538.implementado.zip` (6538 aplicado). El runner 6529–6533 falló en PX6.1 con 4 `ObservationError: RPC unavailable or HTTPS validation failed`; el primer bloque PX1/5.4 dio PASS.
- **Correctivo 6538.1:** diferencial sobre el ZIP completo 6538. No avanzar a 6539 antes de confirmar el nuevo runner en DEV. No corresponde aplicar este correctivo en TESTNET ni reiniciar el binario: modifica exclusivamente fixture de pruebas, runner y documentación.
- **TESTNET:** binario 6524 y roles admin/operator/viewer autenticados en producción, `health`/`ready` PASS según evidencia previa del operador. No nuevas operaciones remotas en 6538.1.

## Causa reproducida / implementación
- El test sintético CANÓNICO `scripts/impl26/test-qbft-observation-6500.py` no implementaba `eth_getTransactionByHash`, ni el reorg escalonado `reorg_common_after_first`, aunque los verificadores PX6.1 6533/6536 sí los exigían. Una copia `test-qbft-observation-6500 copy.py` tenía estas funciones, pero **los runners importan el nombre canónico**, por lo cual la copia no arreglaba nada.
- Se añadieron ambas respuestas de servidor local al fixture canónico, sin alterar `scripts/accept-impl26-px61-qbft-6500.py`, su allowlist cerrada, ni el comportamiento ante errores. La observación por RPC sigue usando solo métodos Ethereum/QBFT de lectura (POST de transporte JSON-RPC, **sin mutaciones**).
- Se agregó regresión `scripts/impl26/test_qbft_canonical_fixture_6538_1.py` y runner `scripts/check-impl26-px61-6538.1.sh` x2, con advertencias de recursos tratadas como errores.

## QA observada
- Antes del correctivo: reproducción local de **4 errores** de RPC en 12 tests.
- Después: los mismos 12 tests PASS; 22 tests PYTHON QBFT con `-W error::ResourceWarning` PASS; runner de correctivo 26 tests PASS x2.
- Runner histórico 6529–6533: **24 PX1/PX5.4 + 16 QBFT por pasada PASS ×2**, Go matriz de roles y Go SQLite focal PASS ×2, con marcador terminal PASS en log. Runner 6534–6538: **19 PX5.4 + 14 QBFT + 19 PX1 por pasada PASS ×2**, marcador terminal PASS.
- `go test` focal de roles y de mantenimiento SQLite PASS por separado, `py_compile` y `bash -n` PASS. Sin suite integral/race, ni test real RPC, ni SQLite productiva, ni transacción, ni cambios VPS.

## Aceptaciones pendientes
- PX1: copia genuina de SQLite LEGADA consistente y ensayo offline.
- PX5.1: confirmar custodia separada de credenciales en bóveda; no imprimir tokens.
- PX5.2: configurar SCAVIUM Testnet en MetaMask, comprobar conexión sin pago.
- PX5.3: custodios/hardware realmente independientes.
- PX5.4: revisión humana de los 2 `paused`, failover supervisado y prueba de sender/RPC externa.
- PX5.5: suite integral/race diferidas por acuerdo.
- PX6.1: segundo RPC de operador realmente independiente y criterio explícito de finalidad QBFT; mocks NO certifican independencia/finalidad.

**Global histórico 82% completado, 18% pendiente. PX X.5 no recalculado sin ponderación auditada. Hitos generales nuevos cerrados: 0.**

## Próxima acción
Aplicar el diferencial 6538.1 en DEV sobre el ZIP completo 6538. Ejecutar `bash scripts/check-impl26-px61-6538.1.sh` y, de requerirse, repetir `check-impl26-functional-6529-6533.sh` / `check-impl26-functional-6534-6538.sh` sin `sudo`. Pasar log y ZIP completo actualizado para confirmar cierre del correctivo. **Siguiente iteración principal 6539**, no iniciada aún.

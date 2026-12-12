# SCAVIUM Faucet — Implementación 26 / PhaseX — X.5, corte 6568

Fecha: 2026-12-11. Base: ZIP completo 6567. Integración operativa informada: Wallet Phase 10 impl22 / Faucet 6567.

## Referencia global

**82% completado / 18% pendiente como referencia histórica.** Se conserva la referencia de 6567; no existe un nuevo denominador ponderado auditado para convertir este cierre de defectos en un porcentaje global diferente. El estado funcional siguiente prevalece sobre la descripción operativa anterior.

| Hito | Estado | Pendiente real |
| --- | --- | --- |
| Financiación ERC-20 / SCV del piloto | Aceptada previamente por el operador | No repetir depósitos. |
| Publicación y activación de `sctest1-pilot-1` | Aceptadas previamente | No recrear ni reactivar para probar. |
| Primer reclamo ERC-20 desde Wallet Desktop impl22 | **PASS on-chain**, R01/R02 coincidentes, según operador | No retransmitir ni ejecutar otro claim. |
| Admisión `wallet_proof` sin CAPTCHA | Usada en el reclamo real | Conservar configuración y controles 6567. |
| ACK específico por activo | Corrección 6568 y regresiones locales | Aceptación DEV/despliegue del operador. |
| Metadatos de transacción y liquidación de gas | Corrección transversal 6568; histórico requiere reparación explícita | Conciliar el claim ya confirmado y verificar saldo. |
| Recuperación del resultado HTTP | GET por ID conservado, GET por clave añadido, error postcommit explícito | Recuperar el resultado del claim original desde Wallet. |
| Aceptación contable | **Pendiente operativa** | `gas_spent_wei=51527000`, `gas_settled=1`, gas disponible `548473000`, 1 confirmado / 0 pendientes. |
| Canonicalidad Besu/QBFT | Guardia y controles conservados | Ningún fallback a hash Ethereum genérico. |
| PX5.4 failover distribuido Faucet | Sigue pendiente segunda VPS | Dos RPC no sustituyen un segundo servidor Faucet. |
| PX6.1 formal | Dos RPC disponibles; aceptación de la TX informada | Mantener gates históricos de finalidad/custodia/independencia. |

No se declara aceptación contable ni cierre de recuperación HTTP en el VPS por haber pasado pruebas sintéticas. La evidencia on-chain recibida sí actualiza el hito del primer reclamo, que estaba pendiente en X.5/6567. Los restantes hitos históricos no se reabren ni se consideran cerrados sin evidencia.

# SCAVIUM Faucet — Implementación 26 / PhaseX — X.5, corte 6567

Fecha: 2026-12-11. Base código: ZIP completo 6566. Estado operativo actualizado según comunicación del operador y Wallet impl21.3.1 al solicitar este corte.

## Referencia global

**82% completado / 18% pendiente como referencia histórica, sin recalcular ponderaciones.** Los cierres funcionales informados abajo actualizan hitos; no existe un denominador auditado nuevo para inventar un porcentaje global diferente. El desbloqueo operativo del primer reclamo continúa pendiente.

| Hito | Evidencia y estado | Pendiente |
| --- | --- | --- |
| Faucet 6566 DEV / TESTNET | Pruebas y despliegue previamente aceptados | Continúa binario remoto hasta autorizar 6567. |
| Financiación ERC-20 y SCV del piloto | Completada, según Wallet/operador impl21.3.1 | No repetir depósitos. |
| Conciliación autenticada de depósitos | Completada según operador | Mantener journals y contratos 6566. |
| Activación `sctest1-pilot-1` | Completada según operador | No recrear ni volver a activar. |
| Primer reclamo ERC-20 de cuenta distinta al owner | Bloqueado por CAPTCHA en Wallet Desktop | Desplegar/habilitar nueva política y aceptar desde Wallet bajo autorización. |
| Política firmada 6567 | Implementada localmente, default conservador, pruebas y revisión | Validación DEV operador, despliegue/config independientes, integración Wallet. |
| Prevención de abuso challenges | Guardia HTTP compartida IP/global acotada, pruebas de concurrencia | Cuotas distribuidas y retención SQLite no pertenecen a este hito. |
| CAPTCHA público / Web | Conservado, modo de API no seleccionado automáticamente | Wallet Web debe seguir utilizando CAPTCHA. |
| Canonicalidad Besu/QBFT | Conservada de 6565; guardia/regresiones | Ninguna nueva excepción genérica Header.Hash. |
| PX5.4 failover de Faucet | Sigue pendiente segunda VPS | Dos RPC no sustituyen segundo servidor Faucet. |
| PX6.1 formal | RPC dual existente | Evidencias formales de finalidad/custodia según gates históricos. |

No se declara primer pago ERC-20 real ni cierre financiero de la distribución. El corte sólo prepara su admisión segura, conservando solvencia/presupuestos, y no mueve fondos. Tampoco se confunde autenticación criptográfica con atestación nativa o CAPTCHA/humanidad.

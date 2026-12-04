# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6470

**Base APLICADA 6428**, anterior generado `6429–6462` NO aplicado; actual `6429–6470` NO confirmado aplicado; siguiente **6471**. Regla normativa `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: cierres funcionales primero, seguridad crítica intacta, hardening marginal después. Incrementales acumulativos `6429–N` hasta nueva base expresamente aplicada.

## Ciclos internos REALES 6463–6470

| Iteración | Acción | Comprobación |
|---|---|---|
| 6463 | PX5.2: configuración opt-in RPC público, campo JSON API y EIP-1193 `wallet_addEthereumChain` sólo tras `4902`; no usa RPC del sender | Regresiones Node previas y Go PASS |
| 6464 | Contratos Go de URL/config/servicio y Node de adición/rechazo/cuenta/red | PASS |
| 6465 | E2E sintético de flujo navegador: conexión, alta de red, cambio, firma y reclamo HTTP | Node PASS |
| 6466 | PX1: bandera `--expect-before-migrations` comprueba prefijo exacto de histórico 001–068 y su persistencia en bundle | Go rehearsal/regresiones PASS |
| 6467 | Preflight nginx/env con RPC público opt-in; HTTPAPI verifica que el RPC privado nunca sale en JSON público | Python y Go PASS |
| 6468 | Guía operativa de aceptación PX1/PX5.1/PX5.2 y ejemplo env opcional, sin exposición credenciales | Revisión documental |
| 6469 | Regresiones focalizadas dobles de los nuevos Go tests, Node Web, PX5.3/PX5.4, Python preflight, vet y 3 builds | `VALIDACIONES_Corte6470.log` PASS |
| 6470 | Auditoría append-only, tres documentos vigentes, DIFF, SHA256, ZIP y reconstrucción independiente desde 6428 | `INTEGRIDAD_Corte6470.log` |

## Hitos y faltantes de cierre

| Hito | Capacidad local actual | Código/integración pendiente | Validación/bloqueo externo |
|---|---|---|---|
| PX1 | Upgrade/restore en copia, verificador y baseline 068 explícita | Ajustar sólo fallos reales de datos legados | Copia SQLite 068, migrar 069–101, rollback/restore real |
| PX5.1 | nginx/TLS simulado real local, proxy/XFF/CSP/listener y RPC público opt-in preflight | Topología productiva si difiere | Firewall, proxy, CA/TLS, IP/XFF, roles y proveedor RPC público reales |
| PX5.2 | Web wallet signed/manual, EIP-6963/EIP-1193, EIP-3085 opt-in, CAPTCHA 3 proveedores, API persistente | Adaptadores Flutter FUERA de este repo, ajustes browser si surgen | Wallet, navegador, CAPTCHA, RPC público e integración Flutter Web/Android reales |
| PX5.3 | CLI doble firma y HTTPAPI fases | Promoción bajo procedimientos independientes | Custodios/hardware reales, viejo approver rechazado tras promoción |
| PX5.4 | Inspector read-only y worker/reconciliador fenced integrado sobre SQLite local | Procedimiento supervisado en entorno real | EVM/RPC y worker real, sin duplicados |
| PX5.5 | Regresiones focales completadas | Aceptación total de hitos | SQLite integral, general Go, race, E2E prolongados diferidos |
| PX6.1 | Reorg/finality sintéticos e inspector | Validación bajo consenso real | EVM real y comportamiento reorg/finality |
| Transversal | ACK/signed journal/fences en E2E local | Carga multiproceso sostenida y hardening posterior | Infraestructura/SQLite real |

**Sin cierres generales 100%.** Global histórico 82% / 18%, +0pp al no existir cálculo ponderado nuevo, X.5 no ponderado. Pruebas sobre EVM, SQLite legada real, firewall externo, browser/Flutter/CAPTCHA proveedor y custodios independientes **NO ejecutadas**. No ejecutar integrales hasta el acuerdo. SQL y sender pagos sin cambios. **Decisión: NO APLICAR, continuar acumulando.**

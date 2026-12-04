# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6478

**Base aplicada 6428**. Anterior generado `6429–6470` NO aplicado; actual `6429–6478` NO confirmado aplicado. Siguiente **6479**. Norma: `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y PROMPT MAESTRO Corte6478. ZIP siguiente **6429–N acumulativo**.

## Iteraciones internas reales 6471–6478

| Iteración | Acción | Evidencia |
|---|---|---|
| 6471 | PX5.1/PX5.2: opcional RPC público HTTPS read-only (chain ID + génesis) | Código preflight + prueba RPC mock |
| 6472 | Errores de proveedor, fork de génesis, cadena distinta, no divulgación | Python focal PASS |
| 6473 | PX5.3: comprobación de topología current/overlap/promoted con fingerprint Ed25519 | Código + Python PASS |
| 6474 | Flags CLI opt-in para probes y fases, sin side effects ni secretos | Python CLI integrado PASS |
| 6475 | PX1: --inspect-only de migraciones/integridad/inventario SQLite histórico | Go nuevo código + prueba PASS |
| 6476 | Rechazo de origen incorrecto, opciones incompatibles y symlink | Go focal x2 PASS |
| 6477 | Regresiones focales conjuntas: Go PX1/PX5.3/PX5.4, Python, Node, vet y 3 builds | `VALIDACIONES_Corte6478.log` PASS |
| 6478 | Guía operativa, auditoría append-only, 3 documentos, DIFF/manifiesto y ZIP reconstruible | `INTEGRIDAD_Corte6478.log` |

## Hitos y faltantes de cierre

| Hito | Capacidad local hasta 6478 | Código/integración pendiente | Evidencia real pendiente |
|---|---|---|---|
| PX1 | Ensayo 069–101/restore, prefijo exacto 068 e inventario read-only | Ajustes según datos legados | Copia consistente real 068, migración/restauración real |
| PX5.1 | nginx/TLS local, proxy/XFF/listeners, público RPC identidad opt-in | Adaptar topología real si difiere | Firewall, TLS, roles, CORS y RPC público desplegado |
| PX5.2 | Web EIP-1193/EIP-3085, CAPTCHA 3 proveedores, proof/IP, claims persistentes | Flutter Web/Android fuera del repo; ajustes tras navegador real | Wallet/browser/captcha, RPC wallet público, E2E real |
| PX5.3 | CLI prueba firma doble y preflight de fase/pin de claves | Promoción bajo custodia real | Custodios/hardware, promoción, rechazo antigua y HTTPAPI real |
| PX5.4 | Inspector read-only+worker reconciliado fenced SQLite local | Procedimiento supervisado en entorno real | RPC/EVM/worker reales, sin pagos duplicados |
| PX5.5 | Focales PASS | Integrales y aceptación total por hito | SQLite integral, Go general, race, E2E prolongado diferidos |
| PX6.1 | Reorg/finality sintético y doble verificación canónica | Prueba de consenso real | Reorg/finality EVM real |
| Transversal | ACK/signed journal/fences local | Carga sostenida; hardening posterior | Multiproceso/SQLite real |

**Hitos generales cerrados: 0. Avance global 82% histórico / 18% pendiente (+0pp), X.5 no ponderado.** No inventar porcentajes. SQL 001–101, go.mod/go.sum y rutas de pago sin cambios. No pruebas integrales ni entorno real. **NO APLICAR, continuar acumulando.**

# PROMPT MAESTRO - SCAVIUM Faucet Implementacion 26 / PhaseX - corte 6520

## Fuente de verdad de bases

- El operador confirmo que la **base efectiva DEV y TESTNET es 6518** el 2026-12-06. El HANDOFF operativo independiente adjuntado al nuevo chat tiene precedencia sobre los metadatos de los documentos historicos incluidos dentro del ZIP 6518, que fueron redactados antes de aplicarlo y desplegarlo.
- 6519-6520 son cambios **LOCALES y no aplicados**, empaquetados en ZIP diferencial acumulativo **sobre 6518**. Proxima iteracion **6521**. No usar 6515.1 ni el paquete 6516-6518 como base de un nuevo delta.
- Mantener numeracion principal ascendente, subiteraciones .N solo correctivas, auditoria estatica append-only, SHA256, manifiesto, integridad acumulativa y PROMPT_MAESTRO/HANDOFF/PROXIMA_TAREA en cada entrega.
- Priorizar cierres funcionales demostrables por encima de nuevas herramientas redundantes o endurecimientos no bloqueantes; seguridad critica no se difiere.

## Iteraciones nuevas, integradas

- **6519 PX5.1**: `GET /api/v1/admin/whoami` pasa por el middleware de token, matriz de roles y router habituales; devuelve exclusivamente el rol autenticado y `Cache-Control: no-store`; no puede ejecutar mutaciones, acceder a SQLite ni exponer el token. La ruta se incorpora expresamente a los inventarios allowlist de admin y lectura de operator/viewer. Pruebas sobre router HTTP real, credenciales ausentes/invalidas, roles separados, admin legacy y verbos prohibidos.
- **6520 PX5.1**: `scripts/accept-impl26-px51-roles-readonly-6520.py` comprueba por loopback `127.0.0.1:18080` la identidad de los roles efectivamente configurados en el entorno del **proceso systemd activo**, sin imprimir credenciales. Solo GET; anonimato/credencial invalida deben ser 401; role matching debe ser 200+rol esperado. Credenciales opcionales ausentes = PARTIAL, NO cierre automatico. No prueba POST real; autorizacion negativa continua cubierta por pruebas Go aisladas. Requiere desplegar binario 6519+ antes de ejecutar en VPS.

## Pruebas y limites

- Runner focal `scripts/check-impl26-functional-6519-6520.sh`: dos rondas PASS (Go httpapi/app/admin y 10 Python por ronda).
- `go vet` focal httpapi/admin PASS; `go build ./cmd/scavium-faucet` PASS; `python -m py_compile` y `bash -n` PASS.
- No se ejecuto suite Go integral, `-race`, prueba browser real, VPS/TESTNET, RPC independiente, transferencia, SQLite productiva o restart.
- Estado global historico **82% / 18%**: no se recalcula por implementaciones locales. X.5 sin denominador ponderado auditado. **0 hitos generales nuevos cerrados**.

## Pendientes reales

- PX1: upgrade/restore sobre copia historica SQLite LEGADA consistente, no DB productiva.
- PX5.1: aceptacion operacional de roles tras habilitarlos si forman parte del requerimiento del operador; demostrar operacion admin-only si ese es el alcance elegido. Seguridad exterior/firewall/XFF ya reportados PASS en TESTNET con 6518.
- PX5.2: aceptacion real navegador Wallet/CAPTCHA/manual y reconciliacion interactiva sin nuevos pagos si es posible.
- PX5.3: custodios y hardware independientes; PX5.4: failover real supervisado; PX5.5: integrales/race diferidas; PX6.1: RPC de otro operador y evidencia QBFT/finalidad.

**Decision recomendada:** **continuar acumulando en DEV** si no hay decision de provisionar operator/viewer; no desplegar en TESTNET solo por una introspeccion, ni considerar PX5.1 cerrado por pruebas locales. Si se habilitan roles y se acuerda aceptar PX5.1, plan Phase30 con backup verificado, deploy supervisado y prueba GET read-only por VPS; sin POST o pagos de prueba.

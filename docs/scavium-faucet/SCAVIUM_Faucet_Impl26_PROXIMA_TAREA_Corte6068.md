# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 6068

**Base aplicada confirmada 5994. Ultimo corte generado 5995-6068; proxima iteracion 6069.** Si 6068 no se aplica, seguir acumulando 5995-N; si usuario lo confirma, nuevo diferencial 6069-N. Preservar auditoria append-only y tres documentos en cada corte.

## Pendientes autonomos prioritarios

1. Auditar replays owner updates de campanas importadas sin evidencia de creacion original; buscar linaje `created_at` comprobable, sin afirmar integridad imposible para recibos pre-075 o reescrituras completas de SQLite.
2. Inspeccionar otros recibos keyed con riesgo DELETE/movimiento/REPLACE que puedan reutilizar claves; generar tests RED concretos antes de ampliar triggers, y respetar los contratos de limpieza/compatibilidad. Extender pruebas de contencion admin/claims/watchers multiproceso focal sin suites integrales.
3. Analizar indice y cardinalidad IPv6 sintetica grande bajo XFF trusted/untrusted; pruebas actuales son solo query plans sin carga real.
4. Inspeccionar fallos de RPC tipados/finality/reorg en mocks; RPC real y cadena real siguen aceptacion externa.
5. PX1: validar upgrade real 069-079, copias backup y restore en entorno local del usuario cuando aplique. Hacer backup antes de desplegar 074-079.

## Bloqueos y pruebas diferidas

PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Wallet Flutter Web/Android + captcha/proof-IP E2E; PX5.3 Ed25519 hardware/aprobadores independientes; PX5.4/PX6.1 RPC real finality/reorg; PX5.5 SQLite integral concluyente, race general, E2E largos **DIFERIDOS POR ACUERDO**. No declarar validaciones externas como PASS. No hito general completo.

Global historico 82%/18% (+0pp). X.5 no cuantificable con ponderacion verificable. Recomendacion **APLICAR** `5995-6068` sobre 5994 con respaldo SQLite, sin aplicar 6055 por separado. Esperar confirmacion del usuario para nueva base.

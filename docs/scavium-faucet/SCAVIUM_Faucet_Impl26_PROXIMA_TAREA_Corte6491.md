# PRÓXIMA TAREA — Implementación 26 después de 6491

Base DEV aplicada confirmada: 6488.29; 6489–6491 es nueva entrega acumulativa **NO confirmada aplicada**. Última versión VPS TESTNET confirmada: 6488.24.

1. Continuar desde 6491 sin atascarse en PX5.2/PX5.4/PX6.1; identificar implementaciones autónomas restantes de PX1/PX5.1/PX5.3/transversal, con código y pruebas focales reales. Próxima numeración principal 6492.
2. Para cerrar PX5.2 de verdad: el operador despliega cuando lo estime conveniente **6488.29** (que ya compiló y pasó QA DEV) usando migrador Phase30 con backup y rollback, sin nuevas transferencias. Luego aceptar historial .28 y la paridad de elegibilidad .6490 sobre el mismo pago histórico, además de browser Wallet/CAPTCHA real. No reemitir cuarentenas.
3. Para PX5.1: el operador puede ejecutar desde una red externa `python3 scripts/accept-impl26-px51-public-boundary-6489.py --base-url https://faucet.testnet.scavium.network --expected-chain-id 1987374788` (GET, sin credenciales ni cambios). Es solo HTTPS/config/headers/401; aún necesita firewall, XFF y roles reales para el hito general.
4. Para PX1: sobre una **COPIA offline** de SQLite legada, y con binario compilado, ejecutar primero `python3 scripts/accept-impl26-px1-legacy-upgrade-6491.py --database /ruta/copia-legada.db --output-dir /ruta/nuevo-ensayo --expect-before-migrations 68`. Después, si el inventario corresponde, agregar `--execute`; herramienta nunca escribe la fuente y el CLI confirma restore SHA256. Revisar procedimiento real y credenciales externas por separado.
5. PX5.3 necesita custodios reales, hardware y promoción; PX5.4 requiere failover real supervisado sin fondos; PX6.1 requiere segundo RPC independiente/consenso QBFT. Bloqueos externos NO detienen nuevas capacidades locales.

**Evidencia QA:** `bash scripts/check-impl26-functional-6489-6491.sh` dos pasadas 96 unit-test PASS; intento Go focal timeout compilación en entorno actual y no se contabiliza. Suites generales/race diferidas. **Decisión: continuar acumulando**; para aplicar voluntariamente 6489–6491, únicamente sobre DEV 6488.29 y ejecutar runner. No desplegar la aplicación por un delta de scripts exclusivamente.

**Hitos nuevos cerrados:** ninguno; global 82%/18% histórico, X.5 no auditable sin denominador. Seguir `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y auditoría append-only.

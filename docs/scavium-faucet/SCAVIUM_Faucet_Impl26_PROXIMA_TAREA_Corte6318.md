# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6318

**Base aplicada confirmada 6143; ultimo generado 6144-6318 no confirmado aplicado; siguiente iteracion 6319.** Preservar todos los cambios acumulados hasta 6318 y tres documentos de corte. Si 6318 no fue aplicado, siguiente diferencial 6144-N; si se confirma aplicado, 6319-N.

## Proximos pendientes tecnicamente abordables

1. Revisar otras rutas de ACK y reconciliacion que lean columnas fisicamente ambiguas, y comprobar error/rollback en recuperacion. Mantener compatibilidad historica, y pruebas focales RED-GREEN + reapertura.
2. Continuar invariantes de paginacion/identidad IP: contencion multiproceso sintetica y cancelacion/reanudacion. No garantizar snapshot multi-pagina ni autorizar backfill en produccion sin ventana exclusiva.
3. Auditar proof-IP IPv6 y adaptadores, DDL historico residual con compatibilidad; no imponer hashes generales de esquemas legacy.
4. Verificar RPC inspector/canonical receipt/reorg/finality con fallos simulados tipados y sin efectos colaterales. RPC EVM real y hardware requieren al usuario.

## Bloqueos y pruebas diferidas

PX1 upgrade real 069-101 con backup/restore/rollback; PX5.1 firewall, proxy, XFF y roles; PX5.2 Flutter/captcha/proof-IP/adapters/E2E y backfill en copia; PX5.3 custodios Ed25519 independientes, rotacion/hardware; PX5.4/PX6.1 RPC real y reorg/finality; PX5.5 SQLite integral concluyente, suite general, race general y E2E largos diferidos. Transversal contencion sostenida y linaje/drift residual. Avance historico 82%/18%, PX5/X.5 sin denominador ponderado, ningun hito general 100% cerrado.

Corte6318: cierre sintetico de filas IP fuera de rango y guardas por pagina, rangos high-water invertidos, tipos de identidad ACK. Validaciones focales x2, vet y builds PASS; suites integrales diferidas. **APLICAR** sobre 6143 con respaldo; continuar acumulando si no aplicado.

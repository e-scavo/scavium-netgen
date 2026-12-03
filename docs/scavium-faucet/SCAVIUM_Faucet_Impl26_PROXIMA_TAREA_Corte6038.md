# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 6038

**Base APLICADA confirmada 5994. Nuevo ZIP acumulativo generado 5995-6038 (pendiente confirmacion). Siguiente iteracion 6039.** Mantener diferencia 5995-N desde 5994 hasta confirmacion de aplicacion, si usuario aplica 6038 pasar a 6039-N. No reescribir auditoria append-only o renumerar Impl26.

## Proximos pendientes autonomos de mayor valor

1. Auditar replays owner campaign disable y no-op update antiguos. No inventar evidencia para result_json v1/v2 pre-hash; evaluar snapshots ligados a auditoria para recibos nuevos, con RED + compatibilidad legacy.
2. Auditar linea temporal de `created_at` en owner CAS updates que provienen de datos importados/sin audit original; un cambio historico de created_at y JSON dentro de cronologia valida no esta criptograficamente autenticado por el SHA de request. Resolver solo con evidencia/historial reproducible, no falsos cierres.
3. Cerrar casos foco de migracion 074: lock multiproceso, cancelaciones y rollback se probaron; verificar upgrade/restauracion en BD real del usuario cuando corresponda, sin ejecutar SQLite integral ahora.
4. Comparar planes de consulta con IPv6 sintetico alto y IPv4 legacy bajo XFF confiable/no confiable, sin alterar registros historicos.
5. RPC inspector, canonical receipt, finality/reorg con fallos simulados bien tipados y regresion; pendiente acceptance con cadena EVM real. Revisar fixtures desalineadas antes de tocar produccion.

## Pruebas y limites

SQLite integral concluyente, race general, `go test ./...`, E2E prolongados **DIFERIDOS POR ACUERDO**. Aceptacion externa PX1 migraciones 069-074 reales; PX5.1 proxy/XFF/firewall/roles; PX5.2 Flutter Wallet Web/Android + captcha/proof-IP; PX5.3 Ed25519 custodios; PX5.4/PX6.1 RPC real finality/reorg. Global 82% implementado/18% pendiente historico; X.5 y funcional granular sin pesos calibrados. Ningun hito general nuevo cerrado.

**APLICAR** 5995-6038 sobre base 5994 con backup SQLite habitual antes del primer arranque que migre 074. El nuevo paquete reemplaza la necesidad de aplicar 5995-6024 por separado.

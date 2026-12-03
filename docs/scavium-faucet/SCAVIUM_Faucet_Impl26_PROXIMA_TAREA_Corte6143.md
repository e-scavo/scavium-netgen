# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6143

**Base APLICADA confirmada 5994; ZIP acumulativo 5995-6143 generado no confirmado aplicado. Proxima iteracion 6144.** No perder cambios de cortes anteriores ni renumerar. Si aplican 6143, nuevo diferencial 6144-N; si no, continuar acumulando 5995-N.

## Pendientes autonomos siguientes

1. Auditar comprobacion de DDL mas alla de seis triggers 096-101 y el indice unico de intentos pendientes, priorizando salvaguardas de idempotencia/auditoria/finality criticas. No imponer hashes de todos los esquemas legacy sin plan de compatibilidad. RED y GREEN reales.
2. Revisar reparación `ALTER TABLE ADD COLUMN` para casos limite de CHECK de otras columnas, defaults equivalentes y expresiones SQL compuestas; el analizador actual es lexical, NO semantico general.
3. Revisar journal/reconciliation/lineage historicos; fallos de recovery ante cancelacion y contencion multiproceso sintetica; verificar pruebas focales en DB reconstruida, no correr suites integrales.
4. Auditar proof-IP/adapters, IPv6/legacy/XFF canonical con sinteticos y EXPLAIN; respetar limites de confianza del proxy.
5. Reforzar RPC inspector/canonical receipt/reorg/finality con fallos simulados bien tipados; falta RPC EVM real del usuario.

## Bloqueos externos y pruebas diferidas

PX1 upgrade real 069-101 en copia SQLite real, backup/restore; PX5.1 proxy/firewall/XFF/roles desplegados; PX5.2 Flutter Web/Android/captcha y E2E; PX5.3 Ed25519 independencia operacional; PX5.4/PX6.1 RPC/EVM real, reorg/finality; PX5.5 SQLite integral concluyente, race general y E2E largos **DIFERIDOS por acuerdo**. Hardware real aun pendiente.

Global historico 82%/18%, +0pp; PX5/X.5 sin ponderacion, no inventar %. Ningun hito general 100% cerrado. Recomendacion APLICAR acumulativo 5995-6143 sobre 5994 con backup SQLite antes de upgrades heredados; no requerir pruebas integrales antes de aplicar este correctivo.

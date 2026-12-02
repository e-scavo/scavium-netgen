# SCAVIUM Faucet - Impl26 - PROXIMA TAREA Corte5605

**Base aplicada confirmada: 5580. Ultima iteracion generada 5605. Siguiente 5606.** Si 5605 no fue aplicada, entregar `scavium-netgen-phaseX.impl26.iter5581-N.zip` acumulativo **respecto de 5580**, conservando 5591 y 5605. **NO APLICAR TODAVIA**; tres bloques internos reparados, PX5.2 global aun sin integracion Flutter final.

1. Continuar con cierres funcionales Wallet/backend adyacentes a contratos de admision, identidad y claims/reconciliacion. Priorizar RED/GREEN con almacenamiento real y pruebas HTTP, sin convertir preflight en promesa sobre captcha, risk, campaign, IP y policy concurrente.
2. Revisar manejo de razones de writer en rutas no probadas, coherencia del status Wallet al cambiar politicas runtime, snapshots de catalogo y recuperacion durable. Si exige infraestructura EVM o aprobacion externa, documentar bloqueo y avanzar por otra via.
3. PX1 exige snapshots historicos originales; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter Wallet/aceptacion; PX5.3 custodia/rotacion/segregacion Ed25519; PX5.4/PX6.1 RPC externo finality/reorg; PX5.5 SQLite integral y race general del usuario, E2E largos diferidos.
4. Auditoria append-only (prefijo exacto del 5591), Go 1.23.2 offline, pruebas focales y log. Comprobar archivos modificados/nuevos/eliminados contra ZIP 5580, include los tres CorteN, SHA256 y CRC; no alterar fallback, XFF ni revocacion verificada.
5. Incidente heredado 5580: siete tests difieren del manifiesto historico y log faltante ya restaurado. Nunca sustituir hashes a ciegas. Global 82%/18% conservado, X.5 sin formula historica. No anunciar nuevos hitos generales cerrados sin aceptacion.

**Nota de manifiestos acumulativos:** `SCAVIUM_Faucet_Impl26_MANIFEST_Corte5591.sha256` se conserva como evidencia historica del ZIP 5591. Sus hashes para archivos despues modificados durante 5592-5605 NO representan los bytes finales de 5605. Para validar el contenido actual de este ZIP usar exclusivamente `SCAVIUM_Faucet_Impl26_MANIFEST_Corte5605.sha256` (y el SHA256 externo del ZIP). No interpretar esas diferencias esperadas entre cortes como perdidas de codigo.

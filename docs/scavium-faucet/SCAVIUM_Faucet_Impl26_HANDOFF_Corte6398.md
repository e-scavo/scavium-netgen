# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte6398

**ULTIMA BASE APLICADA CONFIRMADA 6143.** Ultimo generado 6144-6398 NO CONFIRMADO APLICADO. Siguiente iteracion 6399. Mantener ZIP diferencial acumulativo `6144-N` desde 6143, auditoria append-only, sin modificar migraciones SQL 001-101.

## Implementacion efectiva 6388-6398

PX5.4: opcion opt-in `SCAVIUM_FAUCET_WATCHER_READ_FAILOVER_ENABLED=true` habilita *solo* fallback de lecturas receipt/header/altura del watcher. En cada read-fallback verifica chain ID, genesis y header historico pinneado a `head-12` del RPC seleccionado al inicio, en contexto del llamador. Solo fallos de transporte habilitan cambio; `ethereum.NotFound`, error de identidad, cancelacion y anchor divergente fallan cerrados. Sender/worker/nonce/ready/Admin siguen usando RPC seleccionado al arranque; SendTransaction por facade devuelve error.

PX5.2: Web conserva `Idempotency-Key` en memoria tras fallo de red/5xx del POST, solo para misma direccion/token/proof-mode; 2xx/4xx la limpia, cambios de identidad usan nueva. No hay reenvio automatico ni almacenamiento de secretos. Backend ya implementa resolucion idempotente en SQLite antes de procesar prueba wallet. Node y HTTP/SQLite local PASS.

RED compilacion para API watcher ausente; RED conductual de clave Web nueva; GREEN. Tests HTTP 503 real local, divergencia/failclosed, frontend, HTTP/SQLite, Node y regresiones `-count=2`, go vet y compilaciones PASS. Una compilacion intermedia de nuestro wrapper fallo por un assert de interfaz y fue corregida. Los fixtures HTTP de header/Token inicialmente incompletos fueron corregidos. No se hicieron suites integrales, EVM real, Flutter o entorno productivo.

## Hitos y limites

PX1 SQLite real/rollback; PX5.1 TLS/firewall/nginx/roles reales; PX5.2 Flutter Web/Android y prueba captcha/proof-IP/E2E real; PX5.3 custodios/hardware; PX5.4 RPC EVM real y failover de worker/sender sin duplicados; PX5.5 integrales/race diferidos; PX6.1 finality y reorg real; transversal contencion/linaje. Global historico 82%/18% (+0pp), X.5 no ponderado, cero hitos generales 100%.

**NO APLICAR TODAVIA** mientras sea viable cerrar mas capacidades funcionales autonomas. Auditar datos reales cuando convenga sin bloquear los siguientes desarrollos. Documentar y distinguir limites del watcher.

Integracion `watchReceipts` real con store fake + standby anclado, `-count=2`, PASS (iter6396); no reenvio de pago.

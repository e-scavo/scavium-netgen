# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO Corte6406

**ULTIMA BASE APLICADA 6143.** Generado 6144-6406 **NO confirmado aplicado**; siguiente iteracion 6407, ZIP siempre `6144-N` acumulativo desde 6143 hasta confirmacion expresa. Auditoria append-only, manifiesto y DIFF, tres docs de continuidad, SHA256 y reconstruccion independiente. No editar migraciones 001-101.

Priorizar cierres funcionales, no hardening marginal. Conservar sender/nonce/recovery RPC pinneado: watcher ya permite read-fallback opt-in; iter6400 extiende esa capacidad **solamente a auditoria canónica del worker** con bandera propia. Sin broadcast/reintento automatico; cualquier worker preflight fallido bloquea nuevos pagos. Web persiste temporalmente exclusivamente clave idempotente tras POST ambiguo en sessionStorage (sin firmas/tokens), permite reintento manual despues de reload.

PASS Go focal `-count=2` en chain/config/app/worker/frontend, ocho scripts Node, vet y build. No correr SQLite integral/race general/E2E prolongado antes de los cierres acordados. SQLite real/RPC EVM/browsers reales/Flutter ausente no ejecutados. Documentar claramente pruebas no realizadas.

Pendientes PX1 upgrade real; PX5.1 infraestructura; PX5.2 Flutter Web/Android, captcha/proof-IP/E2E; PX5.3 custodios/hardware; PX5.4 worker recovery/read RPC y sender seguridad, RPC EVM real; PX5.5 integrales/race diferidas; PX6.1 reorg/finality reales; transversal contencion multiproceso/linaje. Global historico 82%/18%, X.5 no ponderado, cero hitos generales cerrados. **NO APLICAR TODAVIA**; continuar acumulando desde 6143.

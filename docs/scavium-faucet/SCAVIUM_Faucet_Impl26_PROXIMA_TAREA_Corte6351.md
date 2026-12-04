# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6351

**Base aplicada confirmada 6143; ultimo generado 6144-6351 NO aplicado confirmado; siguiente iteracion 6352.** Continuar acumulativo 6144-N. No reescribir cortes historicos/auditoria. Mantener manifest, SHA256, DIFF, tres documentos y reconstruccion.

## Priorizar cierre funcional

1. **PX5.2**: cerrar adapters de wallet/captcha/proof-IP y un circuito E2E local de navegador/API cuando no requiera Flutter real; no repetir hardening de SQLite que no bloquee funcionalidades.
2. **PX5.4/PX6.1**: crear herramienta/rehearsal de RPC con fallos simulados bien tipados y evidencia de preparacion para prueba contra RPC EVM real. No certificar EVM real sin acceso.
3. **PX5.3**: CLI y preflight sinteticos ya disponibles; independencia operacional de custodios, claves reales, rotacion y replay en entorno real requieren al usuario cuando sea conveniente. No almacenar privadas en faucet.
4. **PX5.1**: validar preflight con configs instaladas, firewall/TLS/proxy y roles reales cuando haya ventana de despliegue. Script read-only permite `--probe-live` opt-in.
5. **PX1**: rehearsal/restore 068->101 sintetico completado en 6339; falta SQLite real de usuario y rollback operacional.

## Politica y estado

Diferidas SQLite integral concluyente, race general, go test ./... completo y E2E prolongados. **Global historico 82% (+0pp); X.5 sin ponderacion; ningun hito general 100%. NO APLICAR TODAVIA**, seguir codigo funcional autonomo y no bloquearse por infra real.

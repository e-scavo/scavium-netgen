# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6470

**Última base aplicada 6428; último generado `6429–6470` NO aplicado; próximo 6471; siguiente ZIP acumulativo `6429–N`.** Política permanente `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: cerrar hitos funcionales e integraciones primero, preservar barreras/ACK y no reemplazar por hardening marginal.

1. **PX1:** completar aceptación 069–101 con copia consistente de SQLite legado real al estar disponible (`--expect-before-migrations 68` y verificación de bundle). Si no hay copia, registrar bloqueo externo, no inventar resultado y seguir.
2. **PX5.2/PX5.1:** ejecutar con navegador/wallet/proveedor reales los contratos de alta de cadena opt-in y CAPTCHA; para activar `SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL` proporcionar exclusivamente RPC HTTPS público distinto al sender, validar cadena y CORS. Flutter Web/Android es repositorio externo: no declararlo implementado aquí. Infraestructura/firewall/XFF reales requieren pruebas del usuario.
3. **PX5.3/PX5.4/PX6.1:** completar operaciones bajo custodios y RPC EVM reales sin rebroadcast ni liberación de fence; si dependencia externa, avanzar con pendientes funcionales autónomos que el repo sí pueda cerrar.
4. **PX5.5 y transversales:** suites generales, race general, SQLite integral y E2E largos diferidos por acuerdo. Contención multiproceso y hardening no bloqueante al cierre funcional, salvo fallo crítico.

En cada avance listar código faltante, integración faltante, validación externa y bloqueo. No inventar % de hitos: **82% global histórico / 18% pendiente**, PX5/X.5 sin denominador auditado, ningún hito general 100% cerrado. Entregar ZIP acumulativo desde 6428 con auditoría append-only, tres documentos de continuidad, política, DIFF/manifest/SHA256, CRC y reconstrucción independiente. **Corte6470: continuar acumulando, NO APLICAR.**

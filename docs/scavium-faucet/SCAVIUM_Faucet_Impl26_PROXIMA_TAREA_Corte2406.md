# SCAVIUM Faucet — Próxima tarea desde 2406

Base: 2404 aplicada por usuario, diferencial 2405 entregado para aplicar si lo considera oportuno. No volver a aplicar 2243–2404. Mantener implementación 26 y contrato de ZIP diferencial acumulativo.

1. Validar la aplicación del 2405 y continuar iteraciones internas 2406+ sobre la base acumulada.
2. Buscar y corregir defectos productivos reproducibles de X.7: lease/fencing multiproceso, signed journal/Ack, pérdida de autoridad durante RPC/commit, crash/restart, no doble payout, reorg/finality, SQLite.
3. Completar testigos PX1.1, PX1.2, PX1.3 y PX6.1, y trazabilidad de 46 contratos; distinguir pruebas offline de E2E formal.
4. Ejecutar pruebas focalizadas normal/race y, al cierre de bloque, globales normal/race con Go 1.23.2 offline. No ejecutar blockchain/Wallet/fondos reales hasta cerrar implementaciones y recibir autorización.
5. Preservar auditoría append-only, generar prompt maestro/handoff/próxima tarea autocontenidos y ZIP solo de archivos intervenidos con CRC/SHA256. Estado histórico 82% completado / 18% pendiente; no inferir certificación de tests PASS.


## Continuidad del corte 2406 (25/11/2026)

- Base acumulada: 2404 + diferencial 2405 + hardening 2406. Entregar y aplicar solo ZIP diferencial acumulativo contra 2404; no reaplicar incrementales previos.
- 2405: cierre del cliente RPC ante cancelación posterior a la validación de chain ID.
- 2406: lectura `ERC20BalanceOf` fail-closed para contexto nulo/cancelado, caller typed-nil y ABI estricta de 32 bytes. Regresión normal/race PASS y vet focalizado PASS.
- Estimación histórica 82 % implementado / 18 % pendiente: no recalculada por estos cambios puntuales.
- Pendiente principal: recovery multiproceso, journal firmado/Ack, lease/fencing RPC/commit, SIGKILL/restart, idempotencia, finality/reorg, paridad y matriz 46 contratos/42 testigos/0 E2E certificados. PX1.1 PX1.2 PX1.3 PX6.1 pendientes.
- Próximo bloque 2407+: priorizar una brecha real en recovery/journal con regresión y tests focalizados. No ejecutar blockchain real ni fondos hasta culminar implementaciones y obtener autorización.
- Auditoría `phasex-impl26-static-implementation-audit.md` preservada append-only. Suites globales posteriores al 2406 NO EJECUTADAS.

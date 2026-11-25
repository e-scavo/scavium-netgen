# SCAVIUM Faucet — Próxima tarea desde 2406

Base: 2404 aplicada por usuario, diferencial 2405 entregado para aplicar si lo considera oportuno. No volver a aplicar 2243–2404. Mantener implementación 26 y contrato de ZIP diferencial acumulativo.

1. Validar la aplicación del 2405 y continuar iteraciones internas 2406+ sobre la base acumulada.
2. Buscar y corregir defectos productivos reproducibles de X.7: lease/fencing multiproceso, signed journal/Ack, pérdida de autoridad durante RPC/commit, crash/restart, no doble payout, reorg/finality, SQLite.
3. Completar testigos PX1.1, PX1.2, PX1.3 y PX6.1, y trazabilidad de 46 contratos; distinguir pruebas offline de E2E formal.
4. Ejecutar pruebas focalizadas normal/race y, al cierre de bloque, globales normal/race con Go 1.23.2 offline. No ejecutar blockchain/Wallet/fondos reales hasta cerrar implementaciones y recibir autorización.
5. Preservar auditoría append-only, generar prompt maestro/handoff/próxima tarea autocontenidos y ZIP solo de archivos intervenidos con CRC/SHA256. Estado histórico 82% completado / 18% pendiente; no inferir certificación de tests PASS.

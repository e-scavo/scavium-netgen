# SCAVIUM Faucet Impl26 — continuidad iter2910

- Base **aplicada** 2822; diferencial **acumulativo no aplicado** 2823–2910.
- 2908: regresión PX1.4 service-level sobre token omitido, replay con default explícito, conflicto de token y preservación de replay legítimo; PASS x3.
- 2909: regresión PX1.4 de colisión de idempotencia entre direcciones; PASS x3; `go vet` faucet PASS.
- 2910: verificador existente PX6.1 offline parcial ejecutado nuevamente: 13 paquetes, SQLite ACK focalizado y `go vet` PASS. No equivale a suite completa ni certificación E2E.
- Sin cambios de producción en este corte. PX1.3 necesita snapshots históricos; finality/reorg RPC real y ACK externo pendientes; 0/46 E2E. Estimación histórica 82%/18% sin recalibrar.
- **No aplicar todavía**. Próxima prioridad: cierres funcionales de producción de recuperación multiproceso/finality/reorg y aceptación integral PX6.1, sin operaciones con fondos reales sin autorización.

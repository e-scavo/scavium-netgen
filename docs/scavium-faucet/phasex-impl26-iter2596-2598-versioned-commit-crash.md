# Iteraciones 2596–2598 — Crash real y recuperación versionada

## Alcance
Se incorporan pruebas multiproceso con SIGKILL real en checkpoints anteriores y posteriores a SQLite Commit para una reserva versión 1. Los tests reutilizan los mismos bytes firmados y verifican su identidad persistente. Antes de Commit el journal no debe persistir; después de Commit el sucesor debe encontrar exactamente el journal autorizado y rechazar duplicados.

## Concurrencia
Tras SIGKILL precommit, seis conexiones SQLite independientes compiten por preparar la misma reserva. Debe existir exactamente un ganador. Se ejecutaron diez repeticiones PASS.

## Verificación
Regresiones focalizadas Prepare/ACK/versionado/crash histórico: dos repeticiones PASS; race focalizado: dos repeticiones PASS; go vet SQLite: PASS. Suite SQLite integral diferida. No se realizaron pruebas reales de blockchain/Wallet/fondos.

## Límite y pendientes
Esta entrega agrega pruebas de aceptación parcial, no cambios de producción ni certificación E2E. Faltan crash/ACK/reconciliación, finality/reorg, política versión 0 y PX1.1/PX1.2/PX1.3/PX6.1. Estimación 82%/18%, 0/46 contratos certificados. No aplicar todavía.

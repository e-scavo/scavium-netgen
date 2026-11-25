# SCAVIUM Faucet — Handoff corte 2405

Base aplicada por usuario: implementación 26, iteración 2404. Este corte es un diferencial 2405 contra esa base, sin incorporar ZIP de dependencias. Se preserva íntegra la auditoría previa y se agrega la sección 2405.

## Cambio

`cmd/scavium-faucet/internal/chain/chain.go`: cierre de conexión RPC y cancelación antes de transferir cliente seleccionado si el contexto se cancela después de la validación de chain ID.

`cmd/scavium-faucet/internal/chain/rpc_selection_iter2405_test.go`: regresión determinista del límite de transferencia.

## Evidencia

Go 1.23.2, dependencias offline: tests focalizados normal/race PASS; paquete chain completo normal PASS. `go vet ./...` PASS en base 2404 antes de modificar. Suites globales tras 2405 pendientes; aceptación real 0/46 E2E. Sin pruebas reales blockchain/Wallet/fondos.

## Continuidad

Mantener implementación 26, siguiente iteración 2406. Priorizar X.7: recuperación multiproceso, journal firmado/Ack, lease/fencing durante RPC y commit, SIGKILL/restart, no doble payout, finality/reorg y atomicidad SQLite. Revisar testigos PX1.1/PX1.2/PX1.3/PX6.1. Estimación histórica 82%/18% sin recalcular. No declarar listo para producción.

## Entorno Go 1.23.2 y dependencias offline del proyecto

`scavium-go123-dependencies-impl26-v2.zip` (166 módulos) está disponible como archivo compartido separado; SHA-256 `2925384283ad823285e852fc77208f7d8fd38e3274f04cce38700b7cf0d4d4c7`. Usar `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off` después de restaurar la caché mediante proxy file local. No incluir dependencias en incrementales ni cambiar go.mod/go.sum.


## Continuidad del corte 2406 (25/11/2026)

- Base acumulada: 2404 + diferencial 2405 + hardening 2406. Entregar y aplicar solo ZIP diferencial acumulativo contra 2404; no reaplicar incrementales previos.
- 2405: cierre del cliente RPC ante cancelación posterior a la validación de chain ID.
- 2406: lectura `ERC20BalanceOf` fail-closed para contexto nulo/cancelado, caller typed-nil y ABI estricta de 32 bytes. Regresión normal/race PASS y vet focalizado PASS.
- Estimación histórica 82 % implementado / 18 % pendiente: no recalculada por estos cambios puntuales.
- Pendiente principal: recovery multiproceso, journal firmado/Ack, lease/fencing RPC/commit, SIGKILL/restart, idempotencia, finality/reorg, paridad y matriz 46 contratos/42 testigos/0 E2E certificados. PX1.1 PX1.2 PX1.3 PX6.1 pendientes.
- Próximo bloque 2407+: priorizar una brecha real en recovery/journal con regresión y tests focalizados. No ejecutar blockchain real ni fondos hasta culminar implementaciones y obtener autorización.
- Auditoría `phasex-impl26-static-implementation-audit.md` preservada append-only. Suites globales posteriores al 2406 NO EJECUTADAS.

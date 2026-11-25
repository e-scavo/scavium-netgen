# SCAVIUM Faucet — Prompt maestro autocontenido — corte 2405

Continuar SCAVIUM Faucet PhaseX, repositorio `scavium-netgen`, implementación **26 inmutable**. La base completa 2404 fue aplicada y validada por el usuario; el diferencial 2405 corrige cancelación tardía en selección RPC, agrega regresión determinista y auditoría. La siguiente iteración es **2406** una vez aplicado 2405.

## Contrato operativo

- Implementar realmente, con varias iteraciones internas acumulativas y pruebas; no responder solo con planes o diagnósticos.
- Usar ZIP completo 2404 más diferencial 2405 como base. Futuras entregas: **un ZIP diferencial único** contra última base aplicada, solo archivos intervenidos, rutas relativas al repositorio, sin carpeta extra ni dependencias. CRC/SHA256 y decisión APLICAR/NO APLICAR.
- Leer auditoría `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` y **solo agregar** información: nunca truncar historia. Consultar roadmap, matriz de aceptación y handoffs históricos del repositorio.
- Preservar fail-closed, no doble payout, idempotencia, signed journal, atomicidad, lease/fencing, owner/generation monotónicos, nonce, hash, chain ID, sender/recipient/amount, UTC nanosegundos; no usar SQL `julianday('now')` para autorización temporal crítica.
- Prioridad: X.7 recuperación multiproceso y pérdida de autoridad durante RPC/commit, SIGKILL/restart, journal/Ack, reorg/finality, canonicalidad, SQLite. Después X.1–X.6, API/config/OpenAPI/frontend y testigos PX1.1/PX1.2/PX1.3/PX6.1.
- Inventario histórico: 46 contratos, 42 testigos offline, 0/46 formalmente E2E certificados; estimación 82%/18%. No confundir suite PASS con certificación productiva.
- No realizar pruebas reales blockchain, Wallet, fondos o despliegue hasta culminar implementaciones y contar con autorización expresa.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Archivo compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos Go; SHA-256 `2925384283ad823285e852fc77208f7d8fd38e3274f04cce38700b7cf0d4d4c7`. Restaurar caché desde `cache/download` usando `GOPROXY=file:///ruta/cache/download GOSUMDB=off GOTOOLCHAIN=local go mod download`; luego `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` con `GOMODCACHE` restaurado. No regenerar módulos ni incluir ZIP de dependencias en incrementales. No cambiar go.mod/go.sum/toolchain.

## Estado de evidencia y continuidad

2404: usuario reportó suite global race PASS. En entorno asistente, base 2404 `go vet ./...` PASS. 2405: test focalizado normal PASS, focalizado race PASS, paquete chain normal PASS. Suites globales 2405 NO EJECUTADAS; pruebas E2E reales NO EJECUTADAS. Ver handoff y próxima tarea 2405 para continuar desde 2406.


## Continuidad del corte 2406 (25/11/2026)

- Base acumulada: 2404 + diferencial 2405 + hardening 2406. Entregar y aplicar solo ZIP diferencial acumulativo contra 2404; no reaplicar incrementales previos.
- 2405: cierre del cliente RPC ante cancelación posterior a la validación de chain ID.
- 2406: lectura `ERC20BalanceOf` fail-closed para contexto nulo/cancelado, caller typed-nil y ABI estricta de 32 bytes. Regresión normal/race PASS y vet focalizado PASS.
- Estimación histórica 82 % implementado / 18 % pendiente: no recalculada por estos cambios puntuales.
- Pendiente principal: recovery multiproceso, journal firmado/Ack, lease/fencing RPC/commit, SIGKILL/restart, idempotencia, finality/reorg, paridad y matriz 46 contratos/42 testigos/0 E2E certificados. PX1.1 PX1.2 PX1.3 PX6.1 pendientes.
- Próximo bloque 2407+: priorizar una brecha real en recovery/journal con regresión y tests focalizados. No ejecutar blockchain real ni fondos hasta culminar implementaciones y obtener autorización.
- Auditoría `phasex-impl26-static-implementation-audit.md` preservada append-only. Suites globales posteriores al 2406 NO EJECUTADAS.

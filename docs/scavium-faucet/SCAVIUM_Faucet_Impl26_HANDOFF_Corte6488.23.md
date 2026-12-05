# HANDOFF — Impl26 PhaseX Corte6488.23 — 2026-12-05

## Línea base y entrega

- ZIP completo aplicado por usuario: `scavium-netgen-phaseX.impl26.iter6429-6488.22.implementado.zip`.
- Tests reportados por usuario .22: matriz focal PASS (app 73.323s,
  worker .018s, quarantine 66.922s, chain .017s, sqlite 2.409s, 14 Python 12.504s).
- Este nuevo .23 es **delta solo respecto de .22**, sin tocar código Go de
  producción, migraciones SQLite ni `go.mod`/`go.sum`. No se requiere desplegar
  nuevo Faucet por .23. Se conserva .20 como último binario validado en testing.

## Identidades inviolables y evidencia testnet

- TESTNET `https://faucet.testnet.scavium.network`; chain `1987374788`;
  servicio `scavium-faucet.service`, DB `/var/lib/scavium-faucet/scavium-faucet.db`.
- Claim E2E confirmado `claim_e982cdf56e6c1377e70b66174e33d115`, tx
  `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`,
  1 SCAV receptor `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB`, bloque
  `8980223`, hash de bloque
  `0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f`.
- Cuarentenas administrativas previas (jamás reabrir/reintentar):
  `claim_2d8e9d6bf2ab8e82844cd85625349dff` receptor
  `0xDd8889b868eDb8f11559f408AeCF923fbf78429A`; y
  `claim_69294b98a7c5be57ddd06eae23e2011f` receptor
  `0x17B7f716Ad269fA2aeCBBe0ED3fB858f892A0639`. Ambas `paused`.
- Servicio `active` PID 612140, cero reinicios sólo al momento de confirmación
  6488.20 (2026-12-05 21:33 UTC); su estado actual NO fue verificado.

## 6488.23 ejecutado y límites

1. Test `process_restart_sigkill_6488_23_test.go`: 3 hijos Linux
   independientes, SIGKILL tras preflight y loop worker, no broadcast,
   preservación de claim/tx/cuarentenas; lease presente vs unowned correctamente
   distinguidos; nueva reserva `sending` desconocida bloquea arranque en
   proceso sucesor. **Fixtures sintéticos, cero VPS**.
2. Verificador read-only Python: segundo RPC opcional por
   `FAUCET_ACCEPTANCE_SECONDARY_RPC_URL`, validación completa de tx, receipt,
   block leído dos veces, chain y profundidad, fail-closed ante divergencia;
   sin afirmar independencia real o finalidad de la red.
3. Runner .23 ejecutado PASS (nuevos Go 3 repeticiones; SIGKILL históricos 2;
   regresiones .22 con -count=2; Python 17; go vet). Incidentes de fixture
   inicial documentados en auditoría, corregidos antes de entrega.
4. No `go test ./...`, general race, despliegue ni transferencia.

## Cierre y próximos pasos

- **PX5.2:** nominal E2E real PASS. Falta paridad Web/API y roles/cooldown.
- **PX5.4:** reinicio SQLite y SIGKILL local PASS, no replay. Falta
  aceptación operacional de restart/recovery controlado en testing con
  evidencia before/after y otros casos de fallos; no recrear pagos.
- **PX6.1:** canonicalidad Besu real PASS, reorg/finality simulados PASS;
  aceptación RPC secundario real/independencia/finalidad pendiente.
- Otros PX1 SQLite restore, PX5.1 TLS/proxy/roles, PX5.3 signer rollover,
  PX5.5 general/race diferidos, transversales. Global histórico 82/18,
  porcentaje X.5 sin denominador auditado.

Para cambiar de chat: adjuntar ZIP completo realmente aplicado más .23 si aún
no fue incorporado, usar `SCAVIUM_Faucet_Impl26_INICIO_NUEVO_CHAT_Corte6488.23.md`.
Seguir prioridad de cierre efectivo vs hardening periférico.

**QA de consolidación adicional:** apareció una flake temporal en test legado
3002 cuando se ejecutó en grupo. Fue reparada solo en el test para esperar
`confirmed` hasta ocho polls, conservando las condiciones exact-once.
Aislado `-count=10` PASS y matriz final completa con shell `set -e` PASS.
Ver auditoría y log del corte. **No se cambió código Go de producción.**

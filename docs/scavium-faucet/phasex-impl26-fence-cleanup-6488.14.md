# SCAVIUM Faucet - PX5.4 / transversal: reconciliacion, cleanup de fence (6488.14)

## Incidente en testing

El operador informo una caida del worker en testing a 2026-12-05T00:30:46Z:
`confirmed signed recovery preflight: confirmed recovery preflight: release reconciliation fence: context deadline exceeded`.
La version previa mantuvo un lease renovable de 30 segundos, pero la **liberacion**
se hacia con timeout independiente de 5 segundos. SQLite tiene busy_timeout(5000) y
su retry compartido esta limitado a 25 intentos / ~500 ms si retorna BUSY inmediato.
Esas dos cotas pueden producir un fallo de cleanup aun con token todavia valido.
No se afirma que sean la unica causa del incidente remoto.

## Cambio acotado

- La limpieza final del recuperador renovable y del operador one-shot usa el **ultimo
  token exacto** conocido, con un plazo independiente de maximo 15 segundos.
- El limite se reduce al vencimiento publicado del token menos 100 ms; no se
  extiende el lease, ni se genera otro token, ni se libera un successor.
- Reintentos acotados solo frente a SQLite BUSY; cada intento abre una transaccion,
  revalida owner/generation/expiry y comprueba el limite temporal antes del commit.
- Cualquier error, token viejo, vencido, corrupcion, cancelacion o contencion
  persistente sigue siendo error fatal para el preflight/worker (fail closed).
- El error devuelto incluye solamente tiempo total de limpieza; no incluye owners,
  direcciones, tokens ni SQL. Las transiciones de pagos, ACK, fences, nonce,
  journal y migraciones 001-101 no se alteraron.

## Evidencia local focal

1. Primera implementacion con 15 s pero retry compartido: test bajo bloqueo de
   escritor SQLite de 5.4 s FALLO correctamente con SQLITE_BUSY en ~0.5 s.
2. Segunda implementacion reemplazo **solo en cleanup** el retry de 25 intentos
   por un bucle acotado a 250 intentos de BUSY con backoff de 60 ms y deadline
   independiente vinculado al token: test de 5.4 s PASS.
3. Test de owner/generacion vieja y token expirado: PASS, no libera el fence.
4. Test de vencimiento con escritor bloqueante 1.1 s: PASS, no libera el fence,
   y posterior takeover aumenta generacion como corresponde.
5. Regresiones focales selectas con `-count=2`: PASS. `go vet` en sqlite/app/cmd
   y builds Faucet/recovery-inspect: PASS. App recovery focal: PASS.

No se ejecutaron SQLite integral, `go test ./...`, race general, E2E prolongados,
ni pruebas remotas del codigo nuevo.

## Procedimiento en testing

1. Aplicar 6488.14 **sobre 6488.13** en desarrollo, compilar el binario.
2. Confirmar que Faucet de testing continua detenido; conservar el respaldo de
   SQLite y NO liberar, borrar ni actualizar manualmente la fila de fence.
3. Actualizar con `scripts/migrate-scavium-faucet-phase30.sh --execute` bajo el
   protocolo ya validado. Si falla, no repetir automaticamente.
4. Comprobar `systemctl is-active`, NRestarts y logs del worker durante un
   periodo sostenido; no emitir solicitudes nuevas hasta evaluar la estabilidad.
5. Ante otro error de `release reconciliation fence`, conservar el journal y
   analizar el nuevo tiempo `cleanup elapsed=` junto con los diagnosticos del
   reclamo (`diagnostic_stage`, `diagnostic_stage_ms`) disponibles desde 6488.13.
6. Una vez estable, hacer solo una solicitud controlada con Turnstile y verificar
   durable SQLite/worker/RPC/watcher/finality sin repetir ante errores ambiguos.

## Estado de hitos

PX5.4 y transversal: bloqueo local mitigado y ensayado; **aceptacion VPS pendiente**.
PX5.2: primer reclamo real devolvio `claim_unavailable` a los 10 s; se necesita
el diagnostico 6488.13 desplegado y nueva evidencia controlada, no atribuir
causa sin prueba. PX1, PX5.1, PX5.3, PX5.5, PX6.1 siguen con criterios de
cierre del handoff. Global historico 82% / pendiente 18%, sin recalculo.

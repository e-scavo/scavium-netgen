# SCAVIUM Faucet — Implementación 26 — Corte 5273

**Última base aplicada por el usuario:** iteración 5225.
**Paquete acumulativo no aplicado:** `scavium-netgen-phaseX.impl26.iter5226-5273.zip`.
**Próxima iteración:** 5274; no reiniciar numeración.

## Cambios comprobados 5268–5273

- 5268: comando separado `cmd/scavium-faucet/recover/main.go` de recuperación optativa con `--execute`, usa `sqlite.ReconcileConfirmedSignedTransactionsRenewing348` y validación RPC.
- 5269: rechazo de recuperación sin autorización o con base SQLite ausente.
- 5270: prueba HTTP JSON-RPC local + SQLite existente, journal vacío, cambio de chainID y cancelación.
- 5271: límites y parámetros inválidos rechazados.
- 5272: hash génesis obligatorio y comprobado antes de abrir/migrar SQLite; detección de bifurcación de red con igual chainID.
- 5273: pruebas nuevas tres pasadas PASS; selección focal SQLite PASS; `go vet` PASS; actualización histórica y empaquetado.
- Corrección intermedia: comando movido dentro de `cmd/scavium-faucet/` para respetar la visibilidad de `internal` en Go.

## Limitaciones importantes

- Comando separado sin conexión al worker; **no** emite transacciones, firma, reencola ni libera nonces.
- `sqlite.Open` puede aplicar migraciones: antes de ejecutar en una base real exigir respaldo, ventana autorizada y ensayo.
- Prueba del nuevo comando con journal vacío únicamente; recuperación con transacciones reales y nodo EVM externo pendientes.
- **PX5.4 y PX6.1 no se declaran cerrados**. PX5.3 revocación extraordinaria, PX5.1 permisos/proxies, PX5.2 Wallet Flutter, PX1 aceptación/snapshots, PX5.5 SQLite integral/race local, E2E externo siguen pendientes.
- Pruebas integrales SQLite/race general diferidas por acuerdo: el usuario las corre localmente.
- Auditoría `phasex-impl26-static-implementation-audit.md` preserva prefacio original y añade cortes al final.
- Global histórico estimado 82% realizado / 18% pendiente, sin ponderación nueva acreditada. X.5 no recalculable.
- **Decisión: NO APLICAR; seguir acumulando contra la base 5225.**

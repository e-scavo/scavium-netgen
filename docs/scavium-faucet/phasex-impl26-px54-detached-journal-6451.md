# SCAVIUM Faucet — PX5.4 — Inspección de journal firmado sin marcador RPC — corte 6451

## Necesidad funcional resuelta localmente

Antes, `recovery-inspect` sólo consultaba RPC cuando encontraba una barrera `broadcast_inflight` verificada. Un reinicio puede conservar un `signed_transaction_attempts` sin resolver **aunque el marcador RPC ya no exista**. El inspector devolvía `unresolved_signed` sin posibilidad de adjuntar comprobación RPC a ese caso. Esto dificultaba preparar la reconciliación supervisada del worker.

Desde 6444, `inspect6410` comprueba en modo SQLite `mode=ro` si hay **exactamente un** journal firmado sin resolver, su firma y bytes corresponden al hash/nonce/sender/chain-ID, y coincide con **una** reserva `sending`. Sólo si esos contratos concuerdan publica `claim_id`, `tx_hash`, `journal_verified:true`, `journal_chain_id` y admite observación RPC. Si hay varios, discrepancia, otra red o inventario corrupto, permanece `unresolved_signed` sin consulta RPC. La ausencia del marcador **nunca** autoriza una nueva transferencia.

Con `--rpc-url` el inspector observa ese hash mediante métodos de sólo lectura, verifica chain ID y enlace con bloque canónico, comprueba profundidad y vuelve a comprobar identidad durable antes/después de la observación. Con `--corroborate-rpc-url` exige además dos fuentes que compartan génesis y que concuerden en recibo, inclusión, resultado y umbral. La observación de un recibo ausente, fallido, no canónico, poco profundo, inestable, diferente entre nodos o una identidad cambiada deja el reporte en revisión manual.

Nuevas salidas del operador bajo `status=unresolved_signed`:

- `unresolved_signed_without_marker`: evidencia local no corroborable (por ejemplo red equivocada o sin RPC).
- `detached_signed_rpc_inconclusive`: journal local verificado, resultado RPC ausente/no concluyente/contradictorio; investigación manual.
- `detached_signed_receipt_manual_reconciliation`: dos fuentes acordaron un recibo canónico exitoso con profundidad diagnóstica, **sin autoridad para resolver o pagar**.

En **todos** los casos `payout_authorized:false` y `fence_release_authorized:false`, salida CLI no cero (`ErrManualReview6410`), sin SQL `UPDATE/DELETE`, sin reenvío de transacciones y sin modificar worker/sender/fences. `recovery-inspect` sólo observa una copia SQLite consistente, NO el servicio productivo abierto para escritura.

## Uso operativo (sin credenciales incrustadas)

```sh
go run ./cmd/scavium-faucet/maintenance/recovery-inspect \
  --database /ruta/copia-consistente.db --chain-id 31337 \
  --rpc-url https://rpc-1.example --corroborate-rpc-url https://rpc-2.example \
  --min-confirmations 12
```

La salida JSON y el código de salida no representan una promoción de estado ni consenso final irreversible. Antes de intervención humana: verificar backup consistente con WAL, copia actual, emisor, nonce, destinatario, importe, saldos, cadena/génesis y autorizaciones de recuperación; aplicar las reglas del reconciliador real y nunca despejar una barrera sólo con este informe. Seguir también `phasex-impl26-px54-worker-recovery-operator-6432.md`.

## Evidencia / alcance

- Go `TestDetachedJournal6445CanonicalDualEvidenceAlwaysManual`, `TestDetachedJournal6446MissingForkChainAndContradictoryEvidence`, `TestDetachedJournal6449WrongNetworkSkipsRPCCalls`: PASS.
- `TestDetachedJournalCLI6448ActualHTTPDualInspection` usa **dos servidores JSON-RPC HTTP reales locales**, rechaza cualquier método de transmisión, revisa `operator` y no autoriza transición: PASS.
- Toda la carpeta `maintenance/recovery-inspect` x2, `go vet` y compilación: PASS.
- **No** probado: RPC público EVM real, consenso/finality bajo reorg real, worker en servicio desplegado, resolución final bajo autorización operativa ni resistencia a múltiples procesos de producción.

**PX5.4 no está cerrado globalmente:** falta una aceptación integrada de reinicio/worker/RPC reales y una reconciliación formal autorizada sin doble pago. Mantener el sistema bloqueado frente a incertidumbre.

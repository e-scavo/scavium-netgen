# SCAVIUM Faucet Impl26 — PX5.4 — Procedimiento operativo de recuperación (6432)

## Alcance y límites

Este procedimiento sirve para investigar una **transacción firmada pendiente** tras caída del sender, interrupción RPC o reinicio del worker. El inspector `recovery-inspect` es **exclusivamente de lectura** sobre una **copia consistente** de SQLite; opcionalmente consulta uno o dos RPC HTTP(S) de solo lectura. Nunca resuelve claims, manipula journals, recupera nonce, modifica fences ni retransmite pagos.

La salida `operator` (desde 6429) contiene `code`, `summary`, `required_checks` y dos denegaciones explícitas: `payout_authorized:false` y `fence_release_authorized:false`. Incluso `corroborated_receipt_manual_reconciliation` mantiene ambas en `false` y la invocación termina con código no cero cuando hay barrera pendiente. Ninguna profundidad en bloques equivale a garantía universal de finality.

## Secuencia de un incidente

1. **Contención:** impedir nuevas operaciones de emisión mientras se investiga el estado del worker afectado, siguiendo el mecanismo de mantenimiento/deshabilitación ya aprobado para la instalación. No borrar archivos, estados SQLite, journal, leases ni fencing. Evitar lanzar instancias competidoras. No usar `kill -9` como sustituto de un procedimiento de parada salvo emergencia justificada.
2. **Preservación:** registrar red/chain ID esperados, bloque actual y hora; conservar logs de la ventana, `claim_id`, `tx_hash`, nonce y emisor del journal. Crear una copia **SQLite consistente** con su mecanismo de backup (o con servicio detenido y copia completa con WAL aplicable). **No copiar solamente el archivo `.db` mientras hay transacciones WAL en curso.** Restringir acceso a la copia por contener información operacional.
3. **Diagnóstico local:** ejecutar en una copia de solo lectura, con `--chain-id` explícito:

   ```sh
   go run ./cmd/scavium-faucet/maintenance/recovery-inspect \
     --database /ruta/copia-consistente.db --chain-id 31337
   ```

4. **Observación dual:** cuando la barrera está verificada y existen endpoints apropiados, repetir sobre una copia reciente. Procurar RPC con operación independiente y la misma génesis, usando URLs **sin credenciales incrustadas**:

   ```sh
   go run ./cmd/scavium-faucet/maintenance/recovery-inspect \
     --database /ruta/copia-consistente.db --chain-id 31337 \
     --rpc-url https://rpc-primario.example \
     --corroborate-rpc-url https://rpc-secundario.example \
     --min-confirmations 12
   ```

5. **Decisión:** interpretar `status`, `rpc.status`, `rpc.corroborated` y `operator.code` **en conjunto**. Registrar la evidencia de ambos endpoints y el estado de la copia. Nunca transformar la clasificación en una operación automática.
6. **Reconciliación supervisada:** validar la inclusión efectiva, chain ID/génesis, transacción firmada, destinatario, importe, resultado, nonce y saldos. Toda transición real de recuperación debe pasar por las reglas existentes de auditoría/autorización y comprobar de nuevo la evidencia durable, no por el CLI.
7. **Reapertura:** retomar el servicio mediante preflight normal solo después de confirmar que los bloqueos se resolvieron mediante el proceso autorizado. Si no se puede establecer ausencia de emisión duplicada, **mantener bloqueado** y escalar.

## Matriz de interpretación (sin permisos automáticos)

| `operator.code` | Evidencia | Acción del operador |
|---|---|---|
| `no_pending_broadcast_barrier` | Copia sin marker ni journal firmado pendiente | Verificar copia actual y procedimiento normal; no es una autorización automática |
| `unresolved_signed_without_marker` | Journal sin resolución, marker ausente | Preservar journal; investigar hash/nonce y estado red, no reenviar |
| `durable_evidence_inconsistent` | Identidad de journal/chain inválida o copia no verificable | Detener la reconciliación y escalar discrepancia local |
| `rpc_observation_required` | Marker firmado válido sin RPC | Obtener corroboración independiente antes de decidir |
| `transaction_not_observed` | Ningún recibo en observación | **Ausencia de recibo NO prueba que no se emitió**; conservar barrera |
| `failed_execution_observed` | Recibo de ejecución fallida | Verificar inclusión canónica, nonce gastado y efectos; no volver a pagar |
| `noncanonical_receipt_observed` | Recibo no ligado al bloque canónico | Investigar reorg/discrepancia; mantener barrera |
| `canonical_receipt_below_threshold` | Inclusión canónica sin profundidad mínima | Esperar estabilidad y corroborar; no liquidar automáticamente |
| `canonical_receipt_needs_corroboration` | Recibo canónico profundo, una sola fuente | Contrastar otra fuente independiente |
| `corroborated_receipt_manual_reconciliation` | Dos fuentes coinciden y cumplen umbral | Revisar journal, saldos e inclusión antes de procedimiento autorizado; prohibido despejar fence por el reporte |
| `rpc_sources_disagree` | Génesis, recibo, bloque o ejecución contradictorios | Tratar como incertidumbre persistente, revisar endpoints/consenso |
| `durable_evidence_changed` | SQLite/journal cambió durante observación | Descartar reporte, obtener snapshot nuevo, investigar competidores |
| `rpc_unverified` | RPC sin evidencia concluyente / error | Diagnosticar conectividad y fuentes, repetir solo lectura |

## Aceptación y bloqueo

**Validado localmente:** clasificación completa por prueba focal Go, contratos RPC read-only y SQL read-only heredados 6417–6427; CLI sigue sin métodos de envío. **No validado aún:** reinicios con RPC EVM real, consenso/finality bajo reorg real, continuidad worker/sender/nonce en despliegue, ni aprobación humana de transición operativa. Esos pasos siguen externos y no deben bloquear PX5.2/PX1/PX5.1/PX5.3 realizables en código.

**Condición para cerrar PX5.4:** evidencia reproducible de incidente/reconciliación real con RPC y despliegue controlado, sin pagos duplicados, con auditoría y autorizaciones de recuperación independientes. Mantener bloqueado ante ambigüedad.

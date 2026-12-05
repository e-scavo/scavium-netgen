# SCAVIUM Faucet — Impl26 Handoff Corte6488.17 (2026-12-05)

**Baseline efectivamente aplicada**: ZIP del operador 6429–6488.16; el operador desplegó 6488.16 en testnet con Phase30, smokes públicos/admin PASS y cuarentena previa intacta. **Este corte contiene solamente un correctivo de desarrollo 6488.17; NO desplegado ni autorizado para testnet todavía.** Global histórico 82%/18%; no recalcular porcentajes sin auditoría de denominadores. Prioridad: cierre funcional PX5.2/PX5.4 sin relajar seguridad.

## Incidente nuevo (bloqueante)
- Segundo destinatario descartable público: `0x17B7f716Ad269fA2aeCBBe0ED3fB858f892A0639`, claim `claim_69294b98a7c5be57ddd06eae23e2011f`.
- 2026-12-05 18:17:08 UTC: CAPTCHA correcto; POST /api/v1/claim HTTP 202; persistencia `queued` y posterior visual `sending`.
- 2026-12-05 18:17:15 UTC: error de worker `confirmed signed recovery after reservation ... renewing reconciliation initial inspection: initial sending reservation ... unknown_broadcast_no_journal`. Seguido por fallos al reiniciar (`live payout startup recovery failed`) y reinicios systemd. **No se ha comprobado el resultado on-chain de este segundo claim ni se ha autorizado su cuarentena**. Stop del servicio solicitado; confirmar `inactive` antes de cualquier intervención. No requeue/retry/Fail ni borrar marker/fence, no reenviar SCAV.
- La cuarentena del *primer* claim `claim_2d8e9d6bf2ab8e82844cd85625349dff` y su receptor permanece inalterada y auditada; no confundir con el segundo claim.

## Causa reproducible en código 6488.16
`worker.processBatch` llama la devolución general `confirmedRecovery(ctx)` antes y **después** de DequeueOneForPayout. El dequeue persiste `sending`, y el preflight general `inspectRecoveryPreflightInventory424` correctamente rechaza *cualquier* `sending` sin journal porque considera escenarios de arranque. Por tanto, tras una reserva normal el worker bloquea su propia operación antes de ejecutar `Sender.Send`, creando sistemáticamente `unknown_broadcast_no_journal` en el próximo reinicio.

## Correctivo 6488.17
1. Nuevo método SQLite `ValidatePostReservationForPayout6488_17`: separa la comprobación de una reserva *recién creada* del preflight de recuperación general. Obtiene y libera una generación nueva del reconciliation fence, comprueba ausencia de marker RPC, inventario completo de journal (mismos chequeos de integridad históricos), exactamente un `sending` con ID y `updated_at` idénticos al snapshot de Dequeue, sin intentos firmados y con datos económicos coincidentes. Rechaza timestamp antiguo, cambios de claim, journal, marcador, lease ocupado o contexto cancelado. No firma, retransmite, reencola ni modifica reclamos.
2. El worker opta por este post-reservation guard exclusivamente cuando el binding producción lo configura; mantiene el preflight general original antes de Dequeue y entre claims. Las pruebas existentes con callback legado siguen verificando los mismos rechazos. La auditoría canónica pre/post existente no se altera.
3. `app.New` enlaza el nuevo guard solo en modo live, con validación de los locks de firma y DB antes/después, owner aleatorio y lease de 30s. El preflight de arranque continúa rechazando `sending` ambiguos (incluido el segundo claim), sin excepciones automáticas.

No cambia schema, migraciones 001–111, fondos, RPC de emisión, journaling firmado, nonce, el bloqueo de cuarentena ni go.mod/go.sum.

## Validaciones
Focales SQLite y worker sobre los escenarios anteriores; primera prueba del journal encontró un fixture inválido prohibido por trigger (corregido test), segunda pasada focal PASS; tests históricos de recuperación post-reservation mantienen PASS. `go vet` de paquetes afectados PASS; binario Faucet compilado (ver archivo VALIDACIONES para estado final). Suites generales SQLite y race general diferidas.

## Acción operativa
**No aplicar a testnet hasta esclarecer/resolver manualmente la nueva reserva ambigua y confirmar servicio detenido y evidencia on-chain.** Preparar respaldo consistente, lectura con recovery-inspect 6488.16, consulta RPC/explorer del segundo receptor y emisor. Cualquier cuarentena adicional requiere autorización explícita e independiente del operador para ese claim; no reciclar la primera autorización. Después DEV aplica .17, compila, luego procedimiento Phase30 con smokes y sin emitir fondos antes de supervisión de incidentes. No declarar PX5.2/PX5.4 cerrados.

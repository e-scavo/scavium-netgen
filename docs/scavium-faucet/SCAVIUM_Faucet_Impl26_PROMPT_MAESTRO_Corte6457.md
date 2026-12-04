# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6457

**Base APLICADA confirmada 6428.** Último paquete generado `6429–6457`, NO aplicado. Siguiente código **6458**. Nuevo ZIP siempre acumulativo `6429–N` sobre 6428. Nunca aplicar 6434, 6442 o 6451 separadamente si se continúa acumulando.

La norma prioritaria y permanente es `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: **terminar hitos funcionales PX1/PX5.1–PX5.5/PX6.1 y transversales ANTES del hardening marginal**, conservando seguridad y corrigiendo bloqueantes de pagos duplicados, journal, reorg/fences, proxy/XFF/CAPTCHA y firmas. No degradar garantías por velocidad. Priorizar entregables completos e integrar módulos; si falta infraestructura/Flutter/EVM/custodios/datos SQLite reales, registrar bloqueo y seguir implementaciones independientes.

**6452–6457:** recuperación `recovery-inspect` ya coteja reservas sending sin journal y obliga revisión, reporte JSON opcional exclusivo 0600, prueba de fallo de arranque y polling worker contra SQLite real sintético, y verificación repetida de header+receipt detached ante reorg entre lecturas. Revisión, corrección de URI fixture, pruebas focales Go/approver, `go vet` y builds PASS. Ver HANDOFF Corte6457 y pruebas registradas. Cero permiso de payout/recuperación desde CLI, cero cambios rutas sender/worker/fences y migraciones.

**Avance histórico 82% global / 18% pendiente, +0pp; PX5 sin ponderación, cero hitos generales 100% cerrados.** Tests SQLite integral, `go test ./...`, race general y E2E prolongados diferidos por acuerdo. No declarar validaciones de EVM, navegador, Flutter, infraestructura/custodios o SQLite legado real no ejecutadas.

**Protocolo entrega:** múltiples ciclos reales; auditoría estática append-only, numeración histórica, 3 documentos nuevos, política permanente, DIFF+SHA256, ZIP diferencial acumulativo desde 6428 y reconstrucción independiente, CRC. Informar hitos, faltantes, porcentajes y APLICAR/NO APLICAR. **Recomendación actual: continuar acumulando (NO APLICAR todavía)** hasta cerrar más integraciones autónomas.

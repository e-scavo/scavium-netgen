# Implementación 26 — continuidad corte 2872

- Base aplicada por usuario: 2822. ZIP incremental acumulativo 2823–2872 aún NO aplicado.
- 2871: validación UTF-8 del motivo `reason` de `Store.Fail` antes de cualquier mutación de reintento.
- 2872: rechazo adicional de NUL; regresiones de ausencia de mutación y compatibilidad Unicode.
- Evidencia focalizada: `TestFailReasonUTF82871|TestFailWithRetryRequeues|TestFailExhaustRetriesDeadLetters|TestDequeueBatch`, `-count=3`, PASS; `go vet` SQLite PASS.
- No ejecutar ni exigir suite completa hasta aplicar un incremental funcional cerrado, por acuerdo con usuario.
- Próximo trabajo prioritario: contratos históricos v0, finality/reorg transversal, PX1.1/PX1.2/PX1.3/PX6.1 y ACK RPC real; no reducir el trabajo a validaciones aisladas.
- Estado global histórico no recalibrado: 82% implementado / 18% pendiente; E2E 0/46.

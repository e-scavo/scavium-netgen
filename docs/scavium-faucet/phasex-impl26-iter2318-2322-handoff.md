# SCAVIUM Faucet PhaseX - implementación 26 - corte 2322

- Base aplicada inmutable 2242. Entrega acumulativa diferencial 2243-2322. **NO APLICAR**.
- 2318: transporte RPC falla; 2319: chain ID equivocado; 2320: receipt revertido; 2321: hash del receipt no coincide; 2322: altura de bloque inconsistente.
- Cada caso reinicia SQLite con journal firmado durable, falla cerrado sin retransmitir ni resolver, luego acepta evidencia canónica válida y confirma exactamente una vez.
- Prueba nueva: `cmd/scavium-faucet/internal/store/sqlite/reconciliation_restart_adversarial_iter2318_test.go`. Test focalizado y regresiones seleccionadas `-race`: PASS. Sin cambios productivos. Suite integral y E2E reales no ejecutados.
- Próxima 2323: RPC cambia entre primera y segunda inspección (transporte, bloque canónico, lease); concurrencia de autoridades; corregir defectos productivos detectados. Continuar paridad SQLite/in-memory, snapshots y aceptación X.1-X.7.
- Estimación histórica 82% completado / 18% pendiente sin recálculo formal. Auditoría append-only preservada.

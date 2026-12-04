# SCAVIUM Faucet — Inicio de nuevo chat después de aplicar el corte 6428

**Este texto sólo debe usarse tras aplicar el acumulativo 6144–6428 sobre la base 6143 y confirmar que quedó aplicado.**

Continuar SCAVIUM Faucet Implementación 26 desde **base aplicada 6428**, con nueva iteración **6429**. Adjunto ZIP completo actualizado del proyecto (o ZIP completo 6143 más diferencial acumulativo 6144–6428) y los tres documentos de continuidad Corte6428.

Leer íntegramente PROMPT_MAESTRO, HANDOFF, PRÓXIMA_TAREA Corte6428, `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y la auditoría estática antes de implementar. **Prioridad obligatoria: cerrar hitos funcionales generales y sus integraciones**, en vez de continuar principalmente con hardening marginal. Conservar toda la seguridad crítica, resolver bloqueantes reales y posponer la auditoría profunda de casos límite no bloqueantes hasta después de los hitos.

Realizar múltiples ciclos reales de código, revisión, pruebas focales y corrección; si una tarea depende de infraestructura/Flutter/SQLite/RPC real, registrar bloqueo y continuar con otras independientes. Mantener diferidas por acuerdo las pruebas integrales SQLite, `go test ./...`, race general y E2E largos. No declarar como probados los escenarios reales no ejecutados.

Preservar numeración, incrementales desde la última base aplicada, auditoría append-only, tres documentos de continuidad, DIFF, manifiesto, SHA256 y reconstrucción independiente. Informar cierres funcionales concretos, pendientes y % global histórico (82% hasta recálculo auditado). Comenzar la implementación efectiva desde 6429; priorizar PX5.4 recuperación operativa segura y PX5.2 proof-IP/captcha Web.

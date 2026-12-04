# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6260

Última base aplicada **6143**; último generado **6144–6260**, SIN confirmación de aplicación. Próxima iteración **6261**. Si aplicado 6260, diferencial 6261-N desde 6260; si no, acumulativo 6144-N desde 6143. No modificar migraciones 001–101; conservar cada corte, los tres archivos de continuidad y la auditoría histórica append-only.

## Protocolo

Avanzar con múltiples ciclos reales de implementación + pruebas focalizadas RED→GREEN + revisión/reparación, sin detenerse arbitrariamente en una tarea. No hacer suites SQLite integral, `go test ./...`, race general o E2E prolongados (diferidos para usuario). Distinguir PASS, fallos corregidos, incompletos y no ejecutados. Documentar SHA256, DIFF, manifiesto y reconstrucción del ZIP desde 6143; no declarar aplicada una entrega sin confirmación. No afirmar autenticidad frente a un atacante que controla completamente SQLite.

## Hecho 6250–6260

`InspectDurableAck2749`: chequeo criptográfico de journal firmado en snapshot de lectura, incluyendo pending; rechazo de drift de SQLite storage y tiempos de preparación futuros (RLP/nonce/chain/sender/prepared_at). Mantenedor de IP: Store/context nil devuelven error en vez de panic. Tres tandas RED→GREEN (5+6+7 casos), GREEN x2. Prueba de reopen/restauración x2. Focales ACK/SQLite, CLI, go vet y go build PASS. Sin modificaciones SQL de migraciones ni backfill automático. Global histórico 82%; 18% por completar; PX5/X.5 y porcentajes por hito sin ponderación auditada. Ningún hito general cerrado 100%.

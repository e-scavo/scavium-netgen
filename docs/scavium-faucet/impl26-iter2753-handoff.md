# Handoff 2753


## Corte 2753 — continuidad acumulativa desde 2611

Iter2752: InspectDurableAck2749 ahora rechaza estados distintos de sending/sent; un estado no reconocido no significa ausencia de ACK.
Iter2753: la inspección rechaza journal firmado pendiente con hash distinto del solicitado; evita interpretar evidencia contradictoria como ACK ausente.
Pruebas reales: go test ./cmd/scavium-faucet/internal/store/sqlite -run TestAck(2749|2751|2752|2753) -count=4 -timeout 120s PASS; go vet SQLite PASS.
Alcance: consulta SQLite y regresiones; no certifica ACK externo, RPC real ni E2E.
Base aplicada 2611; ZIP diferencial acumulativo hasta 2753, no aplicar aún.
Avance histórico 82% / pendiente 18%; certificaciones E2E 0/46.
Pendientes: ACK externo real, idempotencia integral, recuperación blockchain real, reservas históricas v0, finality/reorg, PX1.1/1.2/1.3/6.1.
Próxima tarea: integración real del ACK externo con reinicios y recuperación, sin retransmisión.

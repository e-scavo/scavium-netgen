# Iteración 1819 — Admin blocklist chronology

- Hallazgo: `ListAdminBlocklist` ordenaba `blocked_at` lexicográficamente, lo que invertía instantes con offsets diferentes.
- Corrección: ordenar por segundo UTC sin redondear y fracción de segundo, con desempate por id.
- Test: `TestAdminBlocklist1819ChronologyAcrossOffsetsAndSecondBoundary`.
- Evidencia: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run TestAdminBlocklist1819Chronology -v`: PASS.
- Alcance: presentación administrativa; no altera las decisiones de bloqueo ni constituye cierre integral de PhaseX.

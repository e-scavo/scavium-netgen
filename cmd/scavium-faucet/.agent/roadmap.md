# SCAVIUM Faucet — Agent Roadmap

## Objetivo operativo

Implementar `cmd/scavium-faucet` desde cero dentro de `scavium-netgen`, en la menor cantidad razonable de iteraciones, manteniendo microsteps secuenciales y testeables.

## Prioridad 24 h

Bloque crítico para tener faucet funcional:

1. Phase 0 — bootstrap arquitectónico
2. Phase 1 — API pública + claim core
3. Phase 2 — persistencia + rate limits + cola
4. Phase 3 — blockchain worker + nonce + receipts
5. Phase 4 — captcha/anti-abuse base
6. Phase 5 — integración wallet-friendly

Luego:

7. Phase 6 — admin mínimo
8. Phase 7 — frontend público mínimo
9. Phase 8 — documentación de código
10. Phase 9 — documentación de proyecto
11. Phase 10 — VPS/nginx/systemd/certbot

## Regla de avance

No avanzar al siguiente step si el anterior no compila y no pasa tests mínimos.

## PhaseX — permanent extensions/corrections track

PhaseX is an always-active track independent from Phase 31+ sequencing. Use the literal `X` in step filenames:

1. `stepX.1.0.md` — documentation/roadmap closure and baseline contract.
2. `stepX.2.0.md` — minimal frontend-admin for existing admin APIs.
3. `stepX.3.0.md` — dynamic token catalog in SQLite plus admin API.
4. `stepX.4.0.md` — wallet creator token registration API.
5. `stepX.5.0.md` — token-owner campaign self-service from Wallet.
6. `stepX.6.0.md` — cross-cutting hardening and production closure audit.

PhaseX remains active after individual sub-items close; do not treat it as blocking or replacing future numbered phases.


## Coordinación documental 6575 — entrada vigente
Leer obligatoriamente `docs/scavium_coordination_register.md` antes de seleccionar cualquier tarea. Registro revisión 1 compartido Wallet 26.5.2 / Faucet 6575; los procedimientos y restricciones de seguridad históricos se conservan. En caso de estados históricos incompatibles prevalece evidencia más reciente únicamente en el alcance acreditado; nunca convertir diferidos en PASS. IDs permanentes, etapas, dependencias, criterios de retorno y protocolo de continuidad allí definidos. No reabrir Phase 10, no repetir SCPROV1/SCTEST1, no tags/deploy/publicación/operaciones económicas por este corte. Verificar el incremental documental con `python3 -B scripts/impl26/verify_impl26_delivery_6575.py`. Antes de modificar runtime identificar ID y autorización, actualizar estado con evidencia y reconciliar contraparte antes de acta conjunta. Las tareas anteriores son historia, no nuevas órdenes de ejecución.

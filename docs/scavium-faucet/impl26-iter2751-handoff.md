# Handoff corte 2751

## Corte 2751 — ACK durable con readback conservador

Base aplicada por usuario: 2611. Incremental acumulativo NO aplicado: delta2611-2751.

- Iter2749: Store.InspectDurableAck2749 verifica en snapshot read-only estado sent, hash y propiedad única de la transacción y journal firmado resuelto. Resultado false no autoriza retransmisión; contradicción devuelve error.
- Iter2750: worker consulta opcionalmente evidencia durable si Ack falla. Aun con commit verificado, fail-stop y ningún envío adicional. Sin interfaz, conserva comportamiento anterior.
- Iter2751: inspección rechaza journal resuelto mientras request sigue sending, journal BLOB y barrera RPC incompatible con estado sent.
- Verificación real: go test focalizado worker/sqlite -count=4 PASS; go vet worker/sqlite PASS. No se ejecutaron suites generales, -race, E2E ni RPC blockchain real.
- Pendientes: integración/certificación ACK externo real, crash/reorg/finality, reservas históricas v0, PX1.1/PX1.2/PX1.3/PX6.1, E2E 0/46.
- Estimación histórica sin recalibrar: 82% implementado, 18% pendiente; X.5 no recalibrado. No aplicar aún.
- Próximo hito: certificar readback frente a caída real del worker y ACK externo verificable, luego reservas v0 y bloques PX.

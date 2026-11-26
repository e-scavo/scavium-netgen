# SCAVIUM Faucet — Impl26 iter2674–2676

Base: acumulativo 2405–2673.

## Iter2674

Después de SIGKILL tras aceptación RPC simulada, un nuevo emisor de producción con la misma base SQLite intenta preparar un reclamo diferente. La evidencia firmada no resuelta del proceso anterior bloquea la nueva preparación, sin una segunda difusión.

## Iter2675

Tras reconciliación canónica y ACK del primer intento, el proveedor simulado avanza el nonce de 47 a 48 y un emisor nuevo puede preparar y difundir un reclamo distinto. El escenario verifica que antes del ACK hubo cero difusiones adicionales y después exactamente una.

## Iter2676

Corrección del fixture histórico 944 en proceso padre e hijo: misma transferencia nativa válida con tipo de token y destinatario canónicos. La regresión de caída en el límite RPC pasa nuevamente.

## Verificaciones y límites

Pruebas focalizadas de los escenarios 2672 y 944: PASS dos repeticiones. go vet SQLite: PASS. RPC controlado, no blockchain real. No se ha demostrado fencing atómico durante el intervalo entre journal y RPC frente a otros procesos ni certificación E2E. No hay modificación de código de producción. Suites generales diferidas.

## Siguiente tarea

Implementar y probar exclusión durable durante el envío RPC, especialmente competencia real de procesos y recuperación tras pérdida de ACK, luego finality/reorg, reservas v0 y contratos PX. Mantener la auditoría append-only.

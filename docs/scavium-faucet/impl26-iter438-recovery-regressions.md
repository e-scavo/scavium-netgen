# Implementación 26 — iteraciones internas 436–438

## Base y entrega

Base de verdad: ZIP completo 421 más los cambios acumulativos 422–435. Este documento acompaña un ZIP parcial acumulativo 421→438, no un reemplazo de repositorio completo. No aplicar junto a incrementales anteriores.

## Regresiones incorporadas

- 436: journal firmado no resuelto con reserva fuera de `sending`, rechazado antes de cualquier observación, sin broadcast, fence liberado.
- 437: claim `queued` con historial firmado resuelto; el preflight no puede declarar inventario limpio ni habilitar un segundo pago.
- 438: evidencia desprendida persiste al reabrir SQLite; dos preflights consecutivos no la borran ni retransmiten.

No se activó el preflight en producción. No se añadió ningún mecanismo de rebroadcast/requeue. Las pruebas utilizan conexiones en el mismo proceso de test y **no** demuestran concurrencia multiproceso.

## Verificación requerida antes de aplicar

```sh
go version
go test -count=1 ./... -timeout 300s
go test -race -count=1 ./... -timeout 300s
go build ./...
```

El entorno de autoría dispone de Go 1.23.2 y no puede descargar dependencias del módulo; las pruebas no fueron ejecutadas. No autorizar integración productiva hasta ejecutar, corregir y repetir la batería, más escenarios RPC/EVM reales.

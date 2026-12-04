# SCAVIUM Faucet - Incidente operativo de testing y correctivo 6488.11-6488.12

## Evidencia del usuario (2026-12-04)

- Versión de Faucet desplegada en VPS testing: 6488.9 (la 6488.10 sólo corrigió una CLI local).
- `reconciliation_fence` detenido: `generation=377`, `owner` vacío, `expires_at=1970-01-01T00:00:00Z`. Estado libre **después** de detener el servicio; no demuestra la causa de la expiración durante ejecución.
- `NTPSynchronized=yes`; servicio detenido manualmente por el operador.
- El journal presenta pérdida de lease en renovación durante la inspección inicial y tras postflight, seguida de reinicios. No implica que hubiera pagos duplicados, ni permite descartarlos sin auditoría de recibos.

## Correctivo 6488.11 - margen de lease de reconciliación

- La configuración productiva mantenía `LeaseTTL=3s`, mientras SQLite utiliza `_pragma=busy_timeout(5000)` (5s). La renovación se intenta cada `TTL/3` con presupuesto de `TTL/2`; una contención legítima puede exceder ambas ventanas y provocar fallo seguro repetido.
- Se utiliza `LeaseTTL=30s` para el callback **productivo** de recuperación, conservando el heartbeat, la generación, la propiedad, el vencimiento, la continuidad y las barreras de pago y RPC. Un lease realmente vencido **sigue siendo rechazado**.
- Esto corrige una discrepancia temporal plausible, pero NO confirma que fuera la única causa en la VPS. Deben observarse logs después de desplegar.

## Correctivo 6488.12 - rollback sin reactivar servicios previamente detenidos

- El migrador registra si el servicio estaba activo antes de la activación.
- Si la actualización falla y antes estaba detenido, restaura el ejecutable anterior y **mantiene el servicio detenido**. Si antes estaba activo, restaura su comportamiento previo de reiniciarlo.
- La SQLite jamás se restaura automáticamente; se verifica antes un `.backup` transaccional.

## Procedimiento para testing

1. Conservar el Faucet **detenido**, no borrar fences ni SQLite y no iniciar reclamos reales. Confirmar que no hay otro proceso utilizando la clave firmante.
2. Aplicar el correctivo `6488.11-6488.12` **en desarrollo sobre 6488.10**, compilar el Faucet actualizado: `go build -o bin/scavium-faucet ./cmd/scavium-faucet`.
3. Revisar `bash -n scripts/migrate-scavium-faucet-phase30.sh` y planificar con `--plan`. El binario nuevo es requerido; **no** reutilizar `bin/scavium-faucet` de 6488.9.
4. Después de un backup externo verificado, repetir el migrador conocido `--execute` sólo en testing. El nuevo script conserva el stop previo en rollback. Evitar aplicar candidatos nginx/env automáticamente.
5. Si termina PASS, observar durante un período supervisado el servicio y el journal del worker antes de cualquier reclamo. Si reaparece `reconciliation fence stale or expired`, **detener** el servicio, guardar logs y no modificar fences.
6. Verificar CAPTCHA real en navegador y un reclamo controlado **sólo después** de demostrar estabilidad del worker. La wallet descartable y su clave permanecen en el equipo del operador.

## Estado de aceptación

- Tests locales focalizados y compilación: PASS (detalles en `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6488.12.log`).
- Evidencia real de la VPS con el nuevo binario: **PENDIENTE**; este correctivo no prueba ni confirma reparación remota.
- `go test ./...`, race general, SQLite integral y E2E prolongados: **diferidos** según acuerdo.

# SCAVIUM Faucet — CORTE DE CHAT Y CONTINUIDAD — impl26 / iter113

## Corte y procedencia

- Fecha: 2026-11-14.
- Proyecto único: SCAVIUM Faucet, repositorio `scavium-netgen`.
- Implementación: **26**, invariable hasta completar pendientes.
- Último ZIP completo del usuario: `scavium-netgen-phaseX.impl26.iter112.zip`, ya incorpora 112.
- Entrega actual: **incremental 113 documental**, solo archivos `.md`, sin cambios de runtime.
- Próximo código: **incremental 114**.
- El número `11` usado en una entrega anterior fue un error reconocido: era `111`. No volver a reiniciar numeración.

## Evidencia de pruebas recibida

En el último mensaje el usuario mostró ejecución completa, secuencial y satisfactoria de:

```bash
go test -count=1 ./... -timeout 300s && go test -race -count=1 ./... -timeout 300s
```

Ambas suites terminaron sin `FAIL`; entre los paquetes validados: `internal/admin`, `app`, `chain`, `faucet`, `httpapi`, `store/sqlite`, `worker` y demás. Esto valida el estado iter112 **en el entorno del usuario**. No implica cobertura total, tests EVM reales, ni autorización de producción. No hay salida de build independiente en este turno.

## Correcciones de iter111 e iter112

- 111: fixtures admin de transición `queued`/`sending`; inicialización de servicio faucet; corrección de referencia `rpc` en test de reconciliación.
- 112: seis fallos SQLite resueltos: presupuesto de campaña y token inválido; idempotencia de monto; índice único de intento firmado sin resolver; transición admin de cola; expectativa de reservas atascadas. Causa de producción: parser de migraciones omitía DDL precedido de comentarios. Añadida migración reparadora `013_repair_single_unresolved_signed_attempt.sql`, que falla cerrada si hay múltiples pendientes.
- El usuario confirmó PASS normal + race tras aplicar 112.

## Riesgos abiertos (orden de prioridad)

1. **X.5 P0:** clasificación y resolución de `sending` abandonados sin doble pago; coordinación multiproceso/fencing/nonce; reorg posterior a confirmación y reconciliación real RPC.
2. **X.7:** autoridad on-chain continua, AccessControl, proxies y casos de firma contract-wallet, validación operativa.
3. **X.4:** flujo Wallet challenge/registro/campañas/invitaciones y auditoría atómica de punta a punta.
4. **X.6:** concordancia de OpenAPI, handlers, auth y tests.
5. **X.3:** catálogo SQLite, stores alternativos y snapshot.
6. **X.1–X.2:** aceptación admin/operación y matriz de requisitos.
7. **General:** build, integración, seguridad, smoke controlado y despliegue solo autorizado.

## Primera tarea del próximo chat

Leer el ZIP completo actualizado, documentos de corte y código real. Auditar el circuito X.5 de reservas abandonadas; proponer y ejecutar un bloque cerrado de diagnóstico, documentación operativa y tests de no retransmisión. **No implementar reencolado automático por ausencia de journal.** Entregar incremental **114** parcial. Mantener impl26 y evitar comandos Git hasta finalizarla.

## Archivos a leer obligatoriamente

- `docs/scavium-faucet/impl26-iter113-master-prompt.md`
- `docs/scavium-faucet/impl26-iter113-original-prompt-and-history.md`
- `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`
- `docs/scavium-faucet/phasex-extensions-roadmap.md`
- `docs/scavium-faucet/phasex7-onchain-authority.md`
- `cmd/scavium-faucet/.agent/rules.md` y `.agent/commands.md` (la regla posterior **sin Git** prevalece).
- `cmd/scavium-faucet/internal/store/sqlite/`, `internal/worker/`, `internal/chain/`, `internal/app/`.

## Aplicación

Aplicar el ZIP incremental 113 sobre el repositorio iter112 en **desarrollo**, preservando rutas. No modifica código ni esquemas. Guardar el ZIP completo resultante para el nuevo chat. El siguiente incremental de código será 114.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.

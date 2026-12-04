# SCAVIUM Faucet - PROXIMA TAREA Corte6488.12

1. Aplicar correctivo **6488.11-6488.12** sobre repo **6488.10**, compilar binario Faucet Go NUEVO; servicio de VPS sigue detenido.
2. Validar `bash -n` y plan de migración, backup SQLite y ausencia de otros emisores; ejecutar despliegue controlado SOLO en testing. Nueva política de rollback conserva el estado inicialmente detenido.
3. Comprobar `systemctl`, `/health`, `/ready`, y **journal estable de reconciliación**, especialmente `fence stale or expired`, sin presentar un PASS de smoke como aceptación prolongada del worker.
4. Si el problema persiste, detener servicio, registrar evidencia y corregir como 6488.13+, no liberar barreras ni alterar pagos.
5. Después, verificar CAPTCHA Turnstile navegador real, desafío firmado único, idempotencia, worker, watcher, recibo y finality EVM; reanudar PX5.2/PX5.4/PX6.1.
6. PX1 copia SQLite legado 069-101, PX5.1 infraestructura/roles, PX5.3 custodios, PX5.5 integrales diferidas, transversal contención sostenida pendientes. Prioridad cerrar hitos generales, hardening marginal después.

Reglas: tests focalizados, iteraciones reales, manifest SHA256, DIFF, auditoría append-only, tres docs de continuidad, no ejecutar suites integrales largas sin acuerdo, global histórico 82%/18% hasta recálculo auditado. La política estable `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` prevalece.

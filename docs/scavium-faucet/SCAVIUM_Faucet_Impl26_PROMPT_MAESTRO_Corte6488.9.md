# SCAVIUM Faucet Implementación 26 — PROMPT MAESTRO Corte6488.9

**Base del repositorio APLICADA y confirmada:** 6488.7. **Correctivo generado:** 6488.8–6488.9, aún no confirmado aplicado. **VPS testing:** despliegue del nuevo binario no aceptado; migrador hizo rollback y dejó el binario anterior activo. No confundir repo con VPS.

Prioridad: resolver despliegue y aceptación real sin debilitar signer locks, fences, pruebas canónicas ni invariantes SQLite; luego cerrar hitos funcionales PX1/PX5.1–PX5.5/PX6.1 y transversales. Hardening no bloqueante al final. Política vigente: `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. Suites integrales SQLite, `go test ./...`, race y E2E largos diferidas.

**Incidente:** después de corregir HOME, el migrador lanzó binario nuevo pero consultó HTTPS cuando la app aún no había anunciado listener, devolviendo 502 y rollback. Este corte incorpora espera acotada del `/health` local (90s) antes de smoke público. **No se ha probado que la demora sea la causa raíz**. Si vuelve a fallar, usar logs y estado del servicio para investigar RPC/recuperación sin ejecutar nuevas transacciones ni repetir deploy automáticamente.

No se modifica Go, SQL 001–101 ni dependencias. Global histórico 82%/18% sin recálculo; hitos generales 100%: 0. Aplicar sólo correctivo de scripts/documentación a repo 6488.7; VPS únicamente testing y con rollback activo. No avanzar a 6489 hasta aceptación inicial.

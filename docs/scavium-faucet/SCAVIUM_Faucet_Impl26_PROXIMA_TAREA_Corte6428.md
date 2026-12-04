# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6428

**Base aplicada confirmada: 6143; último generado: 6144–6428, todavía sin confirmar aplicado; próximo código: iteración 6429.** Si el usuario aplica 6428, construir `6429–N` desde esa base. Si no, construir `6144–N` desde 6143. Documentación del 6428 exclusivamente; código igual al 6427.

## Directiva vigente para próximas intervenciones

**Cerrar hitos funcionales generales primero; hardening marginal después.** Atender seguridad imprescindible y fallos críticos, pero no abrir otra secuencia indefinida de drift/casos límite que no desbloquee funcionalidades. Repetir ciclos de implementación, pruebas focalizadas y correcciones reales, avanzar sobre otros bloques autónomos al encontrar dependencias externas y mantener diferidas las suites integrales acordadas. Leer y respetar `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y PROMPT_MAESTRO Corte6428.

## Próximos trabajos autónomos ordenados (desde 6429)

1. **PX5.4 (prioritario):** completar un procedimiento operable de recuperación del worker con resultados de `recovery-inspect` y corroboración RPC. Definir explícitamente salidas ante recibo ausente, dudoso, fallido, no canónico y corroborado; integrar pasos de investigación y validación focal, **sin liberar fences ni rebroadcast automático**. Evaluar código faltante real antes de añadir más defensas marginales.
2. **PX5.2:** completar contratos proof-IP/captcha disponibles en la Web embebida y HTTPAPI, con límites de confianza proxy/XFF; consolidar un recorrido local E2E. **Flutter Web/Android no está en este repo**: marcar como dependencia externa y seguir con otros trabajos.
3. **PX1/PX5.1/PX5.3:** trabajar en cierre de integración y runbooks autónomos (ensayo SQLite upgrade/restore, despliegue proxy/firewall, custodios rotación) sin exigir infraestructura real como requisito previo para avanzar.
4. **PX6.1/PX5.5/transversal:** completar capacidades sintéticas necesarias para finality/reorg si desbloquean integraciones; mantener SQLite integral, `go test ./...`, race general y E2E prolongados **diferidos** y reservar contención/hardening no bloqueante para la fase posterior.

En cada avance incluir tabla por hito: estado anterior/actual, código faltante, integración faltante, requisito externo, validación pendiente, criterios objetivos de cierre. No asignar porcentajes individuales arbitrarios. Global histórico 82% / 18% (+0pp), X.5 no ponderado, cero hitos generales cerrados.

**Al terminar:** ZIP incremental acumulativo desde base aplicada confirmada, auditoría append-only, 3 documentos nuevos de continuidad, manifiesto SHA256, DIFF, CRC e inspección de reconstrucción; recomendar explícitamente APLICAR o NO APLICAR. **El 6428 recomienda APLICAR sólo para consolidar la continuidad documental antes del nuevo chat**, no como cierre funcional ni validación productiva.

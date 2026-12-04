# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6428

**Última base APLICADA confirmada: 6143. Último generado: 6144–6428, NO confirmado aplicado. Próxima iteración de código: 6429.** Esta revisión 6428 es SOLO documental; el código sigue idéntico al corte 6427. El ZIP 6144–6428 es acumulativo sobre 6143. Si el usuario confirma haber aplicado 6428, usar 6428 como nueva base y generar 6429–N; de lo contrario, conservar 6143 y generar 6144–N acumulativo. Nunca asumir una aplicación no confirmada.

## DIRECTIVA PRIORITARIA Y OBLIGATORIA — Cierre de hitos generales

**El objetivo actual es terminar capacidades funcionales completas, integrar módulos y cerrar pendientes generales**, con seguridad crítica intacta. **Postergar el hardening marginal y la búsqueda exhaustiva de casos límite no bloqueantes hasta después de cerrar hitos.** Esta directiva refleja un acuerdo explícito del usuario y prevalece sobre sugerencias antiguas de concentrarse indefinidamente en robustez. **Política permanente completa:** `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`.

1. En cada iteración identificar un entregable funcional verificable y sus dependencias, no sólo un control aislado. Continuar hacia el siguiente pendiente autónomo si el primero queda bloqueado externamente.
2. Corregir defectos graves o riesgos de pagos duplicados, nonce, fences, RPC inconsistente, privacidad/abuso o evidencia firmada que impidan un cierre seguro; no relajar controles existentes.
3. Mantener múltiples ciclos internos **reales** de código, revisión, pruebas focalizadas y corrección, informando qué se ejecutó y qué no. Diferir SQLite integral concluyente, `go test ./...`, race general y E2E prolongados según acuerdo. Pruebas reales de RPC, Flutter, custodios e infraestructura cuando convenga, nunca como excusa para detener implementaciones independientes.
4. Mantener numeración histórica, diff acumulativo desde la última base aplicada, migraciones SQL 001–101 intactas, auditoría append-only, SHA256, DIFF, tres documentos de continuidad y reconstrucción independiente del ZIP.
5. Informar para cada PX: qué se cerró, qué falta **de código**, qué falta **de integración**, qué depende **del usuario**, qué bloquea y cuál es el próximo trabajo autónomo. No llamar hito 100% cerrado sólo porque un preflight local pasó.
6. Conservar porcentajes históricos **82% global / 18% pendiente**, +0 puntos en 6428, PX5/X.5 sin ponderación independiente. No inventar porcentajes por hito.

## Situación al corte 6428

**Corte funcional más reciente: 6417–6427 (PX5.4).** `recovery-inspect` consulta opcionalmente RPC HTTP(S) de sólo lectura, contrasta recibos con el journal firmado y permite corroboración con dos endpoints. Divergencia de génesis/cadena/recibo rechazada; incluso con recibo corroborado la decisión sigue siendo revisión manual. **No** hay rebroadcast automático, liberación de fence ni failover de emisión. Ver guía `phasex-impl26-px54-recovery-rpc-observation-6427.md` y validaciones del corte 6427.

**Corte 6428:** sólo rectificación y ampliación de documentos de continuidad. No hay tests Go nuevos ni cambios productivos. Se conservaron los resultados focalizados PASS reportados hasta 6427, sin fingir nueva ejecución.

**Priorización siguiente (desde 6429):** PX5.4 procedimiento de recuperación del worker y decisiones de operador sin rebroadcast ambiguo; PX5.2 integración proof-IP/captcha del faucet Web existente; otros pendientes autónomos PX1, PX5.1 y PX5.3 cuando no requieran entorno real. Flutter Web/Android no existe en este repositorio. Validaciones reales de RPC/EVM, SQLite, red y custodios diferidas; PX5.5 integrales diferidas. PX6.1 reorg/finality real pendiente. Ningún hito general 100% cerrado.

**Recomendación de este corte documental: APLICAR 6144–6428 directamente sobre 6143 y, una vez confirmada su aplicación, iniciar un nuevo chat con documentos Corte6428 y el ZIP completo actualizado.** No aplicar previamente 6427 por separado.

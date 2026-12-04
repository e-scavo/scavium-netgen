# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6376

**Base aplicada 6143, ultimo generado 6144-6376 (no confirmado aplicado), proxima iteracion 6377; diferencial siguiente 6144-N desde 6143**. Preservar todos los cortes historicos y auditoria append-only, tres documentos, manifiesto, DIFF y reconstruccion independiente.

## Prioridades de cierre funcional

1. **PX5.2**: terminar capacidades restantes del flujo Web/servicio y adapters accesibles en el repositorio; pruebas locales HTTP+SQLite de challenge/claim con captcha/proof-IP/proxy confiable donde corresponda. Flutter Web/Android no existe en este ZIP; no simular su implementacion con HTML o afirmar completitud sin el proyecto Flutter.
2. **PX5.4/PX6.1**: habilitar escenarios reproducibles de caida/failover del RPC operativo (no confundir ensayo de solo lectura con failover verdadero del sender/watcher); integrar una prueba focal local con las rutas existentes de reconciliacion/finality. EVM real y reorg real se difieren hasta ventana del usuario.
3. **PX1/PX5.1/PX5.3**: herramientas operativas de ensayo disponibles desde 6339/6351; validar contra SQLite real, proxy/firewall y custodios independientes en momento oportuno, sin bloquear otros trabajos.
4. Evitar endurecimientos SQLite marginales que no bloqueen capacidades funcionales.

**Pruebas diferidas**: SQLite integral concluyente, suite general `go test ./...`, race general y E2E largos. No declarar pruebas sobre Flutter, EVM, dispositivos, navegadores o despliegue reales. Global historico 82%, restante 18% (+0pp), X.5 sin denominador ponderado. Cero hitos generales completos. **NO APLICAR TODAVIA** si aun quedan capacidades independientes antes de pedir pruebas locales.

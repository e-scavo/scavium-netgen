# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6365

**Ultima base aplicada 6143, generado 6144-6365 sin confirmacion de aplicacion, proxima iteracion 6366.** Continuar diferencial acumulativo 6144-N desde 6143. Mantener cortes anteriores, auditoria append-only, manifest, diff, hashes y reconstruccion exacta.

## Orden funcional de trabajo

1. **PX5.2:** completar adapters faltantes de navegadores/moviles, prueba de desafio y propiedad con servicio HTTP/SQLite real en un E2E focal local, revisar proof-IP/captcha/riesgo sin alterar frontera de confianza proxy. Flutter real y E2E extensos diferidos hasta disponibilidad del usuario. El Web EIP-1193 funcional del corte6365 es un subbloque, no el hito completo.
2. **PX5.4/PX6.1:** integrar ensayo RPC con herramientas de recuperacion/finality existentes en modo observacion y salida verificable. Probar RPC real, reorg/finality y failover en la ventana futura del usuario. La herramienta actual solo mide observaciones HTTP sintenticas y NO asegura consenso.
3. **PX1/PX5.1/PX5.3:** herramientas de ensayo/validacion operativa disponibles 6339/6351; esperar copias SQLite y despliegue/custodios reales cuando el usuario decida, sin bloqueo del resto.
4. **Transversal:** no retomar hardening SQLite marginal hasta que se cierren capacidades funcionales o haya fallos bloqueantes.

**Pruebas diferidas por acuerdo:** SQLite integral concluyente, `go test ./...`, race general y E2E largos. No declarar hardware, servidor EVM ni navegador real validado. Global 82%/18% (+0pp). X.5 no ponderado. Cero hitos generales 100%. **NO APLICAR TODAVIA** y seguir acumulando.

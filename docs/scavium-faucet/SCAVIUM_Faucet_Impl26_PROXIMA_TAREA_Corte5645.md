# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5645

**Ultima base efectivamente aplicada: 5580. Ultimo corte generado: 5645. Proxima iteracion: 5646.** El ZIP `scavium-netgen-phaseX.impl26.iter5581-5645.zip` es acumulativo frente a 5580 y contiene los cortes NO aplicados 5591, 5605, 5620 y 5630. **NO APLICAR TODAVIA.**

**Proxima iteracion: 5646.** Priorizar nuevos defectos comprobables en claims/reconciliacion, finality interna y contratos Wallet/backend; no prolongar solo micro-hardening sin cerrar funcionalidades. Verificar presupuesto/cooldown/proof/rate-limits con pruebas RED/GREEN; si hay bloqueos por Flutter/EVM/infra, documentarlos y continuar tareas independientes. No ejecutar SQLite integral ni race general, que realiza el usuario.

## Hitos y porcentaje

- PX1: pendiente snapshot historico original/aceptacion.
- PX5.1: pendiente despliegue real proxy/firewall/XFF/roles.
- PX5.2: backend cooldown por aprobacion, integridad y duracion corregido; pendiente Flutter Wallet completo y aceptacion end-to-end con captcha/risk/campanas/Wallet proof/IP.
- PX5.3: custodia, rotacion Ed25519 y aprobacion independiente operativas pendientes.
- PX5.4/PX6.1: nodo RPC EVM externo, finality y reorg pendientes.
- PX5.5: SQLite integral concluyente, race general y E2E prolongados locales diferidos.

**Historico global 82% implementado/18% pendiente (+0 pp respecto a 5630); X.5, por hito y % funcional independientes sin ponderacion historica defendible. Ningun hito general nuevo cerrado.**

**Politica de pruebas:** solo focales, vet sin tests y build Go 1.23.2 offline: `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOMODCACHE=/mnt/data/impl26-5581-work/deps` como referencia. Suites SQLite integral, race general y E2E largos diferidas por acuerdo, ejecutadas por usuario localmente. Sin validacion de Flutter, RPC EVM, proxy/firewall en produccion ni controles externos Ed25519. Mantener el fallback de seguridad, XFF restringido y la prohibicion de revocacion ordinaria de tokens verificados.

**Integridad heredada 5580:** siete hashes de tests en manifiesto 5580 discordantes con los bytes del ZIP original, mas un log 5580 restaurado desde adjunto valido. No sustituir pruebas historicas sin evidencia. Los manifiestos historicos 5591, 5605, 5620 y 5630 no deben compararse con ficheros productivos evolucionados; usar MANIFEST_Corte5645 para este corte. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` append-only (nunca insertar datos al principio). ZIP futuro siempre contra 5580 hasta confirmacion explicita del usuario.

**Packaging:** generar ZIP `scavium-netgen-phaseX.impl26.iter5581-N.zip` sobre 5580 (no diff desde 5645), preservar todos los cortes 5591 a 5645, auditoria byte-prefix, tres documentos N, validaciones, manifiesto SHA256, comprobar CRC e integridad antes de enlace.

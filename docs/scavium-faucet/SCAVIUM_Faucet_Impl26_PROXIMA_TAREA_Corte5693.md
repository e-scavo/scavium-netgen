# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5693

**Ultima base efectivamente APLICADA: 5580. Ultima GENERADA: 5693. Pendiente acumulativo: 5581-5693. Proxima iteracion: 5694. NO APLICAR TODAVIA.** Los incrementales 5581-5683 todavia no fueron aplicados, se incluyen todos en el diferencial final. Go 1.23.2 offline con cache v2. SQL integral/race/E2E prolongado son validaciones locales diferidas.

## Prioridades concretas

1. Revisar atomicidad y procedencia temporal en claims/reconciliacion y runtime, identificando siguientes fallos transversales con pruebas focalizadas reales. El lector de aprobaciones ahora valida todo su alcance. Evaluar coste para direcciones con historia muy grande y opciones de indice/validacion que NO debiliten fail-closed, sin correr benchmark integral no acordado.
2. Continuar contratos Wallet/backend: admision, un solo uso, idempotencia, captcha, modo operativo y cambios de politica; comprobar memoria/SQLite/HTTP con pruebas focales, sin considerar el GC in-memory como un rate limiter durable de challenges ni como garantia multiproceso.
3. Ampliar cierre funcional sobre componentes independientes, sin proliferar tests marginales. Mantener las rutas de seguridad existentes y el fallback historico. Evitar alterar la confianza XFF/proxy sin topologia real.
4. Los pendientes PX1 snapshots originales, PX5.1 operacion proxy/firewall/XFF/roles, PX5.3 custodia/rotacion/aprobacion independiente Ed25519, PX5.4/PX6.1 RPC EVM/reorg/finality, PX5.2 Flutter Wallet completo son dependencias externas o decisiones operativas; documentar y seguir con pendientes independientes.
5. PX5.5: SQLite integral concluyente, race general y E2E prolongados permanecen DIFERIDOS para el usuario. No ejecutarlos ni usarlos como bloqueo para nuevas tareas focales.

## Validaciones e integridad

- RED real y GREEN de lectura de cooldown SQLite contra timestamp antiguo no RFC3339 reconocido por SQLite; escritor atomico rechaza sin reservar idempotencia; regresiones de tiempos y token PASS.
- RED real y GREEN de liberacion de challenges Wallet en memoria; prueba firma Ethereum, consumo unico, replay y rollback reloj PASS.
- Regresion focal -count=2 en 3 paquetes: 156 ejecuciones principales, 8 subpruebas PASS; `go vet -tests=false` de 8 paquetes PASS y build Faucet completo PASS. No race, no SQLite integral ni E2E.
- Global historico 82%/18% (+0pp). X.5 y porcentajes por hito/funcional separados sin ponderacion verificable. Sin hito general nuevo cerrado.
- Entrega siguiente `scavium-netgen-phaseX.impl26.iter5581-N.zip` calculada contra ZIP 5580, conservar auditoria append-only, tres documentos exactos, log y SHA256 final. Revisar anomalía histórica de siete hashes en 5580 sin restauracion especulativa. Recomendar aplicacion solo con cierre funcional suficiente.

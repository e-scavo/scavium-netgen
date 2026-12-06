# PRÓXIMA TAREA — Impl26 después de 6512

1. Continuar desde 6512 acumulado, con 6500 como **última base aplicada**, numeración principal **6513**. Entregar siguiente ZIP con 6501–651N completos sobre 6500.
2. Priorizar tareas que acerquen aceptación real (no más rondas marginales de frontend): preparar paquete de despliegue PX5.2 y requisitos operativos claros. **Antes de instalar en TESTNET** el operador aplica acumulativo en DEV, corre focales y `make clean && make build`; Phase30 `--plan`, respaldo, rollback y checks de hash/HTTP 401.
3. PX1: ejecutar sobre copia históricamente representativa, creada por SQLite `.backup`, sin WAL/SHM, para verificar migración y restauración. PX5.1: ejecutar sonda externa no privilegiada, separar de VPS. PX5.2: validar navegador Wallet/CAPTCHA/historial/elegibilidad y reconciliar la transacción existente sin nuevo pago.
4. Continuar PX5.3 (custodios), PX5.4 (failover real) y PX6.1 (nodos RPC realmente independientes/finalidad) cuando haya condiciones; no confundir simulación con aceptación operativa. Suites generales/race diferidas.
5. Mantener auditoría append-only, 3 documentos de continuidad, matriz, hashes e integridad ZIP; global 82% histórico / 18% restante, X.5 sin recálculo inventado.

**Aplicación actual:** no mandataria; continuar acumulando. **Despliegue TESTNET:** no autorizado por este corte.

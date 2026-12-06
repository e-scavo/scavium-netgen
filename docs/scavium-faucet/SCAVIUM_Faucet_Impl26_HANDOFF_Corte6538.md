# SCAVIUM Faucet — HANDOFF operativo Impl26 / PhaseX — Corte 6538

## Bases y evidencia no simulada (2026-12-06)

- **DEV confirmado por operador:** ZIP completo 6528.1 aplicado; runner 6525–6528 PASS ×2. **TESTNET:** binario 6524 desplegado por Phase30 con backup/smoke PASS, tres credenciales de roles 6525 activadas y autentificadas, servicio active y health/ready PASS. No se regeneran tokens ni se solicita su contenido. Consulta histórica web real en TESTNET aceptada. MetaMask no conectado porque todavía faltaba registrar red SCAVIUM Testnet.
- **ZIP generado nuevo:** iter6529–6538 acumulativo diferencial sobre **DEV 6528.1**, formado por los archivos 6529–6533 entregados antes más 6534–6538; **NO aplicado todavía** por el operador. Próxima iteración principal **6539**.
- **PX5.1:** identidad y separación de roles aceptadas en TESTNET y en Go httptest. Mutación POST no se probó en vivo deliberadamente. Queda confirmación organizativa de custodia diferenciada de tokens operator/viewer en bóveda.

## Iteraciones nuevas 6534–6538

- **6534, PX5.4:** `preflight_px54_quiet_6534.py`, usa exclusivamente copia SQLite offline; bloquea evidencia de quiescencia ante reclamos no terminales, pausados sin revisión, firmas sin resolver, broadcast barrier o fence no liberado; pruebas de cada estado.
- **6535, PX5.4:** `verify_px54_failover_evidence_6535.py`, une preflight de ambas copias, comparación durable 6532, SHA256 anti-cambio y opción de evidencia JSON privada exclusiva. No emite datos de las filas ni consulta RPC. Pruebas adversariales.
- **6536, PX6.1:** el comprobador QBFT reconsulta ancla histórica y bloque común en ambos RPC al final; rechaza un reorg entre lecturas, conserva pruebas de pago nativo y recibo sin escrituras. Mock local reorg cambiante y tests focales.
- **6537, PX1:** el verificador de identidad exige `requests` y `transactions` en el esquema inicial, sin exigir tablas de migraciones posteriores; cierre correcto de la conexión SQLite si falla la comprobación. Pruebas negativas con SQLite ajena al Faucet.
- **6538, PX5.4/QA:** excepción opcional **explícita** `--allow-fence-generation-advance` para incrementos monotónicos del único fence **liberado**, con esquema exacto y cero diferencias en otras tablas; por defecto el comparador sigue siendo estricto. Runner focal 6534–6538 x2, documentos/ZIP/auditoría consolidados.

## QA observada

- Nuevo runner `scripts/check-impl26-functional-6534-6538.sh`: **PASS terminal ×2**, 52 tests Python en cada pasada (PX5.4 19, PX6.1 14, PX1 19), `py_compile` y `bash -n` PASS.
- Go `httpapi` / `admin` pruebas de matriz de roles: PASS; Go mantenimiento sqlite-upgrade pruebas de migraciones seleccionadas: PASS. No suite integral, race, VPS, RPC remotos, pagos, reinicios ni DB productiva.
- Todos los resultados locales verifican herramientas de aceptación offline; **no** satisfacen por sí solos evidencia operativa pendiente.

## Pendientes que realmente bloquean cierres

- **PX1:** obtener copia histórica LEGADA SQLite consistente, contar migraciones de origen y ejecutar ensayo real offline.
- **PX5.1:** corroborar custodia segregada de roles en bóveda y responsables sin revelar credenciales.
- **PX5.2:** dar de alta red SCAVIUM Testnet en MetaMask y comprobar conexión sin solicitar pago.
- **PX5.3:** custodios/hardware realmente independientes.
- **PX5.4:** los dos `paused` históricos requieren revisión humana. Preparar y aprobar failover real con backup, fuente dual RPC, capturas consistentes y evidencia sender. **No iniciar failover solo por disponer del script**.
- **PX5.5:** integral y race acordadas como diferidas.
- **PX6.1:** dos RPC de operadores realmente distintos y política/evidencia de finalidad QBFT; relectura canónica no basta para demostrarlo.

## Estado y decisión

**0 hitos generales nuevos cerrados en 6534–6538. Global histórico 82% / pendiente 18%; PX X.5 no recalculado.** Recomendar aplicar 6529–6538 **una sola vez en DEV** antes de iniciar las aceptaciones offline reales, ejecutando runner nuevo y el acumulado 6529–6533 si corresponde; no desplegar en TESTNET porque no hay cambios de binario productivo. Mantener numeración y protocolo en 6539.

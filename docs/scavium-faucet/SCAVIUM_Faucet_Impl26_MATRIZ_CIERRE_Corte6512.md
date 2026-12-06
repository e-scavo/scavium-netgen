# Matriz de cierre general — Implementación 26, corte6512

**Base aplicada DEV: 6500. Generado acumulativo: 6501–6512 (no aplicado). Último binario TESTNET confirmado: 6488.24.**

| Hito | Capacidad y evidencia | Bloqueo para cierre general |
| --- | --- | --- |
| PX1 | 6510 fuente SQLite offline consistente: WAL/SHM denegados, `quick_check` PASS, pruebas de corrupción y restauración simulada | Aceptar copia legada histórica REAL y rollback verificado |
| PX5.1 | 6489/6499 sonda externa; 6512 smoke admin anónimo 401 integrado al migrador con rollback | Aceptar desde red externa no privilegiada firewall, roles, XFF y proxy |
| PX5.2 | Pago 1 SCAV SQLite/RPC/API real PASS en 6488.24; 6501–6509 UX e idempotencia; 6511 integridad exacta del binario Phase30 | DEV acumulativo aplicado, despliegue TESTNET, navegador Wallet/manual/CAPTCHA/historial y elegibilidad reales, sin pago nuevo |
| PX5.3 | 6495 prueba criptográfica dual custodia con firmas desde archivos PASS | Custodios/hardware real, rotación y revocación verificadas |
| PX5.4 | Reinicio systemd real PASS; watcher failover simulado PASS | Failover operacional controlado, sin rebroadcast |
| PX5.5 | Builds / pruebas focales en DEV y scripts PASS | Suites integrales/race diferidas |
| PX6.1 | Pago confirmado canónico y observación sintética QBFT PASS | Segundo RPC con operador independiente y evidencia QBFT/finalidad real |

**Hitos generales nuevos cerrados: 0. Progreso histórico 82% completo / 18% pendiente. PX X.5 no cuantificado por falta de denominador ponderado.**

# Implementación 26 — Matriz de cierre general, corte 6495 (2026-12-06)

**Bases:** DEV 6488.29 confirmado aplicado con build/runner PASS. 6489–6491 y 6492–6495 generados, NO confirmados aplicados. ZIP actual contiene **todo 6489–6495** sobre DEV 6488.29. En TESTNET última evidencia de binario 6488.24; pago existente 1 SCAV SQLite/RPC/API `confirmed`, receipt status 1, dos cuarentenas y cero firmados pendientes. No se hicieron nuevas operaciones sobre TESTNET.

| Hito | Capacidad validada / avances | Criterios pendientes para cierre general |
| --- | --- | --- |
| PX1 | 6491 orquestador de ensayo sobre copia legada, pruebas de contrato PASS; existen CLI de migración/restore | copia legada representativa en operator DEV, upgrade y restore reales 069+, cotejar datos y auditoría con el operador |
| PX5.1 | 6489 aceptación HTTPS read-only (chain, cabeceras, admin GET anónimo) PASS sintético | acceso externo, firewall y proxy XFF, HTTPS real y permisos con credenciales del operador |
| PX5.2 | TESTNET .24: pago/tx individual reales PASS; .29 historial/polling en DEV PASS; 6490 elegibilidad HTTP; **6492 aislamiento de historial/estado**, **6493 claves UUID seguras**, **6494 exclusión de POST simultáneo**, pruebas JS PASS x2 | aplicar .29+6495 en DEV y desplegar Phase30 cuando corresponda; comprobar historia real, Wallet/browser y CAPTCHA, Flutter externo, UX real |
| PX5.3 | CLI dual custodio existente; **6495 acepta pruebas Ed25519 por archivos regulares sin exponer firmas en argv**, prueba criptográfica Go x2 PASS | dos custodios/hardware reales, autoridad promovida y llave retirada, revisión independiente y aceptación operacional del usuario |
| PX5.4 | reinicio systemd real PASS en TESTNET .24; ensayo watcher con RPC simulado .29 PASS | failover supervisado con corte de primario, estado durable y ausencia de reenvío en VPS |
| PX5.5 | suites focalizadas locales PASS | pruebas integrales, race, E2E larga y carga, diferidas por acuerdo |
| PX6.1 | recibo real y bloque canónico PASS; .25 herramienta estricta de RPC doble | dos nodos/operadores independientes, QBFT validator finality, criterios de reorg y aceptación real |
| Transversal | auditoría append-only, protocolos de continuidad, manifiesto SHA y rollback Phase30 existente | cierre documental, matrices y supervisión operativa multi-hito |

**Cierres generales nuevos: 0.** Cuatro capacidades implementadas y validadas localmente, sin atribuirles aceptación externa. **Global histórico 82% cumplido y 18% pendiente. PX X.5 sin denominador ponderado auditado, no se emite porcentaje fabricado.**

**Decisión:** recomendar aplicar 6489–6495 en DEV sobre **6488.29**, porque ahora hay código productivo web y un comando de mantenimiento Go nuevo. Ejecución focal `bash scripts/check-impl26-functional-6492-6495.sh` y build; no se necesita TESTNET inmediato ni reclamo nuevo.

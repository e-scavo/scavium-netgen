# SCAVIUM Faucet Impl26 — Matriz de cierre — Corte 6533

**Base real confirmada por el operador (6 diciembre 2026):** DEV 6528.1 con runner 6525–6528 PASS x2; TESTNET binario 6524, configuración de roles 6525 activada. La nueva entrega 6529–6533 no fue aplicada ni ejecutada en VPS. Global histórico 82% completo / 18% pendiente; el valor X.5 no tiene ponderación publicada.

| Hito | Criterios verificados | Pendiente real | Dictamen |
| --- | --- | --- | --- |
| PX5.1 | HSTS/firewall/XFF/aislamiento y 401 anónimo previamente aceptados. Activación 3 roles `ACTIVE_VERIFIED`, plan/prepare PASS, aceptación read-only independiente `PASS`, admin/operator/viewer `AUTHENTICATED`, servicio `active`, health/ready PASS; matriz router Go de denegaciones PASS en DEV | Registrar confirmación de custodia separada en bóveda y responsable; autorización POST **no** ejercida en servicio vivo por decisión de seguridad | **Separación funcional de identidades aceptada; cierre organizativo pendiente** |
| PX5.2 | Pago histórico, API HTTPS y navegación de consulta histórica/ historial/«Check this claim» aceptados en TESTNET 6524; CAPTCHA visual correcto | Agregar red SCAVIUM Testnet a MetaMask y verificar conexión sin transferir; restantes criterios interactivos según matriz previa | Parcial |
| PX1 | Ensayo Go de migración sobre copia y restore; NUEVO 6530–6531 compara campos de identidad y BLOB firmado fila por fila, no sólo conteos; tests positivos/negativos PASS | Copia SQLite legada consistente auténtica, ensayo de upgrade/restore y evaluación del resultado sobre datos reales, autorización de cambios productivos | Parcial, sin DB real |
| PX5.3 | Software focal previo | Custodios/hardware realmente separados, evidencia del operador | Pendiente |
| PX5.4 | Reinicio real systemd aceptado. NUEVO 6532: comparación exacta de tablas durables entre dos copias SQLite offline para ventana silenciosa | Failover supervisado y prueba de ausencia de rebroadcast, captura real pre/post, evidencias RPC | Parcial |
| PX5.5 | Builds y focales de DEV PASS | Pruebas integrales y race diferidas por acuerdo | Diferido |
| PX6.1 | Dual RPC sintético: bloque, validadores, receipt; NUEVO 6533 añade transacción nativa, destinatario y wei exactos en ambos RPC | Dos operadores de RPC **realmente independientes**, observación dual real, evidencia externa de independencia/finalidad QBFT. Etiquetas no bastan | Parcial |

**Cierres generales adicionales documentables en este corte:** 0; **subcriterio PX5.1 de separación de identidades: cerrado operativamente**. No subir porcentaje global sin pesos auditados ni declarar PASS de failover/finalidad por mocks.

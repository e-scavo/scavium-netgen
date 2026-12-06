# Matriz de cierre - Implementacion 26 / corte 6520

| Hito | Evidencia previa valida (operador) | Aporte nuevo 6519-6520 | Condicion para cierre general |
| --- | --- | --- | --- |
| PX1 | Herramientas ensayo/restore sobre copia; simulaciones PASS | Sin cambio | Copia SQLite legada consistente + rehearsal/rollback operacional |
| PX5.1 | HTTPS/HSTS, firewall, XFF, servicio loopback y admin auth PASS en TESTNET 6518 | GET whoami autenticado + comprobador seguro, testeados LOCAL | Decision sobre roles separados/admin-only; aceptar identidades reales si forman parte del alcance, sin mutaciones |
| PX5.2 | Pago historico 1 SCAV, historia y Phase30 6518 PASS | Sin cambio | Wallet/CAPTCHA/manual y reconciliacion reales en navegador, sin POST de pago adicional si no es necesario |
| PX5.3 | Firmas software independientes en fixtures | Sin cambio | Dos custodios independientes reales/hardware y aceptacion operativa |
| PX5.4 | Reinicio systemd real PASS | Sin cambio | Failover supervisado y no rebroadcast |
| PX5.5 | Builds/focales PASS | Tests focales 6519-6520 PASS | Suites integrales/race diferidas por acuerdo |
| PX6.1 | Recibo canonico historico PASS | Sin cambio | Segundo proveedor/operador RPC y prueba de criterio QBFT/finalidad |

**Hitos generales nuevos cerrados:** 0. **Global historico:** 82% / 18%. **X.5:** no recalculado sin ponderacion auditada. No asumir evidencia TESTNET posterior a 6518.

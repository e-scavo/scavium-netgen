# Matriz de cierre — SCAVIUM Faucet Impl26 — Corte 6524

| Hito | Evidencia operativa previa | Aporte local nuevo 6519–6524 | Para cerrar realmente |
| --- | --- | --- | --- |
| PX1 | CLI rehearsal/restore y fixtures | Sin nuevo DB real | Migración+restauración sobre copia SQLite histórica legada consistente, con pruebas reales y preservación de origen |
| PX5.1 | HSTS/HTTPS/firewall/XFF/loopback y administrador PASS TESTNET 6518 | GET whoami y comprobador de roles 6519–6520, PASS local | Decidir alcance admin-only o roles separados; aceptar identidades reales si corresponde en TESTNET 6519+ |
| PX5.2 | Pago 1 SCAV, SQLite+RPC+API/status/history/Phase30 PASS TESTNET 6518 | Nueva lectura de claim desde navegador/sesión nueva e historial, con aislamiento y pruebas PASS local | Deploy 6524 + aceptación navegador real Wallet/CAPTCHA/manual y verificación de reclamo histórico sin otro pago |
| PX5.3 | Pruebas software de firma independientes | Sin cambio | Dos custodios independientes/hardware y evidencia operativa |
| PX5.4 | Reinicio systemd real PASS | Sin cambio | Failover supervisado y prueba de no rebroadcast |
| PX5.5 | Focales históricos y builds PASS | Focales x2 nuevos PASS | Integrales/race diferidas por acuerdo, no declarar ejecutadas |
| PX6.1 | Ancla y recibo histórico en RPC previo; QBFT fixture de dos RPC | Recibo EVM histórico exigido en **ambos** RPC, fixture falso rechazado | Dos proveedores de operadores independientes, reconciliación RPC real, y criterio de finalidad QBFT documentado |

**Hitos generales nuevos cerrados**: 0. **Global histórico**: 82% completo / 18% pendiente. **PX X.5**: no se calcula un porcentaje nuevo sin matriz ponderada verificable. Este corte aporta funcionalidad local, no aceptación remota.

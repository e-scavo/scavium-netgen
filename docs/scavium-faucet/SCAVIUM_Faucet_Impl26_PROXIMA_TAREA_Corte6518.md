# PROXIMA TAREA - SCAVIUM Faucet Impl26 tras corte 6518

1. Aplicar **incremental 6516-6518 directamente sobre DEV 6515.1**. No re-aplicar 6515 ni sus deltas sobre esta base.
2. Ejecutar `bash scripts/check-impl26-functional-6516-6518.sh` y `make clean && make build` en DEV. No suite integral/race por acuerdo.
3. Antes del despliegue preparar `--plan` de Phase30, con expectativas independientes del pago historico, `SMOKE_WEB_ASSET_CHECK=yes`, verificaciones admin autenticadas y anonimas, conservacion del env y nginx productivos y backup obligatorio. Ver `SCAVIUM_Faucet_Impl26_ACEPTACION_OPERATIVA_Corte6518.md`. Revisar rutas y rollback antes de ejecutar.
4. Solo despues del plan aprobado, el operador decide `--execute`; no desplegar ni enviar fondos desde la implementacion local. Post-despliegue comprobar historial, detalle, version del JS publico, SQLite+RPC read-only y frontera publica desde red externa. Prueba en navegador real Wallet/CAPTCHA requiere aprobacion explicita del operador si implicase nuevo POST/pago.
5. Si un smoke falla, detener aceptacion, conservar logs y backup; el migrador puede restaurar el binario, pero **no** realiza rollback automatico de SQLite.
6. Si un hito externo queda bloqueado, continuar trabajos independientes desde 6519 en adelante, con protecciones criticas y tests focales. No declarar cierre general sin evidencia externa. Suites integrales/race siguen diferidas.
7. Conservar protocolo ZIP incremental acumulativo desde la ultima base efectivamente aplicada, auditoria estatica append-only y tres documentos de continuidad obligatorios. Global 82% historico / 18% pendiente; PX X.5 sin denominador auditado.

# PROXIMA TAREA - SCAVIUM Faucet Impl26 tras corte6515.1

1. El operador aplica **solo el delta 6515.1 sobre 6515 en DEV**. El ZIP no reemplaza binarios, migrador, configuracion o SQLite; solo tests focales y documentos de continuidad.
2. Ejecuta `bash scripts/check-impl26-px1-6515.1.sh` y confirma PASS. Si quiere comprobar ambos runners originalmente fallidos, ejecuta `bash scripts/check-impl26-functional-6505-6509.sh` y `bash scripts/check-impl26-functional-6513-6515.sh`. No requiere otro `make build` por este delta.
3. Si alguna prueba focal continua fallando, trabajar con subiteraciones 6515.2+ antes de avanzar. Si pasa, ultima base aplicada DEV pasa a 6515.1 y proxima iteracion **6516**. Mantener el ZIP acumulativo desde la base realmente aplicada.
4. Priorizar aceptacion operacional PX5.2 en TESTNET con plan Phase30, respaldo, rollback y pago historico **sin transferencias nuevas**, incluyendo verificacion de navegador y red externa. No desplegar automaticamente en este correctivo.
5. En paralelo continuar PX1 con copia historica real via `.backup`, PX5.1 con red externa, PX5.3 custodia, PX5.4 failover supervisado y PX6.1 nodos independientes/finalidad. Integrales/race diferidas por acuerdo.
6. Auditoria estatica append-only, historial y tres documentos de continuidad obligatorios. Global 82% historico / 18% pendiente, PX X.5 sin ponderacion suficiente; no declarar cierre general por la correccion del fixture.

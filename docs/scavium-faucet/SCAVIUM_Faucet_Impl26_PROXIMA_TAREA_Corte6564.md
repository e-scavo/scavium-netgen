# Próxima tarea — tras aceptar Faucet 6564 DEV

1. Operador aplica incremental 6564 sobre su ZIP completo 6563.1 y ejecuta `check-impl26-functional-6564.sh`; remite salida y ZIP completo.
2. Wallet Phase10 impl19+ actualiza parseo de `deposit_policy` y consume `GET /api/v1/campaigns/compatibility` para par token/campaña. Revisa red/destino/TTL antes de transferencia, transporta `policy_revision` y `policy_expires_at` en POST de depósito.
3. Desplegar Faucet 6564 supervisado vía Phase30 con backup y smoke, si DEV PASS y autorización de despliegue. TESTNET por ahora permanece 6563.
4. Aceptación lecturas con owner real y segundo owner (404), sin modificar `sctest1-pilot-1`.
5. Planificar financiación 2 SCTEST1 y SCV explícitamente autorizada; después activar y probar dos reclamos separados.
6. Si reaparece Wallet HTTP 503, usar request_id y diagnósticos sanitizados de 6563, sin culpar al cliente automáticamente.

No crear incremental nuevo salvo defecto confirmado.

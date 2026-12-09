# Próxima tarea después de 6563 — aceptación financiera TESTNET

1. Operador aplica incremental sobre DEV 6562.1 sin alterar Go sellado; ejecuta `scripts/check-impl26-functional-6563.sh` y `verify_impl26_delivery_6563.py --check-cut-6563`, log y salida 0.
2. Con DEV PASS, preparar Phase30 --plan + backup SQLite y rollback. Activar binario 6563 solo tras confirmación explícita de despliegue. TESTNET actualmente 6562 y campaña deshabilitada.
3. Wallet impl17.1 reintenta GET de financiación con **nuevo challenge**, solo lectura. En 503 recoger request_id y registrar metadatos sanitizados de `wallet proof storage diagnostic 6560` en el journal sin URLs ni secretos.
4. Aceptación negativa: otra cuenta firma su challenge y ejecuta GET funding de campaña ajena; resultado esperado 404, sin cambios de balances ni campaña. Un 401 por challenge inválido no prueba aislamiento por owner.
5. Ejecutar `scripts/impl26/inspect_distributor_6563_readonly.py --expected-sha256 <SHA256 realmente desplegado>` en VPS root. Confirmar dirección, cadena, SCTEST1, SCV y balances independientes. Nunca copiar token admin a terminal/log.
6. Preparar financiación piloto max 2 SCTEST1 y reserva SCV estimada según precio de gas real y política de reserva. No transferir, acreditar, activar ni reclamar hasta autorización posterior independiente.

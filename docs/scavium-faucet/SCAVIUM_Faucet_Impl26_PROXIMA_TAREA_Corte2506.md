# Proxima tarea — iteracion 2507
1. Inspeccionar invariantes de unicidad de hash entre claims en SQLite Store.Ack y journal signed_transaction_attempts.
2. Diseñar prueba multiproceso que persista dos claims con mismo hash; comprobar rechazo atomico y no requeue.
3. Extender a reinicio/reconciliacion y SIGKILL en frontera ACK; corregir codigo de produccion solo si evidencia defecto.
4. Avanzar matriz de 46 contratos y testigos offline; correr suites segmentadas y registrar tiempos.
5. Actualizar auditoria append-only y empaquetar acumulativo desde 2404; no ejecutar fondos reales ni pedir aplicacion antes de cierre.

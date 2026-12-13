# SCAVIUM Faucet — Implementación 26 — Prompt de continuidad — 6569.6

Trabajar exclusivamente en SCAVIUM Faucet/scavium-netgen. Mantener Implementación 26 y la numeración iterativa. La fuente de verdad es el ZIP completo 6569.5 del operador más el incremental 6569.6, cuya aceptación debe comprobarse con la evidencia externa final. No reconstruir fuentes desde memorias ni mezclar Wallet.

El usuario señaló timeouts históricos y pidió hacer practicable la suite completa y corregir tests antiguos que daban error. No pidió atribuir su origen a 6569.4/5. La autorización actual incluye ejecutar la integral, aunque el flujo de desarrollo anterior prefería pruebas focales.

6569.6 incorpora 678 sitios de preparación con copias independientes del esquema migrado, corrige 22 fallos observados y permite ejercer 10 casos SQLite que terminaban en SKIP. Mantiene el código productivo, las 115 migraciones y las dependencias. Las guardas retiradas para sembrar corrupción se restauran exactamente antes de ejecutar el lector. Las aserciones se conservan. Se ejecutó una integral real silenciosa. La aceptación del ZIP exacto requiere además la validación con inventario/JSON; consultar los logs externos finales para conocer el resultado de ese archivo.

Usar scripts/check-impl26-functional-6569.6.sh y verify_impl26_delivery_6569_6.py. El runner general mantiene un proceso por paquete, sin filtros, reintentos ni caché. No confundir la selección histórica de 95 tests con la integral. TEST_TIMEOUT se aplica por paquete, con un valor por defecto de 1800s y p=1. La versión local es Go 1.23.2 y la aceptación DEV corresponde a Go 1.24.13. Una prueba existente requiere nginx en PATH; un SKIP produce INCOMPLETE.

Preservar el historial sellado, las preimágenes, el prefijo de auditoría, los 108 casos nil negativos y las guardas. No editar un manifiesto previo ni cambiar la durabilidad de producción para acelerar tests. Mantener el contrato de ZIP parcial, validarlo sobre una base limpia y entregar SHA, logs y documentación. Los analizadores externos no se ejecutaron de nuevo; el clasificador actual es 6569.6.

La referencia X.5 permanece en 82%/18%. El último TESTNET confirmado es 6569.2, con APPLY/replay/POST-APPLY PASS. No repetir operaciones financieras ni desplegar como parte de la validación de pruebas. Owner/publicación provisional y los demás gates operativos conservan su estado. Recibir la aceptación DEV actual antes de cambiar la próxima prioridad. Continuar autónomamente con los fallos concretos, sin pedir autorizaciones repetidas para trabajos ya solicitados.

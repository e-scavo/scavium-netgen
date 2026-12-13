# SCAVIUM Faucet — Implementación 26 — Próxima tarea después de 6569.6

1. Aplicar el incremental una vez sobre 6569.5 y ejecutar la aceptación 6569.6 en DEV con Go 1.24.13. Conservar el log, la salida JSON, el resumen y el código de salida. Usar el valor por defecto de 1800s por paquete, p=1 y nginx en PATH.
2. Si hay FAIL/INCOMPLETE/timeout, analizar el caso preciso con sus eventos y pila. Mantener inventario/aserciones/guardas. No aumentar el timeout de forma indefinida ni cambiar la durabilidad de producción.
3. Regenerar los analizadores con versiones fijadas cuando corresponda a la aceptación de limpieza; usar `scripts/impl26/verify_warnings_6569_6.py`. Deben conservarse los 108 SA1012 deliberados. Un PASS de verificación de fuentes no acredita una corrida del analizador.
4. Tras la aceptación, retomar el backlog funcional owner/publicación provisional según el handoff previo y la prioridad del usuario. Mantener la referencia histórica de X.5 en 82/18 y no repetir operaciones TESTNET ya aceptadas.

Los fallos y las omisiones conocidos de la corrida diagnóstica tienen sus correcciones incorporadas. La aceptación del ZIP exacto depende de su registro externo final. La validación no equivale a auditar cada intención histórica ni a una aceptación operacional del servicio. La segunda VPS Faucet y los gates formales restantes de PX6.1 mantienen las limitaciones previas.

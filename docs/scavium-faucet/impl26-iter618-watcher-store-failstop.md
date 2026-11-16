# Implementacion 26 - Iteraciones 616-618 - fail-stop de persistencia watcher

- 616: errores de lectura de pendientes y reservas atascadas del store dejan de ser ignorados por el watcher; se devuelven a Run/supervisor.
- 617: errores de escritura terminal (confirmacion y reversion) dejan de ser ignorados; el watcher se detiene sin continuar procesando otras solicitudes en el lote. No se infiere si una escritura con error fue confirmada: se exige reconciliacion posterior.
- 618: pruebas de regresion para fallos de lectura y de escritura; consolidacion acumulativa.

Las fallas RPC transitorias del cliente de blockchain siguen tratandose como no concluyentes, sin retransmitir ni finalizar. La persistencia SQLite que retorna error se trata como ambigua y el watcher deja de ejecutar nuevos ciclos.

Limitaciones: pruebas incorporadas sin ejecutar en este entorno (Go 1.23.2, modulo requiere >= 1.24); falta race, build y pruebas EVM de integracion. No aplicar en produccion hasta validar.

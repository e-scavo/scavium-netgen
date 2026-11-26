# SCAVIUM Faucet - continuidad Implementacion 26, corte 2961

- Base efectivamente aplicada por el usuario: 2822. Incremental acumulativo pendiente: 2823-2961. NO APLICAR TODAVIA.
- 2960: se corrigio la contabilizacion de salud al liberar el lease; ya no se informa un exito si falla la limpieza. `lease_active` sustituye la exposicion del token interno de propietario en la API administrativa.
- 2961: prueba adversarial de liberacion fallida y recuperacion posterior con SQLite, junto a regresiones focalizadas.
- Estimacion historica no recalculada: 82% global, 18% pendiente. E2E certificados: 0/46.
- Pendientes prioritarios: validar RPC real, finality/reorg y ACK externos, PX1.3 historico y PX6.1 integral; evaluar observabilidad y compatibilidad del cambio de respuesta administrativa.
- Contrato: incremental acumulativo solo archivos modificados/nuevos, actualizar auditoria estatica append-only, no pedir aplicacion hasta cierre funcional mas amplio.

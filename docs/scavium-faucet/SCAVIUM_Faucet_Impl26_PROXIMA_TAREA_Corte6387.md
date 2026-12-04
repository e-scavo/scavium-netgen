# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6387

Base aplicada 6143; generado 6144-6387 no confirmado aplicado; siguiente iteracion 6388. Diferencial desde 6143. Priorizar funcionalidad, ciclos RED/GREEN y entrega con auditoria append-only/manifiesto/DIFF y los tres documentos de continuidad.

1. PX5.4: auditar e implementar, si es seguro sin reenvio de pagos ambiguos, reconexion operativa de consultas canonicas para watcher/worker ante caidas temporales de RPC. Los cambios sobre un sender con transacciones pendientes requieren fences/identidad y no deben alterar semantica de nonce o broadcasts. Test en nodos HTTP simulados y rutas de recuperacion antes de integrar.
2. PX5.2: cerrar faltantes Web/captcha/proof-IP accesibles en este repo y dejar checklist concreto para Flutter ausente (no afirmar implementado). Mantener red elegida por accion explicita de usuario y propiedad de cuenta.
3. PX1/PX5.1/PX5.3: herramientas operativas existen; validar SQLite real, proxy y custodios independientes en momento conveniente, pero continuar tareas autonomas entre tanto.
4. PX5.5/6.1: diferir integral SQLite, race, suite general y E2E extensos; reorg/finality real queda externo. No declarar 100% de hitos sin validacion.

Historico 82%/18% +0pp; X.5 sin ponderacion. Recomendacion NO APLICAR TODAVIA mientras se puedan cerrar capacidades autonomas. La proxima numeracion sera 6388; si 6387 no aplicado, seguir ZIP 6144-N.

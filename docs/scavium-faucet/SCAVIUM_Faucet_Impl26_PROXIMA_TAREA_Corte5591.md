# SCAVIUM Faucet - Impl26 - PROXIMA TAREA corte 5591

**Base aplicada confirmada por el usuario: 5580. Ultimo corte generado: 5591. Proxima iteracion: 5592.** Si 5591 sigue sin aplicar, construir proximo ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5581-N.zip` contra los bytes originales de 5580. NO APLICAR TODAVIA el actual: PX5.2 global no cerrado.

1. Priorizar contratos Wallet/backend pendientes, en especial respuestas de admision y coherencia con decisiones transaccionales reales, sin ampliar promesas de admision a pruebas/limites que requieren identidad IP o EVM externa.
2. Continuar con cierres funcionales en claims/reconciliacion y finality donde sea posible testear de forma focal sin nodo EVM. No cambiar fallback ni revocacion ordinaria verificada.
3. Bloqueos reales: PX1 snapshots originales y aceptacion; PX5.1 topologia proxy/firewall XFF/roles desplegada; PX5.3 custodia/rotacion Ed25519 y aprobacion independiente reales; PX5.4/PX6.1 RPC EVM externo; PX5.2 Flutter Wallet integrado. PX5.5 suites SQLite integral y race local del usuario, E2E largos diferidos.
4. Revisar la integridad heredada de 5580 **sin sustituir hashes a ciegas**: 7 tests difieren del manifiesto SHA256 y el log Corte5580 estaba ausente del ZIP (ahora restaurado en 5581-5591 a partir del fichero separado con hash coincidente). El nuevo ZIP se verifica por su propio manifiesto y CRC.
5. Mantener auditoria append-only, Go 1.23.2 offline, pruebas focales y registros verificables. Conservar tres documentos de continuidad con nombres exactos y manifiesto SHA256. Avance historico 82%/18%, X.5 no ponderado; no inventar porcentajes.

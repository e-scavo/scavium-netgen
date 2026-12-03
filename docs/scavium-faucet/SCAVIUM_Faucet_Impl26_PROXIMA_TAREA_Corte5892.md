# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5892

**Ultima base APLICADA 5822. Ultima GENERADA 5892 NO aplicada. Siguiente 5893.** Acumulativo `5823-N` respecto de 5822, no solo el ultimo corte. No perder cambios de 5830/5836/5844/5856/5868/5880/5892. Auditoria append-only y tres documentos de corte exactamente en docs/scavium-faucet.

## Prioridades desbloqueadas

1. PX5.2: profundizar contrato de proof-IP y limites de wrappers opacos; implementar y probar flujos que existan realmente en repo sin suponer codigo Flutter no proporcionado. El normalizador de firma `internal/walletproof` ahora es el unico para el preflight y SQLite; mantener compatibilidad canonical low-S y legacy v27/28.
2. Claims y reconciliacion: identificar RED reproducibles de leases, cancelacion, receipts, version, canonicalidad/finality simulada y cerrar problemas con pruebas focalizadas, sin ampliar a suite SQLite integral.
3. PX1 snapshots/migracion 069 sobre base real; PX5.1 proxy/firewall/XFF reales; PX5.3 claves Ed25519 independientes; PX5.4/PX6.1 RPC EVM/finality/reorg externo; PX5.5 validaciones integrales locales: bloqueos externos.
4. Historial 5822: logs faltantes por gitignore y diferencias de hashes; mantener registro sin sobreescribir contenido supuesto.

## Validaciones de este corte

RED high-S SQLite y Faucet; GREEN x3 ambos. Helper 10 variantes x3 PASS, HTTP con SQLite real x2 PASS, SQLite focal x2 PASS, Faucet/claims focal x2 PASS, vet (6 paquetes) y build Faucet PASS, gofmt limpio. SQLite integral, race general y E2E prolongados DIFERIDOS. Sin pruebas de Flutter o infraestructura externa. **Global 82%/18% (+0 pp), X.5 sin ponderacion; 0 hitos generales cerrados; NO APLICAR TODAVIA.**
